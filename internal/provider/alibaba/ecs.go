package alibaba

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"hexbit-back/internal/config"
	"hexbit-back/internal/provider"

	ecs "github.com/alibabacloud-go/ecs-20140526/v4/client"
	"github.com/alibabacloud-go/tea/tea"
)

// Client is a small, testable ECS adapter. It intentionally exposes only the
// lifecycle calls needed by the control plane; VPC/EIP/Disk adapters can use
// the same credential and endpoint construction pattern.
type Client struct {
	client   *ecs.Client
	regionID string
}

func (c *Client) ListInstances(ctx context.Context) ([]provider.InstanceSnapshot, error) {
	_ = ctx
	if c == nil || c.client == nil {
		return nil, errors.New("aliyun ecs client is not initialized")
	}
	request := (&ecs.DescribeInstancesRequest{}).SetRegionId(c.regionID).SetPageSize(100).SetPageNumber(1)
	response, err := c.client.DescribeInstances(request)
	if err != nil {
		return nil, fmt.Errorf("aliyun DescribeInstances: %w", err)
	}
	result := make([]provider.InstanceSnapshot, 0)
	prepaidIDs := make([]string, 0)
	if response == nil || response.Body == nil || response.Body.Instances == nil {
		return result, nil
	}
	for _, item := range response.Body.Instances.Instance {
		if item == nil || item.InstanceId == nil {
			continue
		}
		snapshot := provider.InstanceSnapshot{
			ID: stringValue(item.InstanceId), Name: stringValue(item.InstanceName), Description: stringValue(item.Description), HostName: stringValue(item.HostName),
			RegionID: stringValue(item.RegionId), ZoneID: stringValue(item.ZoneId), Status: stringValue(item.Status),
			InstanceType: stringValue(item.InstanceType), InstanceTypeFamily: stringValue(item.InstanceTypeFamily), VCPU: intValue(item.Cpu), MemoryMiB: intValue(item.Memory), MemoryGiB: float64(intValue(item.Memory)) / 1024,
			ImageID: stringValue(item.ImageId), OSName: stringValue(item.OSName), OSType: stringValue(item.OSType),
			NetworkType: stringValue(item.InstanceNetworkType), PublicBandwidthInMbps: intValue(item.InternetMaxBandwidthIn),
			PublicBandwidthOutMbps: intValue(item.InternetMaxBandwidthOut), InternetChargeType: stringValue(item.InternetChargeType),
			ChargeType: stringValue(item.InstanceChargeType), CreationTime: stringValue(item.CreationTime), ExpiredTime: stringValue(item.ExpiredTime),
			AutoReleaseTime: stringValue(item.AutoReleaseTime), ResourceGroupID: stringValue(item.ResourceGroupId), KeyPairName: stringValue(item.KeyPairName),
			DeletionProtection: boolValue(item.DeletionProtection), StoppedMode: stringValue(item.StoppedMode), SpotStrategy: stringValue(item.SpotStrategy),
			GPUAmount: intValue(item.GPUAmount), GPUSpec: stringValue(item.GPUSpec),
		}
		if snapshot.ChargeType == "PrePaid" {
			prepaidIDs = append(prepaidIDs, snapshot.ID)
		}
		if item.SecurityGroupIds != nil {
			for _, groupID := range item.SecurityGroupIds.SecurityGroupId {
				if value := stringValue(groupID); value != "" {
					snapshot.SecurityGroupIDs = append(snapshot.SecurityGroupIDs, value)
				}
			}
		}
		if item.EipAddress != nil {
			snapshot.PublicIP = stringValue(item.EipAddress.IpAddress)
		}
		if item.VpcAttributes != nil {
			snapshot.VPCID = stringValue(item.VpcAttributes.VpcId)
			snapshot.VSwitchID = stringValue(item.VpcAttributes.VSwitchId)
			if item.VpcAttributes.PrivateIpAddress != nil && len(item.VpcAttributes.PrivateIpAddress.IpAddress) > 0 {
				snapshot.PrivateIP = stringValue(item.VpcAttributes.PrivateIpAddress.IpAddress[0])
			}
		}
		if snapshot.PublicIP == "" && item.PublicIpAddress != nil && len(item.PublicIpAddress.IpAddress) > 0 {
			snapshot.PublicIP = stringValue(item.PublicIpAddress.IpAddress[0])
		}
		result = append(result, snapshot)
	}
	// These are optional read-only enrichments. An account may not have
	// permission for them, and that must not hide the base instance inventory.
	c.enrichHealth(result)
	c.enrichAutoRenew(result, prepaidIDs)
	return result, nil
}

