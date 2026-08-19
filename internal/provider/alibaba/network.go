package alibaba

import (
	"context"
	"errors"
	"fmt"

	"hexbit-back/internal/config"
	"hexbit-back/internal/provider"

	vpc "github.com/alibabacloud-go/vpc-20160428/v4/client"
)

type NetworkClient struct {
	client   *vpc.Client
	regionID string
}

func NewNetworkClient(cfg config.AlibabaConfig) (*NetworkClient, error) {
	openapiConfig, err := openAPIConfig(cfg)
	if err != nil {
		return nil, err
	}
	client, err := vpc.NewClient(openapiConfig)
	if err != nil {
		return nil, fmt.Errorf("create aliyun vpc client: %w", err)
	}
	return &NetworkClient{client: client, regionID: cfg.RegionID}, nil
}

func (c *NetworkClient) ListVPCs(ctx context.Context) ([]provider.VPC, error) {
	_ = ctx
	if c == nil || c.client == nil {
		return nil, errors.New("aliyun vpc client is not initialized")
	}
	response, err := c.client.DescribeVpcs((&vpc.DescribeVpcsRequest{}).SetRegionId(c.regionID).SetPageSize(50).SetPageNumber(1))
	if err != nil {
		return nil, fmt.Errorf("aliyun DescribeVpcs: %w", err)
	}
	result := make([]provider.VPC, 0)
	if response == nil || response.Body == nil || response.Body.Vpcs == nil {
		return result, nil
	}
	for _, item := range response.Body.Vpcs.Vpc {
		if item == nil {
			continue
		}
		result = append(result, provider.VPC{ID: stringValue(item.VpcId), Name: stringValue(item.VpcName), RegionID: stringValue(item.RegionId), CIDR: stringValue(item.CidrBlock), Status: stringValue(item.Status)})
	}
	return result, nil
}

func (c *NetworkClient) CreateVPC(ctx context.Context, input provider.CreateVPCRequest) (provider.CreateResourceResult, error) {
	_ = ctx
	region := input.RegionID
	if region == "" {
		region = c.regionID
	}
	request := (&vpc.CreateVpcRequest{}).SetRegionId(region).SetVpcName(input.Name).SetCidrBlock(input.CIDR).SetClientToken(input.Token)
	if input.ResourceGroupID != "" {
		request.SetResourceGroupId(input.ResourceGroupID)
	}
	response, err := c.client.CreateVpc(request)
	if err != nil {
		return provider.CreateResourceResult{}, fmt.Errorf("aliyun CreateVpc: %w", err)
	}
	if response == nil || response.Body == nil || response.Body.VpcId == nil {
		return provider.CreateResourceResult{}, errors.New("aliyun CreateVpc returned no vpc id")
	}
	return provider.CreateResourceResult{ProviderID: stringValue(response.Body.VpcId), RequestID: stringValue(response.Body.RequestId)}, nil
}

func (c *NetworkClient) DeleteVPC(ctx context.Context, providerID string) (provider.OperationResult, error) {
	_ = ctx
	response, err := c.client.DeleteVpc((&vpc.DeleteVpcRequest{}).SetVpcId(providerID).SetRegionId(c.regionID))
	if err != nil {
		return provider.OperationResult{}, fmt.Errorf("aliyun DeleteVpc: %w", err)
	}
	return provider.OperationResult{RequestID: stringValue(response.Body.RequestId)}, nil
}

func (c *NetworkClient) ListSubnets(ctx context.Context, vpcID string) ([]provider.Subnet, error) {
	_ = ctx
	response, err := c.client.DescribeVSwitches((&vpc.DescribeVSwitchesRequest{}).SetRegionId(c.regionID).SetVpcId(vpcID).SetPageSize(50).SetPageNumber(1))
	if err != nil {
		return nil, fmt.Errorf("aliyun DescribeVSwitches: %w", err)
	}
	result := make([]provider.Subnet, 0)
	if response == nil || response.Body == nil || response.Body.VSwitches == nil {
		return result, nil
	}
	for _, item := range response.Body.VSwitches.VSwitch {
		if item == nil {
			continue
		}
		result = append(result, provider.Subnet{ID: stringValue(item.VSwitchId), VPCID: stringValue(item.VpcId), RegionID: c.regionID, Name: stringValue(item.VSwitchName), ZoneID: stringValue(item.ZoneId), CIDR: stringValue(item.CidrBlock), AvailableIP: int64Value(item.AvailableIpAddressCount), Status: stringValue(item.Status)})
	}
	return result, nil
}

