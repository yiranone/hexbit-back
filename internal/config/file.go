package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type fileConfig struct {
	Environment        string       `json:"environment"`
	HTTPAddr           string       `json:"http_addr"`
	Database           fileDatabase `json:"database"`
	JWT                fileJWT      `json:"jwt"`
	CORSAllowedOrigins []string     `json:"cors_allowed_origins"`
	MigrateOnStart     bool         `json:"migrate_on_start"`
	EnableDemoTopUp    bool         `json:"enable_demo_top_up"`
	BillingMode        string       `json:"billing_mode"`
	Alibaba            fileAlibaba  `json:"aliyun"`
}

type fileDatabase struct {
	Address         string `json:"address"`
	Name            string `json:"name"`
	User            string `json:"user"`
	Password        string `json:"password"`
	MaxOpenConns    int    `json:"max_open_conns"`
	MaxIdleConns    int    `json:"max_idle_conns"`
	ConnMaxLifetime string `json:"conn_max_lifetime"`
	ConnMaxIdleTime string `json:"conn_max_idle_time"`
}

type fileJWT struct {
	Secret         string `json:"secret"`
	Issuer         string `json:"issuer"`
	AccessTokenTTL string `json:"access_token_ttl"`
}

type fileAlibaba struct {
	Enabled                bool              `json:"enabled"`
	AccountID              string            `json:"account_id"`
	RegionID               string            `json:"region_id"`
	RoleARN                string            `json:"role_arn"`
	RoleSessionName        string            `json:"role_session_name"`
	AccessKeyID            string            `json:"access_key_id"`
	AccessKeySecret        string            `json:"access_key_secret"`
	SecurityToken          string            `json:"security_token"`
	Endpoint               string            `json:"endpoint"`
	RequestTimeout         string            `json:"request_timeout"`
	MaxRetries             int               `json:"max_retries"`
	MarkupRate             float64           `json:"markup_rate"`
	DefaultInstanceType    string            `json:"default_instance_type"`
	DefaultImageID         string            `json:"default_image_id"`
	DefaultVSwitchID       string            `json:"default_vswitch_id"`
	DefaultSecurityGroupID string            `json:"default_security_group_id"`
	InstanceTypeMap        map[string]string `json:"instance_type_map"`
}

func readFile(path string) (fileConfig, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return fileConfig{}, err
	}
	var values fileConfig
	if err := json.Unmarshal(content, &values); err != nil {
		return fileConfig{}, fmt.Errorf("decode JSON: %w", err)
	}
	return values, nil
}