func (c *Client) enrichHealth(instances []provider.InstanceSnapshot) {
	if len(instances) == 0 || c == nil || c.client == nil {
		return
	}
	ids := make([]*string, 0, len(instances))
	for _, item := range instances {
		ids = append(ids, tea.String(item.ID))
	}
	response, err := c.client.DescribeInstancesFullStatus((&ecs.DescribeInstancesFullStatusRequest{}).
		SetRegionId(c.regionID).SetInstanceId(ids).SetPageNumber(1).SetPageSize(100))
	if err != nil || response == nil || response.Body == nil || response.Body.InstanceFullStatusSet == nil {
		return
	}
	healthByID := make(map[string]string)
	for _, item := range response.Body.InstanceFullStatusSet.InstanceFullStatusType {
		if item != nil && item.InstanceId != nil && item.HealthStatus != nil {
			healthByID[stringValue(item.InstanceId)] = stringValue(item.HealthStatus.Name)
		}
	}
	for index := range instances {
		instances[index].HealthStatus = healthByID[instances[index].ID]
	}
}

func (c *Client) enrichAutoRenew(instances []provider.InstanceSnapshot, prepaidIDs []string) {
	if len(prepaidIDs) == 0 || c == nil || c.client == nil {
		return
	}
	response, err := c.client.DescribeInstanceAutoRenewAttribute((&ecs.DescribeInstanceAutoRenewAttributeRequest{}).
		SetRegionId(c.regionID).SetInstanceId(strings.Join(prepaidIDs, ",")).SetPageNumber("1").SetPageSize("100"))
	if err != nil || response == nil || response.Body == nil || response.Body.InstanceRenewAttributes == nil {
		return
	}
	renewByID := make(map[string]provider.InstanceSnapshot)
	for _, item := range response.Body.InstanceRenewAttributes.InstanceRenewAttribute {
		if item == nil || item.InstanceId == nil {
			continue
		}
		renewByID[stringValue(item.InstanceId)] = provider.InstanceSnapshot{
			AutoRenewEnabled: boolValue(item.AutoRenewEnabled), RenewalStatus: stringValue(item.RenewalStatus),
			RenewalDuration: intValue(item.Duration), RenewalPeriodUnit: stringValue(item.PeriodUnit),
		}
	}
	for index := range instances {
		if renew, ok := renewByID[instances[index].ID]; ok {
			instances[index].AutoRenewEnabled, instances[index].RenewalStatus = renew.AutoRenewEnabled, renew.RenewalStatus
			instances[index].RenewalDuration, instances[index].RenewalPeriodUnit = renew.RenewalDuration, renew.RenewalPeriodUnit
		}
	}
}

func New(cfg config.AlibabaConfig) (*Client, error) {
	openapiConfig, err := openAPIConfig(cfg)
	if err != nil {
		return nil, err
	}
	client, err := ecs.NewClient(openapiConfig)
	if err != nil {
		return nil, fmt.Errorf("create aliyun ecs client: %w", err)
	}
	return &Client{client: client, regionID: cfg.RegionID}, nil
}

func (c *Client) CreateInstance(ctx context.Context, input provider.CreateInstanceRequest) (provider.CreateInstanceResult, error) {
	_ = ctx // The generated SDK exposes RuntimeOptions rather than context-aware methods.
	if c == nil || c.client == nil {
		return provider.CreateInstanceResult{}, errors.New("aliyun ecs client is not initialized")
	}
	regionID := input.RegionID
	if regionID == "" {
		regionID = c.regionID
	}
	request := (&ecs.RunInstancesRequest{}).
		SetRegionId(regionID).
		SetInstanceType(input.InstanceType).
		SetImageId(input.ImageID).
		SetAmount(1).
		SetMinAmount(1).
		SetClientToken(input.ClientToken).
		SetInstanceName(input.Name).
		SetAutoPay(true)
	if input.VSwitchID != "" {
		request.SetVSwitchId(input.VSwitchID)
	}
	if input.SecurityGroupID != "" {
		request.SetSecurityGroupIds([]*string{tea.String(input.SecurityGroupID)})
	}
	if input.Password != "" {
		request.SetPassword(input.Password)
	}
	if input.KeyPairName != "" {
		request.SetKeyPairName(input.KeyPairName)
	}
	if input.AutoRenew {
		request.SetAutoRenew(true).SetAutoRenewPeriod(int32(max(input.Duration, 1)))
	}
	if input.BillingMode == "monthly" {
		request.SetInstanceChargeType("PrePaid").SetPeriod(int32(max(input.Duration, 1))).SetPeriodUnit("Month")
	} else {
		request.SetInstanceChargeType("PostPaid")
	}
	response, err := c.client.RunInstances(request)
	if err != nil {
		return provider.CreateInstanceResult{}, fmt.Errorf("aliyun RunInstances: %w", err)
	}
	if response == nil || response.Body == nil || response.Body.InstanceIdSets == nil || len(response.Body.InstanceIdSets.InstanceIdSet) == 0 {
		return provider.CreateInstanceResult{}, errors.New("aliyun RunInstances returned no instance id")
	}
	result := provider.CreateInstanceResult{ProviderID: tea.StringValue(response.Body.InstanceIdSets.InstanceIdSet[0])}
	if response.Body.OrderId != nil {
		result.ProviderOrderID = tea.StringValue(response.Body.OrderId)
	}
	if response.Body.RequestId != nil {
		result.RequestID = tea.StringValue(response.Body.RequestId)
	}
	return result, nil
}

