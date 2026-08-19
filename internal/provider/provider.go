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

// Inventory is the read-only boundary used by provider reconciliation jobs.
// It is deliberately separate from lifecycle interfaces so a sync cannot
// accidentally mutate cloud resources.
type Inventory interface {
	ListInstances(ctx context.Context) ([]InstanceSnapshot, error)
	ListMySQLInstances(ctx context.Context) ([]DatabaseSnapshot, error)
	ListRedisInstances(ctx context.Context) ([]CacheSnapshot, error)
	ListVPCs(ctx context.Context) ([]VPC, error)
	ListSubnets(ctx context.Context, vpcID string) ([]Subnet, error)
	ListEIPs(ctx context.Context) ([]EIP, error)
	ListDisks(ctx context.Context, instanceID string) ([]Disk, error)
	ListSecurityGroups(ctx context.Context, vpcID string) ([]SecurityGroup, error)
}

// DatabaseSnapshot and CacheSnapshot intentionally contain inventory metadata
// only. Credentials and database contents are never fetched or persisted.
type DatabaseSnapshot struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	RegionID         string `json:"region_id"`
	ZoneID           string `json:"zone_id,omitempty"`
	Status           string `json:"status"`
	Engine           string `json:"engine"`
	EngineVersion    string `json:"engine_version"`
	InstanceClass    string `json:"instance_class,omitempty"`
	ConnectionString string `json:"connection_string,omitempty"`
	VPCID            string `json:"vpc_id,omitempty"`
	VSwitchID        string `json:"vswitch_id,omitempty"`
}

type CacheSnapshot struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	RegionID         string `json:"region_id"`
	ZoneID           string `json:"zone_id,omitempty"`
	Status           string `json:"status"`
	EngineVersion    string `json:"engine_version"`
	InstanceClass    string `json:"instance_class,omitempty"`
	ConnectionDomain string `json:"connection_domain,omitempty"`
	VPCID            string `json:"vpc_id,omitempty"`
	VSwitchID        string `json:"vswitch_id,omitempty"`
}

type InstanceSnapshot struct {
	ID                     string   `json:"id"`
	Name                   string   `json:"name"`
	Description            string   `json:"description,omitempty"`
	HostName               string   `json:"hostname,omitempty"`
	RegionID               string   `json:"region_id"`
	ZoneID                 string   `json:"zone_id"`
	Status                 string   `json:"status"`
	HealthStatus           string   `json:"health_status,omitempty"`
	InstanceType           string   `json:"instance_type"`
	InstanceTypeFamily     string   `json:"instance_type_family,omitempty"`
	VCPU                   int32    `json:"vcpu,omitempty"`
	MemoryMiB              int32    `json:"memory_mib,omitempty"`
	MemoryGiB              float64  `json:"memory_gib,omitempty"`
	ImageID                string   `json:"image_id"`
	OSName                 string   `json:"os_name,omitempty"`
	OSType                 string   `json:"os_type,omitempty"`
	PublicIP               string   `json:"public_ip,omitempty"`
	PrivateIP              string   `json:"private_ip,omitempty"`
	VPCID                  string   `json:"vpc_id,omitempty"`
	VSwitchID              string   `json:"vswitch_id,omitempty"`
	NetworkType            string   `json:"network_type,omitempty"`
	PublicBandwidthInMbps  int32    `json:"public_bandwidth_in_mbps,omitempty"`
	PublicBandwidthOutMbps int32    `json:"public_bandwidth_out_mbps,omitempty"`
	InternetChargeType     string   `json:"internet_charge_type,omitempty"`
	ChargeType             string   `json:"charge_type,omitempty"`
	CreationTime           string   `json:"creation_time,omitempty"`
	ExpiredTime            string   `json:"expired_time,omitempty"`
	AutoReleaseTime        string   `json:"auto_release_time,omitempty"`
	AutoRenewEnabled       bool     `json:"auto_renew_enabled,omitempty"`
	RenewalStatus          string   `json:"renewal_status,omitempty"`
	RenewalDuration        int32    `json:"renewal_duration,omitempty"`
	RenewalPeriodUnit      string   `json:"renewal_period_unit,omitempty"`
	ResourceGroupID        string   `json:"resource_group_id,omitempty"`
	SecurityGroupIDs       []string `json:"security_group_ids,omitempty"`
	KeyPairName            string   `json:"key_pair_name,omitempty"`
	DeletionProtection     bool     `json:"deletion_protection,omitempty"`
	StoppedMode            string   `json:"stopped_mode,omitempty"`
	SpotStrategy           string   `json:"spot_strategy,omitempty"`
	GPUAmount              int32    `json:"gpu_amount,omitempty"`
	GPUSpec                string   `json:"gpu_spec,omitempty"`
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
	RegionID    string `json:"region_id"`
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
	RegionID    string `json:"region_id"`
	Name        string `json:"name"`
	ZoneID      string `json:"zone_id"`
	CIDR        string `json:"cidr"`
	AvailableIP int64  `json:"available_ip"`
	Status      string `json:"status"`
}

type EIP struct {
	PublicID     string `json:"id"`
	AllocationID string `json:"allocation_id"`
	RegionID     string `json:"region_id"`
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
