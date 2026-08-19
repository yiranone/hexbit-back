package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"hexbit-back/internal/config"
	"hexbit-back/internal/domain"
	"hexbit-back/internal/provider"
	"hexbit-back/internal/provider/alibaba"
	"hexbit-back/internal/store"
)

type CreateInstancesInput struct {
	OfferingID    string  `json:"offering_id"`
	Name          string  `json:"name"`
	BillingMode   string  `json:"billing_mode"`
	Duration      uint    `json:"duration"`
	Quantity      uint    `json:"quantity"`
	Image         string  `json:"image"`
	VPC           string  `json:"vpc"`
	PrivateIP     *string `json:"private_ip"`
	AutoRenew     bool    `json:"auto_renew"`
	ResourceGroup string  `json:"resource_group"`
}

func (s *Service) CreateInstances(ctx context.Context, userID uint64, input CreateInstancesInput, idempotencyKey string) ([]domain.Instance, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.OfferingID = strings.TrimSpace(input.OfferingID)
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if input.Name == "" || len([]rune(input.Name)) > 100 || input.OfferingID == "" ||
		(input.BillingMode != "hourly" && input.BillingMode != "monthly") || input.Quantity == 0 || input.Quantity > 10 || idempotencyKey == "" || len(idempotencyKey) > 100 {
		return nil, domain.ErrInvalidInput
	}
	if input.Duration == 0 {
		input.Duration = 1
	}
	if input.BillingMode == "monthly" && input.Duration > 120 || input.BillingMode == "hourly" && input.Duration > 8760 {
		return nil, domain.ErrInvalidInput
	}
	if strings.TrimSpace(input.Image) == "" {
		input.Image = "Ubuntu 24.04 LTS"
	}
	if strings.TrimSpace(input.VPC) == "" {
		input.VPC = "default"
	}
	input.ResourceGroup = strings.TrimSpace(input.ResourceGroup)
	if input.ResourceGroup == "" {
		input.ResourceGroup = "default"
	}
	names := make([]string, input.Quantity)
	ids := make([]string, input.Quantity)
	for i := range names {
		names[i] = input.Name
		if input.Quantity > 1 {
			names[i] = fmt.Sprintf("%s-%02d", input.Name, i+1)
		}
		ids[i] = randomID("ins")
	}
	purchase := store.Purchase{
		UserID: userID, OrderPublicID: randomID("ord"), OfferingCode: input.OfferingID, Names: names, PublicIDs: ids,
		BillingMode: input.BillingMode, Duration: input.Duration, Image: input.Image, VPC: input.VPC,
		PrivateIP: input.PrivateIP, AutoRenew: input.AutoRenew, TransactionID: randomID("txn"),
		ResourceGroup: input.ResourceGroup, IdempotencyKey: idempotencyKey,
	}
	return s.purchaseWithProvider(ctx, purchase, input)
}

func (s *Service) purchaseWithProvider(ctx context.Context, purchase store.Purchase, input CreateInstancesInput) ([]domain.Instance, error) {
	created := make([]provider.CreateInstanceResult, 0, len(purchase.PublicIDs))
	if s.ecs != nil {
		instanceType := s.ecsOptions.InstanceTypeMap[input.OfferingID]
		if instanceType == "" {
			instanceType = s.ecsOptions.DefaultInstanceType
		}
		imageID := s.ecsOptions.DefaultImageID
		if instanceType == "" || imageID == "" {
			return nil, fmt.Errorf("aliyun provider requires instance type and image id mapping for offering %q", input.OfferingID)
		}
		for index, name := range purchase.Names {
			result, err := s.ecs.CreateInstance(ctx, provider.CreateInstanceRequest{
				RegionID: s.ecsOptions.RegionID, InstanceType: instanceType, ImageID: imageID,
				VSwitchID: s.ecsOptions.DefaultVSwitchID, SecurityGroupID: s.ecsOptions.DefaultSecurityGroupID,
				Name: name, BillingMode: input.BillingMode, Duration: input.Duration, AutoRenew: input.AutoRenew,
				ClientToken: purchase.IdempotencyKey + fmt.Sprintf("-%d", index),
			})
			if err != nil {
				for _, previous := range created {
					_, _ = s.ecs.DeleteInstance(ctx, previous.ProviderID)
				}
				return nil, err
			}
			created = append(created, result)
		}
	}
	instances, err := s.store.PurchaseInstances(ctx, purchase)
	if err != nil {
		for _, createdInstance := range created {
			_, _ = s.ecs.DeleteInstance(ctx, createdInstance.ProviderID)
		}
		return nil, err
	}
	if len(created) > 0 {
		providers := make([]store.InstanceProvider, len(created))
		for index, result := range created {
			providers[index] = store.InstanceProvider{Name: "aliyun", ResourceID: result.ProviderID, Region: s.ecsOptions.RegionID}
		}
		if err := s.store.SetInstanceProviders(ctx, purchase.UserID, purchase.PublicIDs, providers); err != nil {
			return nil, err
		}
	}
	return instances, nil
}

