// Package provider defines the boundary between Hexbit's control plane and
// an external cloud provider. The database remains the source of truth for
// customer-facing state; provider IDs are stored for reconciliation.
package provider

import "context"

type ECS interface {
	CreateInstance(ctx context.Context, request CreateInstanceRequest) (CreateInstanceResult, error)
	StartInstance(ctx context.Context, providerID string) (OperationResult, error)
	StopInstance(ctx context.Context, providerID string) (OperationResult, error)
	DeleteInstance(ctx context.Context, providerID string) (OperationResult, error)
}

type CreateInstanceRequest struct {
	RegionID        string
	ZoneID          string
	InstanceType    string
	ImageID         string
	VSwitchID       string
	SecurityGroupID string
	Name            string
	BillingMode     string
	Duration        uint
	AutoRenew       bool
	Password        string
	KeyPairName     string
	ClientToken     string
}

type CreateInstanceResult struct {
	ProviderID      string
	ProviderOrderID string
	RequestID       string
}

type OperationResult struct {
	RequestID string
}
