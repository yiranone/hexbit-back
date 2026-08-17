package service

import (
	"context"
	"fmt"
	"strings"

	"hexbit-back/internal/domain"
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
	return s.store.PurchaseInstances(ctx, store.Purchase{
		UserID: userID, OrderPublicID: randomID("ord"), OfferingCode: input.OfferingID, Names: names, PublicIDs: ids,
		BillingMode: input.BillingMode, Duration: input.Duration, Image: input.Image, VPC: input.VPC,
		PrivateIP: input.PrivateIP, AutoRenew: input.AutoRenew, TransactionID: randomID("txn"),
		ResourceGroup: input.ResourceGroup, IdempotencyKey: idempotencyKey,
	})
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
	return s.store.UpdateInstance(ctx, userID, publicID, name, input.AutoRenew)
}

func (s *Service) InstanceAction(ctx context.Context, userID uint64, publicID, action string) error {
	return s.store.InstanceAction(ctx, userID, publicID, action)
}

func (s *Service) DeleteInstance(ctx context.Context, userID uint64, publicID string) error {
	return s.store.DeleteInstance(ctx, userID, publicID)
}
