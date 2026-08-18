package alibaba

import (
	"errors"
	"fmt"
	"strings"

	"hexbit-back/internal/config"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	"github.com/alibabacloud-go/tea/dara"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
)

func openAPIConfig(cfg config.AlibabaConfig) (*openapi.Config, error) {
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
		credentialConfig.SetType("default")
	}
	if cfg.SecurityToken != "" {
		credentialConfig.SetSecurityToken(cfg.SecurityToken)
	}
	credential, err := credentials.NewCredential(credentialConfig)
	if err != nil {
		return nil, fmt.Errorf("create aliyun credential: %w", err)
	}
	timeoutMS := int(cfg.RequestTimeout.Milliseconds())
	if timeoutMS <= 0 {
		timeoutMS = 10000
	}
	result := (&openapi.Config{}).
		SetCredential(credential).
		SetRegionId(cfg.RegionID).
		SetReadTimeout(timeoutMS).
		SetConnectTimeout(timeoutMS)
	maxAttempts := cfg.MaxRetries
	if maxAttempts <= 0 {
		maxAttempts = 3
	}
	result.SetRetryOptions(&dara.RetryOptions{Retryable: true, MaxAttempts: maxAttempts})
	if cfg.Endpoint != "" {
		result.SetEndpoint(cfg.Endpoint)
	}
	return result, nil
}

func stringValue(value *string) string { return tea.StringValue(value) }
