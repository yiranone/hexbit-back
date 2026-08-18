package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

const defaultConfigFile = "config/config.local.json"

type Config struct {
	Environment        string
	HTTPAddr           string
	DBAddr             string
	DBName             string
	DBUser             string
	DBPassword         string
	DBMaxOpenConns     int
	DBMaxIdleConns     int
	DBConnMaxLifetime  time.Duration
	DBConnMaxIdleTime  time.Duration
	JWTSecret          string
	JWTIssuer          string
	AccessTokenTTL     time.Duration
	CORSAllowedOrigins []string
	MigrateOnStart     bool
	EnableDemoTopUp    bool
	BillingMode        string
	Alibaba            AlibabaConfig
}

// AlibabaConfig contains provider credentials and runtime settings. Prefer
// RoleARN or the SDK's ambient credential chain over long-lived access keys.
type AlibabaConfig struct {
	Enabled                bool
	AccountID              string
	RegionID               string
	RoleARN                string
	RoleSessionName        string
	AccessKeyID            string
	AccessKeySecret        string
	SecurityToken          string
	Endpoint               string
	RequestTimeout         time.Duration
	MaxRetries             int
	MarkupRate             float64
	DefaultInstanceType    string
	DefaultImageID         string
	DefaultVSwitchID       string
	DefaultSecurityGroupID string
	InstanceTypeMap        map[string]string
}

func Load() (Config, error) {
	path := env("CONFIG_FILE", defaultConfigFile)
	fileValues, err := readFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("read configuration file %q: %w", path, err)
	}

	maxLifetime := parseDuration(fileValues.Database.ConnMaxLifetime, 5*time.Minute)
	maxIdleTime := parseDuration(fileValues.Database.ConnMaxIdleTime, 30*time.Second)
	tokenTTL := parseDuration(fileValues.JWT.AccessTokenTTL, 2*time.Hour)
	alibabaTimeout := parseDuration(fileValues.Alibaba.RequestTimeout, 10*time.Second)
	origins := fileValues.CORSAllowedOrigins
	if len(origins) == 0 {
		origins = []string{"http://localhost:5173", "http://127.0.0.1:5173"}
	}
	if value := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS")); value != "" {
		origins = splitCSV(value)
	}

	cfg := Config{
		Environment:        env("APP_ENV", fallback(fileValues.Environment, "development")),
		HTTPAddr:           env("HTTP_ADDR", fallback(fileValues.HTTPAddr, ":8080")),
		DBAddr:             env("DB_ADDR", fallback(fileValues.Database.Address, "127.0.0.1:3306")),
		DBName:             env("DB_NAME", fallback(fileValues.Database.Name, "hexbit_dev")),
		DBUser:             env("DB_USER", fileValues.Database.User),
		DBPassword:         env("DB_PASSWORD", fileValues.Database.Password),
		DBMaxOpenConns:     envInt("DB_MAX_OPEN_CONNS", positiveOr(fileValues.Database.MaxOpenConns, 25)),
		DBMaxIdleConns:     envInt("DB_MAX_IDLE_CONNS", positiveOr(fileValues.Database.MaxIdleConns, 10)),
		DBConnMaxLifetime:  envDuration("DB_CONN_MAX_LIFETIME", maxLifetime),
		DBConnMaxIdleTime:  envDuration("DB_CONN_MAX_IDLE_TIME", maxIdleTime),
		JWTSecret:          env("JWT_SECRET", fileValues.JWT.Secret),
		JWTIssuer:          env("JWT_ISSUER", fallback(fileValues.JWT.Issuer, "hexbit-api")),
		AccessTokenTTL:     envDuration("ACCESS_TOKEN_TTL", tokenTTL),
		CORSAllowedOrigins: origins,
		MigrateOnStart:     envBool("MIGRATE_ON_START", fileValues.MigrateOnStart),
		EnableDemoTopUp:    envBool("ENABLE_DEMO_TOPUP", fileValues.EnableDemoTopUp),
		BillingMode:        fallback(env("BILLING_MODE", fileValues.BillingMode), "platform"),
		Alibaba: AlibabaConfig{
			Enabled:                envBool("ALIYUN_ENABLED", fileValues.Alibaba.Enabled),
			AccountID:              env("ALIYUN_ACCOUNT_ID", fileValues.Alibaba.AccountID),
			RegionID:               env("ALIYUN_REGION_ID", fallback(fileValues.Alibaba.RegionID, "cn-hangzhou")),
			RoleARN:                env("ALIYUN_ROLE_ARN", fileValues.Alibaba.RoleARN),
			RoleSessionName:        env("ALIYUN_ROLE_SESSION_NAME", fallback(fileValues.Alibaba.RoleSessionName, "hexbit-platform")),
			AccessKeyID:            env("ALIYUN_ACCESS_KEY_ID", fileValues.Alibaba.AccessKeyID),
			AccessKeySecret:        env("ALIYUN_ACCESS_KEY_SECRET", fileValues.Alibaba.AccessKeySecret),
			SecurityToken:          env("ALIYUN_SECURITY_TOKEN", fileValues.Alibaba.SecurityToken),
			Endpoint:               env("ALIYUN_ENDPOINT", fileValues.Alibaba.Endpoint),
			RequestTimeout:         envDuration("ALIYUN_REQUEST_TIMEOUT", alibabaTimeout),
			MaxRetries:             envInt("ALIYUN_MAX_RETRIES", positiveOr(fileValues.Alibaba.MaxRetries, 3)),
			MarkupRate:             envFloat("PLATFORM_MARKUP_RATE", fileValues.Alibaba.MarkupRate),
			DefaultInstanceType:    env("ALIYUN_DEFAULT_INSTANCE_TYPE", fileValues.Alibaba.DefaultInstanceType),
			DefaultImageID:         env("ALIYUN_DEFAULT_IMAGE_ID", fileValues.Alibaba.DefaultImageID),
			DefaultVSwitchID:       env("ALIYUN_DEFAULT_VSWITCH_ID", fileValues.Alibaba.DefaultVSwitchID),
			DefaultSecurityGroupID: env("ALIYUN_DEFAULT_SECURITY_GROUP_ID", fileValues.Alibaba.DefaultSecurityGroupID),
			InstanceTypeMap:        fileValues.Alibaba.InstanceTypeMap,
		},
	}
	if cfg.BillingMode != "platform" && cfg.BillingMode != "pass_through" {
		return Config{}, errors.New("billing mode must be platform or pass_through")
	}
	if cfg.DBUser == "" || cfg.DBPassword == "" {
		return Config{}, errors.New("database user and password are required in the config file or environment")
	}
	if len(cfg.JWTSecret) < 32 {
		return Config{}, errors.New("JWT secret must contain at least 32 characters")
	}
	return cfg, nil
}

func fallback(value, defaultValue string) string {
	if strings.TrimSpace(value) == "" {
		return defaultValue
	}
	return value
}

func positiveOr(value, defaultValue int) int {
	if value <= 0 {
		return defaultValue
	}
	return value
}

func parseDuration(value string, defaultValue time.Duration) time.Duration {
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return defaultValue
	}
	return parsed
}
