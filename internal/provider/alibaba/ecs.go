package alibaba

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"hexbit-back/internal/config"
	"hexbit-back/internal/provider"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	ecs "github.com/alibabacloud-go/ecs-20140526/v4/client"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
)

// Client is a small, testable ECS adapter. It intentionally exposes only the
// lifecycle calls needed by the control plane; VPC/EIP/Disk adapters can use
// the same credential and endpoint construction pattern.
type Client struct {
	client   *ecs.Client
	regionID string
}

func New(cfg config.AlibabaConfig) (*Client, error) {
	if !cfg.Enabled {
		return nil, errors.New("aliyun provider is disabled")
	}
	if strings.TrimSpace(cfg.RegionID) == "" {
		return nil, errors.New("aliyun region_id is required")
	}

	credentialConfig := &credentials.Config{}
	switch {
	case strings.TrimSpace(cfg.RoleARN) != "":
		credentialConfig.SetType("ram_role_arn").SetRoleArn(cfg.RoleARN).SetRoleSessionName(cfg.RoleSessionName)
	case strings.TrimSpace(cfg.AccessKeyID) != "" && strings.TrimSpace(cfg.AccessKeySecret) != "":
		credentialConfig.SetType("access_key").SetAccessKeyId(cfg.AccessKeyID).SetAccessKeySecret(cfg.AccessKeySecret)
	default:
		// The SDK can load ALIBABA_CLOUD_* variables, ECS RAM role, or other
		// ambient credentials through its default provider chain.
		credentialConfig.SetType("default")
	}
	if cfg.SecurityToken != "" {
		credentialConfig.SetSecurityToken(cfg.SecurityToken)
	}
	credential, err := credentials.NewCredential(credentialConfig)
	if err != nil {
		return nil, fmt.Errorf("create aliyun credential: %w", err)
	}

	requestTimeoutMS := int(cfg.RequestTimeout.Milliseconds())
	if requestTimeoutMS <= 0 {
		requestTimeoutMS = 10000
	}
	openapiConfig := (&openapi.Config{}).
		SetCredential(credential).
		SetRegionId(cfg.RegionID).
		SetReadTimeout(requestTimeoutMS).
		SetConnectTimeout(requestTimeoutMS)
	if cfg.Endpoint != "" {
		openapiConfig.SetEndpoint(cfg.Endpoint)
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
