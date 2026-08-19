package alibaba

import (
	"context"
	"errors"
	"fmt"

	"hexbit-back/internal/config"
	"hexbit-back/internal/provider"

	ecs "github.com/alibabacloud-go/ecs-20140526/v4/client"
)

type SecurityClient struct {
	client   *ecs.Client
	regionID string
}

func NewSecurityClient(cfg config.AlibabaConfig) (*SecurityClient, error) {
	openapiConfig, err := openAPIConfig(cfg)
	if err != nil {
		return nil, err
	}
	client, err := ecs.NewClient(openapiConfig)
	if err != nil {
		return nil, fmt.Errorf("create aliyun security client: %w", err)
	}
	return &SecurityClient{client: client, regionID: cfg.RegionID}, nil
}

func (c *SecurityClient) ListSecurityGroups(ctx context.Context, vpcID string) ([]provider.SecurityGroup, error) {
	_ = ctx
	request := (&ecs.DescribeSecurityGroupsRequest{}).SetRegionId(c.regionID).SetPageSize(100).SetPageNumber(1)
	if vpcID != "" {
		request.SetVpcId(vpcID)
	}
	response, err := c.client.DescribeSecurityGroups(request)
	if err != nil {
		return nil, fmt.Errorf("aliyun DescribeSecurityGroups: %w", err)
	}
	result := make([]provider.SecurityGroup, 0)
	if response == nil || response.Body == nil || response.Body.SecurityGroups == nil {
		return result, nil
	}
	for _, item := range response.Body.SecurityGroups.SecurityGroup {
		if item == nil {
			continue
		}
		result = append(result, provider.SecurityGroup{ID: stringValue(item.SecurityGroupId), Name: stringValue(item.SecurityGroupName), VPCID: stringValue(item.VpcId), RegionID: c.regionID, Description: stringValue(item.Description), RuleCount: int32Value(item.RuleCount)})
	}
	return result, nil
}

func (c *SecurityClient) CreateSecurityGroup(ctx context.Context, input provider.CreateSecurityGroupRequest) (provider.CreateResourceResult, error) {
	_ = ctx
	region := input.RegionID
	if region == "" {
		region = c.regionID
	}
	request := (&ecs.CreateSecurityGroupRequest{}).SetRegionId(region).SetVpcId(input.VPCID).SetSecurityGroupName(input.Name).SetDescription(input.Description).SetSecurityGroupType("normal").SetClientToken(input.Token)
	response, err := c.client.CreateSecurityGroup(request)
	if err != nil {
		return provider.CreateResourceResult{}, fmt.Errorf("aliyun CreateSecurityGroup: %w", err)
	}
	if response == nil || response.Body == nil || response.Body.SecurityGroupId == nil {
		return provider.CreateResourceResult{}, errors.New("aliyun CreateSecurityGroup returned no group id")
	}
	return provider.CreateResourceResult{ProviderID: stringValue(response.Body.SecurityGroupId), RequestID: stringValue(response.Body.RequestId)}, nil
}

func (c *SecurityClient) DeleteSecurityGroup(ctx context.Context, groupID string) (provider.OperationResult, error) {
	_ = ctx
	response, err := c.client.DeleteSecurityGroup((&ecs.DeleteSecurityGroupRequest{}).SetRegionId(c.regionID).SetSecurityGroupId(groupID))
	if err != nil {
		return provider.OperationResult{}, fmt.Errorf("aliyun DeleteSecurityGroup: %w", err)
	}
	return provider.OperationResult{RequestID: stringValue(response.Body.RequestId)}, nil
}

func (c *SecurityClient) AuthorizeSecurityGroup(ctx context.Context, input provider.SecurityRuleRequest) (provider.OperationResult, error) {
	_ = ctx
	request := (&ecs.AuthorizeSecurityGroupRequest{}).SetRegionId(c.regionID).SetSecurityGroupId(input.GroupID).SetIpProtocol(input.Protocol).SetPortRange(input.PortRange).SetSourceCidrIp(input.SourceCIDR).SetPolicy(input.Policy).SetClientToken(input.Token)
	response, err := c.client.AuthorizeSecurityGroup(request)
	if err != nil {
		return provider.OperationResult{}, fmt.Errorf("aliyun AuthorizeSecurityGroup: %w", err)
	}
	return provider.OperationResult{RequestID: stringValue(response.Body.RequestId)}, nil
}

func (c *SecurityClient) RevokeSecurityGroup(ctx context.Context, input provider.SecurityRuleRequest) (provider.OperationResult, error) {
	_ = ctx
	request := (&ecs.RevokeSecurityGroupRequest{}).SetRegionId(c.regionID).SetSecurityGroupId(input.GroupID).SetIpProtocol(input.Protocol).SetPortRange(input.PortRange).SetSourceCidrIp(input.SourceCIDR).SetPolicy(input.Policy)
	response, err := c.client.RevokeSecurityGroup(request)
	if err != nil {
		return provider.OperationResult{}, fmt.Errorf("aliyun RevokeSecurityGroup: %w", err)
	}
	return provider.OperationResult{RequestID: stringValue(response.Body.RequestId)}, nil
}
