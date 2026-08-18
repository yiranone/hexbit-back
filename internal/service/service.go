package service

import (
	"time"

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
