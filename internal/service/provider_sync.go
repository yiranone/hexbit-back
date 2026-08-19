package service

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"hexbit-back/internal/config"
	"hexbit-back/internal/domain"
	"hexbit-back/internal/provider/alibaba"
	"hexbit-back/internal/store"
)

var allowedSyncResourceTypes = map[string]bool{"instance": true, "vpc": true, "subnet": true, "eip": true, "disk": true, "security_group": true, "mysql": true, "redis": true}

type ProviderSyncJobInput struct {
	ProviderAccountID string   `json:"provider_account_id"`
	Name              string   `json:"name"`
	Enabled           bool     `json:"enabled"`
	IntervalSeconds   int      `json:"interval_seconds"`
	ResourceTypes     []string `json:"resource_types"`
}

func validateSyncJob(input ProviderSyncJobInput) (store.ProviderSyncJobInput, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || len([]rune(name)) > 100 || strings.TrimSpace(input.ProviderAccountID) == "" {
		return store.ProviderSyncJobInput{}, domain.ErrInvalidInput
	}
	interval := input.IntervalSeconds
	if interval == 0 {
		interval = 3600
	}
	if interval < 60 || interval > 7*24*60*60 {
		return store.ProviderSyncJobInput{}, domain.ErrInvalidInput
	}
	types := make([]string, 0, len(input.ResourceTypes))
	seen := make(map[string]bool)
	for _, resourceType := range input.ResourceTypes {
		resourceType = strings.TrimSpace(resourceType)
		if resourceType == "" || seen[resourceType] {
			continue
		}
		if !allowedSyncResourceTypes[resourceType] {
			return store.ProviderSyncJobInput{}, domain.ErrInvalidInput
		}
		seen[resourceType] = true
		types = append(types, resourceType)
	}
	if len(types) == 0 {
		types = []string{"instance", "vpc", "subnet", "eip", "disk", "security_group", "mysql", "redis"}
	}
	return store.ProviderSyncJobInput{ProviderAccountID: strings.TrimSpace(input.ProviderAccountID), Name: name, Enabled: input.Enabled, IntervalSeconds: interval, ResourceTypes: types}, nil
}

func (s *Service) AdminProviderSyncJobs(ctx context.Context, userID uint64) ([]store.ProviderSyncJob, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return nil, err
	}
	return s.store.ProviderSyncJobs(ctx)
}

func (s *Service) CreateAdminProviderSyncJob(ctx context.Context, userID uint64, input ProviderSyncJobInput) (store.ProviderSyncJob, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return store.ProviderSyncJob{}, err
	}
	validated, err := validateSyncJob(input)
	if err != nil {
		return store.ProviderSyncJob{}, err
	}
	return s.store.CreateProviderSyncJob(ctx, validated, userID)
}

func (s *Service) UpdateAdminProviderSyncJob(ctx context.Context, userID uint64, publicID string, input ProviderSyncJobInput) error {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return err
	}
	validated, err := validateSyncJob(input)
	if err != nil {
		return err
	}
	return s.store.UpdateProviderSyncJob(ctx, publicID, validated)
}

func (s *Service) DisableAdminProviderSyncJob(ctx context.Context, userID uint64, publicID string) error {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return err
	}
	return s.store.DisableProviderSyncJob(ctx, publicID)
}

func (s *Service) AdminProviderSyncRuns(ctx context.Context, userID uint64, jobPublicID string) ([]store.ProviderSyncRun, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return nil, err
	}
	return s.store.ProviderSyncRuns(ctx, jobPublicID, 50)
}

func (s *Service) AdminProviderSyncResources(ctx context.Context, userID uint64, accountID, resourceType string) ([]store.ProviderSyncResource, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return nil, err
	}
	if resourceType != "" && !allowedSyncResourceTypes[resourceType] {
		return nil, domain.ErrInvalidInput
	}
	accountID = strings.TrimSpace(accountID)
	resourceType = strings.TrimSpace(resourceType)
	if resourceType == "" || resourceType == "instance" {
		if err := s.store.MaterializeProviderSyncInstances(ctx, accountID); err != nil {
			return nil, err
		}
	}
	return s.store.AdminProviderSyncResources(ctx, accountID, resourceType)
}

