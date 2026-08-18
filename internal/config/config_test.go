package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	useMissingConfigFile(t)
	t.Setenv("DB_USER", "test-user")
	t.Setenv("DB_PASSWORD", "test-password")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("ACCESS_TOKEN_TTL", "45m")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://console.example.com, https://admin.example.com")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HTTPAddr != ":9090" || cfg.AccessTokenTTL != 45*time.Minute {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if len(cfg.CORSAllowedOrigins) != 2 || cfg.CORSAllowedOrigins[1] != "https://admin.example.com" {
		t.Fatalf("unexpected origins: %#v", cfg.CORSAllowedOrigins)
	}
	if cfg.BillingMode != "platform" || cfg.Alibaba.RegionID != "cn-hangzhou" {
		t.Fatalf("unexpected provider defaults: billing=%q region=%q", cfg.BillingMode, cfg.Alibaba.RegionID)
	}
}

func TestLoadRejectsShortJWTSecret(t *testing.T) {
	useMissingConfigFile(t)
	t.Setenv("DB_USER", "test-user")
	t.Setenv("DB_PASSWORD", "test-password")
	t.Setenv("JWT_SECRET", "too-short")

	if _, err := Load(); err == nil {
		t.Fatal("Load() expected an error for a short JWT secret")
	}
}

func TestLoadFromJSONFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	content := `{
		"environment":"test",
		"http_addr":"127.0.0.1:19090",
		"database":{"address":"db.example:3306","name":"test_db","user":"file-user","password":"file-password","max_open_conns":12,"max_idle_conns":4,"conn_max_lifetime":"3m","conn_max_idle_time":"20s"},
		"jwt":{"secret":"01234567890123456789012345678901","issuer":"file-test","access_token_ttl":"30m"},
		"cors_allowed_origins":["https://console.example.com"],
		"enable_demo_top_up":true,
		"billing_mode":"platform",
		"aliyun":{"enabled":true,"region_id":"cn-shanghai","request_timeout":"15s","instance_type_map":{"c-32":"ecs.g7.8xlarge"}}
	}`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	t.Setenv("CONFIG_FILE", path)
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("JWT_SECRET", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.DBUser != "file-user" || cfg.DBName != "test_db" || cfg.HTTPAddr != "127.0.0.1:19090" {
		t.Fatalf("unexpected file config: %+v", cfg)
	}
	if cfg.AccessTokenTTL != 30*time.Minute || cfg.DBConnMaxLifetime != 3*time.Minute || !cfg.EnableDemoTopUp {
		t.Fatalf("unexpected parsed values: %+v", cfg)
	}
	if !cfg.Alibaba.Enabled || cfg.Alibaba.RegionID != "cn-shanghai" || cfg.Alibaba.RequestTimeout != 15*time.Second || cfg.Alibaba.InstanceTypeMap["c-32"] != "ecs.g7.8xlarge" {
		t.Fatalf("unexpected aliyun config: %+v", cfg.Alibaba)
	}
}

func TestEnvironmentOverridesJSONFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	content := `{"database":{"user":"file-user","password":"file-password"},"jwt":{"secret":"01234567890123456789012345678901"}}`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	t.Setenv("CONFIG_FILE", path)
	t.Setenv("DB_USER", "environment-user")
	t.Setenv("HTTP_ADDR", ":19999")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.DBUser != "environment-user" || cfg.HTTPAddr != ":19999" {
		t.Fatalf("environment override failed: %+v", cfg)
	}
}

func useMissingConfigFile(t *testing.T) {
	t.Helper()
	t.Setenv("CONFIG_FILE", filepath.Join(t.TempDir(), "missing.json"))
}
