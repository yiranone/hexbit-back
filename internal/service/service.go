package service

import (
	"context"
	"time"

	"hexbit-back/internal/domain"
	"hexbit-back/internal/provider"
	"hexbit-back/internal/store"
)

type Service struct {
	store      *store.Store
	jwtSecret  []byte
	jwtIssuer  string
	tokenTTL   time.Duration
	now        func() time.Time
	ecs        provider.ECS
	ecsOptions ECSProviderOptions
	network    provider.Network
	storage    provider.Storage
	security   provider.Security
}

type ECSProviderOptions struct {
	RegionID               string
	DefaultInstanceType    string
	DefaultImageID         string
	DefaultVSwitchID       string
	DefaultSecurityGroupID string
	InstanceTypeMap        map[string]string
}

func New(store *store.Store, jwtSecret, jwtIssuer string, tokenTTL time.Duration) *Service {
	return &Service{
		store:     store,
		jwtSecret: []byte(jwtSecret),
		jwtIssuer: jwtIssuer,
		tokenTTL:  tokenTTL,
		now:       time.Now,
	}
}

// SetECSProvider enables real cloud lifecycle calls. Keeping this setter
// optional preserves the local provider used by development and tests.
func (s *Service) SetECSProvider(client provider.ECS) { s.ecs = client }

func (s *Service) SetECSProviderOptions(options ECSProviderOptions) { s.ecsOptions = options }

func (s *Service) SetNetworkProvider(client provider.Network)   { s.network = client }
func (s *Service) SetStorageProvider(client provider.Storage)   { s.storage = client }
func (s *Service) SetSecurityProvider(client provider.Security) { s.security = client }

func (s *Service) CloudVPCs(ctx context.Context, userID uint64) ([]provider.VPC, error) {
	if s.network == nil {
		return nil, domain.ErrProviderUnavailable
	}
	items, err := s.network.ListVPCs(ctx)
	if err != nil {
		return nil, err
	}
	for index := range items {
		if resource, lookupErr := s.store.ProviderResourceByProviderID(ctx, userID, "vpc", items[index].ID); lookupErr == nil {
			items[index].ID = resource.PublicID
		}
	}
	return items, nil
}