// RunAdminProviderSync queues a real provider API reconciliation. The caller
// gets a run ID immediately and can poll the run history without holding an
// HTTP connection open while Alibaba Cloud responds.
func (s *Service) RunAdminProviderSync(ctx context.Context, userID uint64, jobPublicID string) (store.ProviderSyncRun, error) {
	if err := s.requireSystemAdmin(ctx, userID); err != nil {
		return store.ProviderSyncRun{}, err
	}
	return s.queueProviderSync(ctx, jobPublicID, "manual")
}

func (s *Service) queueProviderSync(ctx context.Context, jobPublicID, trigger string) (store.ProviderSyncRun, error) {
	jobs, err := s.store.ProviderSyncJobs(ctx)
	if err != nil {
		return store.ProviderSyncRun{}, err
	}
	var job store.ProviderSyncJob
	for _, item := range jobs {
		if item.PublicID == jobPublicID {
			job = item
			break
		}
	}
	if job.PublicID == "" {
		return store.ProviderSyncRun{}, domain.ErrNotFound
	}
	run, err := s.store.CreateProviderSyncRun(ctx, jobPublicID, trigger)
	if err != nil {
		return store.ProviderSyncRun{}, err
	}
	if err := s.store.MarkProviderSyncQueued(ctx, jobPublicID, time.Now().UTC().Add(time.Duration(maxInt(job.IntervalSeconds, 60))*time.Second)); err != nil {
		return store.ProviderSyncRun{}, err
	}
	go s.executeProviderSync(run.PublicID, job)
	return run, nil
}

func (s *Service) executeProviderSync(runPublicID string, job store.ProviderSyncJob) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	started := time.Now().UTC()
	_ = s.store.StartProviderSyncRun(ctx, runPublicID, started)
	count, err := s.syncAccountInventory(ctx, job)
	finished := time.Now().UTC()
	status, message := "succeeded", ""
	if err != nil {
		status, message = "failed", err.Error()
	}
	_ = s.store.FinishProviderSyncRun(ctx, runPublicID, status, count, message, finished)
	next := finished.Add(time.Duration(maxInt(job.IntervalSeconds, 60)) * time.Second)
	_ = s.store.UpdateProviderSyncJobResult(ctx, runPublicID, status, count, message, finished, next)
}