func (c *NetworkClient) CreateSubnet(ctx context.Context, input provider.CreateSubnetRequest) (provider.CreateResourceResult, error) {
	_ = ctx
	region := input.RegionID
	if region == "" {
		region = c.regionID
	}
	response, err := c.client.CreateVSwitch((&vpc.CreateVSwitchRequest{}).SetRegionId(region).SetVpcId(input.VPCID).SetZoneId(input.ZoneID).SetVSwitchName(input.Name).SetCidrBlock(input.CIDR).SetClientToken(input.Token))
	if err != nil {
		return provider.CreateResourceResult{}, fmt.Errorf("aliyun CreateVSwitch: %w", err)
	}
	if response == nil || response.Body == nil || response.Body.VSwitchId == nil {
		return provider.CreateResourceResult{}, errors.New("aliyun CreateVSwitch returned no vswitch id")
	}
	return provider.CreateResourceResult{ProviderID: stringValue(response.Body.VSwitchId), RequestID: stringValue(response.Body.RequestId)}, nil
}

func (c *NetworkClient) DeleteSubnet(ctx context.Context, providerID string) (provider.OperationResult, error) {
	_ = ctx
	response, err := c.client.DeleteVSwitch((&vpc.DeleteVSwitchRequest{}).SetVSwitchId(providerID))
	if err != nil {
		return provider.OperationResult{}, fmt.Errorf("aliyun DeleteVSwitch: %w", err)
	}
	return provider.OperationResult{RequestID: stringValue(response.Body.RequestId)}, nil
}

func (c *NetworkClient) AllocateEIP(ctx context.Context, input provider.AllocateEIPRequest) (provider.EIP, error) {
	_ = ctx
	region := input.RegionID
	if region == "" {
		region = c.regionID
	}
	request := (&vpc.AllocateEipAddressRequest{}).SetRegionId(region).SetClientToken(input.Token).SetInstanceChargeType("PostPaid").SetInternetChargeType("PayByTraffic").SetBandwidth(input.Bandwidth).SetName(input.Name)
	response, err := c.client.AllocateEipAddress(request)
	if err != nil {
		return provider.EIP{}, fmt.Errorf("aliyun AllocateEipAddress: %w", err)
	}
	if response == nil || response.Body == nil || response.Body.AllocationId == nil {
		return provider.EIP{}, errors.New("aliyun AllocateEipAddress returned no allocation id")
	}
	return provider.EIP{AllocationID: stringValue(response.Body.AllocationId), RegionID: c.regionID, Address: stringValue(response.Body.EipAddress), Status: "available"}, nil
}

func (c *NetworkClient) ListEIPs(ctx context.Context) ([]provider.EIP, error) {
	_ = ctx
	response, err := c.client.DescribeEipAddresses((&vpc.DescribeEipAddressesRequest{}).SetRegionId(c.regionID).SetPageSize(100).SetPageNumber(1))
	if err != nil {
		return nil, fmt.Errorf("aliyun DescribeEipAddresses: %w", err)
	}
	result := make([]provider.EIP, 0)
	if response == nil || response.Body == nil || response.Body.EipAddresses == nil {
		return result, nil
	}
	for _, item := range response.Body.EipAddresses.EipAddress {
		if item == nil {
			continue
		}
		result = append(result, provider.EIP{AllocationID: stringValue(item.AllocationId), RegionID: c.regionID, Address: stringValue(item.IpAddress), Status: stringValue(item.Status)})
	}
	return result, nil
}

func (c *NetworkClient) ReleaseEIP(ctx context.Context, allocationID string) (provider.OperationResult, error) {
	_ = ctx
	response, err := c.client.ReleaseEipAddress((&vpc.ReleaseEipAddressRequest{}).SetRegionId(c.regionID).SetAllocationId(allocationID))
	if err != nil {
		return provider.OperationResult{}, fmt.Errorf("aliyun ReleaseEipAddress: %w", err)
	}
	return provider.OperationResult{RequestID: stringValue(response.Body.RequestId)}, nil
}

func (c *NetworkClient) AssociateEIP(ctx context.Context, allocationID, instanceID string) (provider.OperationResult, error) {
	_ = ctx
	response, err := c.client.AssociateEipAddress((&vpc.AssociateEipAddressRequest{}).SetRegionId(c.regionID).SetAllocationId(allocationID).SetInstanceId(instanceID).SetInstanceType("EcsInstance"))
	if err != nil {
		return provider.OperationResult{}, fmt.Errorf("aliyun AssociateEipAddress: %w", err)
	}
	return provider.OperationResult{RequestID: stringValue(response.Body.RequestId)}, nil
}

func (c *NetworkClient) UnassociateEIP(ctx context.Context, allocationID string) (provider.OperationResult, error) {
	_ = ctx
	response, err := c.client.UnassociateEipAddress((&vpc.UnassociateEipAddressRequest{}).SetRegionId(c.regionID).SetAllocationId(allocationID))
	if err != nil {
		return provider.OperationResult{}, fmt.Errorf("aliyun UnassociateEipAddress: %w", err)
	}
	return provider.OperationResult{RequestID: stringValue(response.Body.RequestId)}, nil
}

func int64Value(value *int64) int64 {
	if value == nil {
		return 0
	}
	return *value
}
