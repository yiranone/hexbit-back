package alibaba

import (
	"context"
	"errors"
	"fmt"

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
	if response == nil || response.Body == nil || response.Body.Instances == nil {
		return result, nil
	}
	for _, item := range response.Body.Instances.Instance {
		if item == nil || item.InstanceId == nil {
			continue
		}
		snapshot := provider.InstanceSnapshot{
			ID: stringValue(item.InstanceId), Name: stringValue(item.InstanceName), RegionID: stringValue(item.RegionId),
			ZoneID: stringValue(item.ZoneId), Status: stringValue(item.Status), InstanceType: stringValue(item.InstanceType),
			ImageID: stringValue(item.ImageId), ChargeType: stringValue(item.InstanceChargeType),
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
	return result, nil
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
