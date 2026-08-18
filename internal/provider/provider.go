// Package provider defines the boundary between Hexbit's control plane and
// an external cloud provider. The database remains the source of truth for
// customer-facing state; provider IDs are stored for reconciliation.
package provider

import "context"

type ECS interface {
	CreateInstance(ctx context.Context, request CreateInstanceRequest) (CreateInstanceResult, error)
	StartInstance(ctx context.Context, providerID string) (OperationResult, error)
	StopInstance(ctx context.Context, providerID string) (OperationResult, error)
	RebootInstance(ctx context.Context, providerID string) (OperationResult, error)
	UpdateInstanceName(ctx context.Context, providerID, name string) (OperationResult, error)
	ResetInstancePassword(ctx context.Context, providerID, password string) (OperationResult, error)
	DeleteInstance(ctx context.Context, providerID string) (OperationResult, error)
}

type Network interface {
	ListVPCs(ctx context.Context) ([]VPC, error)
	CreateVPC(ctx context.Context, request CreateVPCRequest) (CreateResourceResult, error)
	DeleteVPC(ctx context.Context, providerID string) (OperationResult, error)
	ListSubnets(ctx context.Context, vpcID string) ([]Subnet, error)
	CreateSubnet(ctx context.Context, request CreateSubnetRequest) (CreateResourceResult, error)
	DeleteSubnet(ctx context.Context, providerID string) (OperationResult, error)
	AllocateEIP(ctx context.Context, request AllocateEIPRequest) (EIP, error)
	ListEIPs(ctx context.Context) ([]EIP, error)
	ReleaseEIP(ctx context.Context, allocationID string) (OperationResult, error)
	AssociateEIP(ctx context.Context, allocationID, instanceID string) (OperationResult, error)
	UnassociateEIP(ctx context.Context, allocationID string) (OperationResult, error)
}

type Storage interface {
	ListDisks(ctx context.Context, instanceID string) ([]Disk, error)
	CreateDisk(ctx context.Context, request CreateDiskRequest) (CreateResourceResult, error)
	DeleteDisk(ctx context.Context, diskID string) (OperationResult, error)
	AttachDisk(ctx context.Context, diskID, instanceID string) (OperationResult, error)
	DetachDisk(ctx context.Context, diskID, instanceID string) (OperationResult, error)
}

type Security interface {
	ListSecurityGroups(ctx context.Context, vpcID string) ([]SecurityGroup, error)
	CreateSecurityGroup(ctx context.Context, request CreateSecurityGroupRequest) (CreateResourceResult, error)
	DeleteSecurityGroup(ctx context.Context, groupID string) (OperationResult, error)
	AuthorizeSecurityGroup(ctx context.Context, request SecurityRuleRequest) (OperationResult, error)
	RevokeSecurityGroup(ctx context.Context, request SecurityRuleRequest) (OperationResult, error)
}

type SecurityGroup struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	VPCID       string `json:"vpc_id"`
	Description string `json:"description"`
	RuleCount   int32  `json:"rule_count"`
}

type CreateSecurityGroupRequest struct {
	RegionID    string `json:"region_id"`
	VPCID       string `json:"vpc_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Token       string `json:"token"`
}

type SecurityRuleRequest struct {
	GroupID    string `json:"-"`
	RegionID   string `json:"region_id"`
	Protocol   string `json:"protocol"`
	PortRange  string `json:"port_range"`
	SourceCIDR string `json:"source_cidr"`
	Policy     string `json:"policy"`
	Token      string `json:"token"`
}

type Disk struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	SizeGiB    int32  `json:"size_gib"`
	InstanceID string `json:"instance_id,omitempty"`
	RegionID   string `json:"region_id"`
	ZoneID     string `json:"zone_id"`
	Status     string `json:"status"`
}

type CreateDiskRequest struct {
	RegionID string `json:"region_id"`
	ZoneID   string `json:"zone_id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	SizeGiB  int32  `json:"size_gib"`
	Token    string `json:"token"`
}

type VPC struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	RegionID string `json:"region_id"`
	CIDR     string `json:"cidr"`
	Status   string `json:"status"`
}

type Subnet struct {
	ID          string `json:"id"`
	VPCID       string `json:"vpc_id"`
	Name        string `json:"name"`
	ZoneID      string `json:"zone_id"`
	CIDR        string `json:"cidr"`
	AvailableIP int64  `json:"available_ip"`
	Status      string `json:"status"`
}

type EIP struct {
	PublicID     string `json:"id"`
	AllocationID string `json:"allocation_id"`
	Address      string `json:"address"`
	Status       string `json:"status"`
}

type CreateResourceResult struct {
	PublicID   string `json:"id"`
	ProviderID string `json:"provider_id"`
	RequestID  string `json:"request_id"`
}

type CreateVPCRequest struct {
	RegionID        string `json:"region_id"`
	Name            string `json:"name"`
	CIDR            string `json:"cidr"`
	Token           string `json:"token"`
	ResourceGroupID string `json:"resource_group_id"`
}

type CreateSubnetRequest struct {
	RegionID string `json:"region_id"`
	VPCID    string `json:"vpc_id"`
	ZoneID   string `json:"zone_id"`
	Name     string `json:"name"`
	CIDR     string `json:"cidr"`
	Token    string `json:"token"`
}

type AllocateEIPRequest struct {
	RegionID  string `json:"region_id"`
	Name      string `json:"name"`
	Bandwidth string `json:"bandwidth"`
	Token     string `json:"token"`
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