func (s *Service) Instances(ctx context.Context, userID uint64, status, query string) ([]domain.Instance, error) {
	if status != "" && status != "provisioning" && status != "running" && status != "stopped" && status != "error" {
		return nil, domain.ErrInvalidInput
	}
	return s.store.Instances(ctx, userID, status, strings.TrimSpace(query))
}

type UpdateInstanceInput struct {
	Name      string `json:"name"`
	AutoRenew *bool  `json:"auto_renew"`
}

func (s *Service) UpdateInstance(ctx context.Context, userID uint64, publicID string, input UpdateInstanceInput) error {
	name := strings.TrimSpace(input.Name)
	if len([]rune(name)) > 100 {
		return domain.ErrInvalidInput
	}
	if name != "" {
		ecsClient, resource, err := s.instanceECS(ctx, userID, publicID)
		if err != nil {
			return err
		}
		if ecsClient != nil && resource.Name == "aliyun" && resource.ResourceID != "" {
			if _, err := ecsClient.UpdateInstanceName(ctx, resource.ResourceID, name); err != nil {
				return err
			}
		}
	}
	return s.store.UpdateInstance(ctx, userID, publicID, name, input.AutoRenew)
}

func (s *Service) ResetInstancePassword(ctx context.Context, userID uint64, publicID, password string) error {
	password = strings.TrimSpace(password)
	if len(password) < 8 || len(password) > 30 {
		return domain.ErrInvalidInput
	}
	ecsClient, resource, err := s.instanceECS(ctx, userID, publicID)
	if err != nil {
		return err
	}
	if ecsClient != nil {
		if resource.Name == "aliyun" && resource.ResourceID != "" {
			if _, err := ecsClient.ResetInstancePassword(ctx, resource.ResourceID, password); err != nil {
				return err
			}
			if _, err := ecsClient.RebootInstance(ctx, resource.ResourceID); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) InstanceAction(ctx context.Context, userID uint64, publicID, action string) error {
	ecsClient, resource, err := s.instanceECS(ctx, userID, publicID)
	if err != nil {
		return err
	}
	if ecsClient != nil {
		if resource.Name == "aliyun" && resource.ResourceID != "" {
			var providerErr error
			switch action {
			case "start":
				_, providerErr = ecsClient.StartInstance(ctx, resource.ResourceID)
			case "stop":
				_, providerErr = ecsClient.StopInstance(ctx, resource.ResourceID)
			case "restart":
				_, providerErr = ecsClient.RebootInstance(ctx, resource.ResourceID)
			default:
				return domain.ErrInvalidInput
			}
			if providerErr != nil {
				return providerErr
			}
		}
	}
	return s.store.InstanceAction(ctx, userID, publicID, action)
}

func (s *Service) DeleteInstance(ctx context.Context, userID uint64, publicID string) error {
	ecsClient, resource, err := s.instanceECS(ctx, userID, publicID)
	if err != nil {
		return err
	}
	if ecsClient != nil {
		if resource.Name == "aliyun" && resource.ResourceID != "" {
			if _, err := ecsClient.DeleteInstance(ctx, resource.ResourceID); err != nil {
				return err
			}
		}
	}
	return s.store.DeleteInstance(ctx, userID, publicID)
}

func (s *Service) instanceECS(ctx context.Context, userID uint64, publicID string) (provider.ECS, store.InstanceProvider, error) {
	resource, err := s.store.InstanceProvider(ctx, userID, publicID)
	if err != nil {
		return nil, store.InstanceProvider{}, err
	}
	if resource.ProviderAccountID == "" || resource.Name != "aliyun" {
		return s.ecs, resource, nil
	}
	account, secret, err := s.store.ProviderAccountForSync(ctx, resource.ProviderAccountID)
	if err != nil {
		return nil, resource, err
	}
	if account.Status != "active" {
		return nil, resource, fmt.Errorf("provider account %s is disabled", account.Name)
	}
	client, err := alibaba.New(config.AlibabaConfig{
		Enabled: true, AccountID: account.AccountID, RegionID: account.RegionID,
		AccessKeyID: account.AccessKeyID, AccessKeySecret: secret.AccessKeySecret,
		SecurityToken: secret.SecurityToken, RoleARN: account.RoleARN,
		RoleSessionName: account.RoleSessionName, Endpoint: account.Endpoint,
		RequestTimeout: 15 * time.Second, MaxRetries: 3,
	})
	if err != nil {
		return nil, resource, err
	}
	return client, resource, nil
}