func (s *Service) syncAccountInventory(ctx context.Context, job store.ProviderSyncJob) (int, error) {
	account, secret, err := s.store.ProviderAccountForSync(ctx, job.ProviderAccountID)
	if err != nil {
		return 0, err
	}
	if account.Status != "active" {
		return 0, fmt.Errorf("provider account %s is disabled", account.Name)
	}
	if err := validateAlibabaECSRegion(ctx, account.RegionID, account.Endpoint); err != nil {
		return 0, err
	}
	client, err := alibaba.NewAccount(config.AlibabaConfig{Enabled: true, AccountID: account.AccountID, RegionID: account.RegionID, AccessKeyID: account.AccessKeyID, AccessKeySecret: secret.AccessKeySecret, SecurityToken: secret.SecurityToken, RoleARN: account.RoleARN, RoleSessionName: account.RoleSessionName, Endpoint: account.Endpoint, RequestTimeout: 15 * time.Second, MaxRetries: 3})
	if err != nil {
		return 0, err
	}
	seenAt := time.Now().UTC()
	count := 0
	if hasSyncType(job.ResourceTypes, "instance") {
		items, err := client.ListInstances(ctx)
		if err != nil {
			return count, err
		}
		for _, item := range items {
			if err := s.recordSyncResource(ctx, account.PublicID, "instance", item.ID, item.RegionID, item.Name, item.Status, item, seenAt); err != nil {
				return count, err
			}
			count++
		}
	}
	if hasSyncType(job.ResourceTypes, "vpc") || hasSyncType(job.ResourceTypes, "subnet") {
		vpcs, err := client.ListVPCs(ctx)
		if err != nil {
			return count, err
		}
		for _, item := range vpcs {
			if hasSyncType(job.ResourceTypes, "vpc") {
				if err := s.recordSyncResource(ctx, account.PublicID, "vpc", item.ID, item.RegionID, item.Name, item.Status, item, seenAt); err != nil {
					return count, err
				}
				count++
			}
			if hasSyncType(job.ResourceTypes, "subnet") {
				subnets, listErr := client.ListSubnets(ctx, item.ID)
				if listErr != nil {
					return count, listErr
				}
				for _, subnet := range subnets {
					if err := s.recordSyncResource(ctx, account.PublicID, "subnet", subnet.ID, item.RegionID, subnet.Name, subnet.Status, subnet, seenAt); err != nil {
						return count, err
					}
					count++
				}
			}
		}
	}
	if hasSyncType(job.ResourceTypes, "eip") {
		items, err := client.ListEIPs(ctx)
		if err != nil {
			return count, err
		}
		for _, item := range items {
			if err := s.recordSyncResource(ctx, account.PublicID, "eip", item.AllocationID, account.RegionID, item.Address, item.Status, item, seenAt); err != nil {
				return count, err
			}
			count++
		}
	}
	if hasSyncType(job.ResourceTypes, "disk") {
		items, err := client.ListDisks(ctx, "")
		if err != nil {
			return count, err
		}
		for _, item := range items {
			if err := s.recordSyncResource(ctx, account.PublicID, "disk", item.ID, item.RegionID, item.Name, item.Status, item, seenAt); err != nil {
				return count, err
			}
			count++
		}
	}
	if hasSyncType(job.ResourceTypes, "security_group") {
		items, err := client.ListSecurityGroups(ctx, "")
		if err != nil {
			return count, err
		}
		for _, item := range items {
			if err := s.recordSyncResource(ctx, account.PublicID, "security_group", item.ID, account.RegionID, item.Name, "available", item, seenAt); err != nil {
				return count, err
			}
			count++
		}
	}
	if hasSyncType(job.ResourceTypes, "mysql") {
		items, err := client.ListMySQLInstances(ctx)
		if err != nil {
			return count, err
		}
		for _, item := range items {
			if err := s.recordSyncResource(ctx, account.PublicID, "mysql", item.ID, item.RegionID, item.Name, item.Status, item, seenAt); err != nil {
				return count, err
			}
			count++
		}
	}
	if hasSyncType(job.ResourceTypes, "redis") {
		items, err := client.ListRedisInstances(ctx)
		if err != nil {
			return count, err
		}
		for _, item := range items {
			if err := s.recordSyncResource(ctx, account.PublicID, "redis", item.ID, item.RegionID, item.Name, item.Status, item, seenAt); err != nil {
				return count, err
			}
			count++
		}
	}
	if err := s.store.MarkProviderSyncResourcesStale(ctx, account.PublicID, job.ResourceTypes, seenAt); err != nil {
		return count, err
	}
	if hasSyncType(job.ResourceTypes, "instance") {
		if err := s.store.MaterializeProviderSyncInstances(ctx, account.PublicID); err != nil {
			return count, err
		}
	}
	return count, nil
}

func validateAlibabaECSRegion(ctx context.Context, regionID, endpoint string) error {
	if strings.TrimSpace(endpoint) != "" || strings.TrimSpace(regionID) == "" {
		return nil
	}
	host := "ecs." + strings.TrimSpace(regionID) + ".aliyuncs.com"
	if _, err := net.DefaultResolver.LookupHost(ctx, host); err != nil {
		return fmt.Errorf("阿里云 ECS 地域 %s 不可用：%s；请在账号设置中选择云基础数据里启用的地域 ID", regionID, host)
	}
	return nil
}

func (s *Service) recordSyncResource(ctx context.Context, accountID, resourceType, providerID, regionID, name, status string, metadata any, seenAt time.Time) error {
	if strings.TrimSpace(providerID) == "" {
		return nil
	}
	return s.store.UpsertProviderSyncResource(ctx, accountID, resourceType, providerID, regionID, name, status, metadata, seenAt)
}

func hasSyncType(types []string, value string) bool {
	for _, item := range types {
		if item == value {
			return true
		}
	}
	return false
}
func maxInt(value, minimum int) int {
	if value < minimum {
		return minimum
	}
	return value
}

// StartProviderSyncScheduler keeps enabled jobs on their configured interval.
func (s *Service) StartProviderSyncScheduler(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				jobs, err := s.store.DueProviderSyncJobs(ctx, now.UTC())
				if err != nil {
					continue
				}
				for _, job := range jobs {
					_, _ = s.queueProviderSync(ctx, job.PublicID, "schedule")
				}
			}
		}
	}()
}