func (c *Client) StartInstance(ctx context.Context, providerID string) (provider.OperationResult, error) {
	_ = ctx
	response, err := c.client.StartInstance((&ecs.StartInstanceRequest{}).SetInstanceId(providerID))
	var requestID string
	if response != nil && response.Body != nil && response.Body.RequestId != nil {
		requestID = tea.StringValue(response.Body.RequestId)
	}
	return operationResult(requestID, err, "aliyun StartInstance")
}

func (c *Client) StopInstance(ctx context.Context, providerID string) (provider.OperationResult, error) {
	_ = ctx
	response, err := c.client.StopInstance((&ecs.StopInstanceRequest{}).SetInstanceId(providerID).SetStoppedMode("StopCharging"))
	var requestID string
	if response != nil && response.Body != nil && response.Body.RequestId != nil {
		requestID = tea.StringValue(response.Body.RequestId)
	}
	return operationResult(requestID, err, "aliyun StopInstance")
}

func (c *Client) RebootInstance(ctx context.Context, providerID string) (provider.OperationResult, error) {
	_ = ctx
	response, err := c.client.RebootInstance((&ecs.RebootInstanceRequest{}).SetInstanceId(providerID).SetForceStop(false))
	var requestID string
	if response != nil && response.Body != nil && response.Body.RequestId != nil {
		requestID = tea.StringValue(response.Body.RequestId)
	}
	return operationResult(requestID, err, "aliyun RebootInstance")
}

func (c *Client) UpdateInstanceName(ctx context.Context, providerID, name string) (provider.OperationResult, error) {
	_ = ctx
	response, err := c.client.ModifyInstanceAttribute((&ecs.ModifyInstanceAttributeRequest{}).SetInstanceId(providerID).SetInstanceName(name))
	var requestID string
	if response != nil && response.Body != nil && response.Body.RequestId != nil {
		requestID = tea.StringValue(response.Body.RequestId)
	}
	return operationResult(requestID, err, "aliyun ModifyInstanceAttribute")
}

func (c *Client) ResetInstancePassword(ctx context.Context, providerID, password string) (provider.OperationResult, error) {
	_ = ctx
	response, err := c.client.ModifyInstanceAttribute((&ecs.ModifyInstanceAttributeRequest{}).SetInstanceId(providerID).SetPassword(password))
	var requestID string
	if response != nil && response.Body != nil && response.Body.RequestId != nil {
		requestID = tea.StringValue(response.Body.RequestId)
	}
	return operationResult(requestID, err, "aliyun ModifyInstanceAttribute password")
}

func (c *Client) DeleteInstance(ctx context.Context, providerID string) (provider.OperationResult, error) {
	_ = ctx
	response, err := c.client.DeleteInstance((&ecs.DeleteInstanceRequest{}).SetInstanceId(providerID).SetForce(false))
	var requestID string
	if response != nil && response.Body != nil && response.Body.RequestId != nil {
		requestID = tea.StringValue(response.Body.RequestId)
	}
	return operationResult(requestID, err, "aliyun DeleteInstance")
}

func operationResult(requestID string, err error, operation string) (provider.OperationResult, error) {
	if err != nil {
		return provider.OperationResult{}, fmt.Errorf("%s: %w", operation, err)
	}
	return provider.OperationResult{RequestID: requestID}, nil
}

func max(value, minimum uint) uint {
	if value < minimum {
		return minimum
	}
	return value
}

func intValue(value *int32) int32 {
	if value == nil {
		return 0
	}
	return *value
}

func boolValue(value *bool) bool {
	if value == nil {
		return false
	}
	return *value
}
