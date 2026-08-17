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
