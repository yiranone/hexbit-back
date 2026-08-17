CREATE TABLE IF NOT EXISTS users (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id VARCHAR(40) NOT NULL,
    email VARCHAR(190) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    display_name VARCHAR(100) NOT NULL,
    role ENUM('owner', 'admin', 'member', 'viewer') NOT NULL DEFAULT 'member',
    status ENUM('active', 'disabled') NOT NULL DEFAULT 'active',
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_users_public_id (public_id),
    UNIQUE KEY uk_users_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS wallets (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NOT NULL,
    currency CHAR(8) NOT NULL DEFAULT 'USDT',
    balance DECIMAL(20,8) NOT NULL DEFAULT 0,
    version BIGINT UNSIGNED NOT NULL DEFAULT 0,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_wallet_user_currency (user_id, currency),
    CONSTRAINT fk_wallet_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS wallet_transactions (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id VARCHAR(40) NOT NULL,
    wallet_id BIGINT UNSIGNED NOT NULL,
    kind ENUM('topup', 'charge', 'refund', 'adjustment') NOT NULL,
    amount DECIMAL(20,8) NOT NULL,
    balance_after DECIMAL(20,8) NOT NULL,
    reference_type VARCHAR(40) NULL,
    reference_id VARCHAR(64) NULL,
    idempotency_key VARCHAR(100) NULL,
    description VARCHAR(255) NOT NULL DEFAULT '',
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_wallet_tx_public_id (public_id),
    UNIQUE KEY uk_wallet_tx_idempotency (wallet_id, idempotency_key),
    KEY idx_wallet_tx_created (wallet_id, created_at),
    CONSTRAINT fk_wallet_tx_wallet FOREIGN KEY (wallet_id) REFERENCES wallets(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS regions (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    code VARCHAR(32) NOT NULL,
    name VARCHAR(80) NOT NULL,
    country VARCHAR(80) NOT NULL,
    status ENUM('active', 'maintenance', 'disabled') NOT NULL DEFAULT 'active',
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_regions_code (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS offerings (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(100) NOT NULL,
    category ENUM('cpu', 'gpu', 'bare_metal') NOT NULL,
    region_id BIGINT UNSIGNED NOT NULL,
    zone VARCHAR(64) NOT NULL,
    cpu_model VARCHAR(120) NOT NULL,
    vcpu INT UNSIGNED NOT NULL,
    memory_gib INT UNSIGNED NOT NULL,
    gpu_model VARCHAR(120) NULL,
    gpu_count INT UNSIGNED NOT NULL DEFAULT 0,
    gpu_memory_gib INT UNSIGNED NOT NULL DEFAULT 0,
    disk_gib INT UNSIGNED NOT NULL,
    network_mbps INT UNSIGNED NOT NULL,
    price_hourly DECIMAL(18,8) NULL,
    price_monthly DECIMAL(18,8) NULL,
    currency CHAR(8) NOT NULL DEFAULT 'USDT',
    stock INT UNSIGNED NOT NULL DEFAULT 0,
    status ENUM('active', 'sold_out', 'disabled') NOT NULL DEFAULT 'active',
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_offerings_code_region_zone (code, region_id, zone),
    KEY idx_offerings_search (category, region_id, status),
    CONSTRAINT fk_offering_region FOREIGN KEY (region_id) REFERENCES regions(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS resource_groups (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NOT NULL,
    name VARCHAR(100) NOT NULL,
    description VARCHAR(255) NOT NULL DEFAULT '',
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_resource_group_name (user_id, name),
    CONSTRAINT fk_resource_group_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS instances (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id VARCHAR(40) NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    offering_id BIGINT UNSIGNED NOT NULL,
    resource_group_id BIGINT UNSIGNED NULL,
    name VARCHAR(100) NOT NULL,
    status ENUM('provisioning', 'running', 'stopped', 'error', 'deleted') NOT NULL DEFAULT 'provisioning',
    billing_mode ENUM('hourly', 'monthly') NOT NULL,
    duration_months INT UNSIGNED NULL,
    auto_renew BOOLEAN NOT NULL DEFAULT FALSE,
    image VARCHAR(120) NOT NULL,
    vpc VARCHAR(100) NOT NULL DEFAULT 'default',
    public_ip VARCHAR(45) NULL,
    private_ip VARCHAR(45) NULL,
    started_at DATETIME(6) NULL,
    expires_at DATETIME(6) NULL,
    deleted_at DATETIME(6) NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_instances_public_id (public_id),
    KEY idx_instances_user_status (user_id, status, created_at),
    CONSTRAINT fk_instance_user FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT fk_instance_offering FOREIGN KEY (offering_id) REFERENCES offerings(id),
    CONSTRAINT fk_instance_resource_group FOREIGN KEY (resource_group_id) REFERENCES resource_groups(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS instance_events (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    instance_id BIGINT UNSIGNED NOT NULL,
    actor_user_id BIGINT UNSIGNED NOT NULL,
    action VARCHAR(40) NOT NULL,
    from_status VARCHAR(30) NULL,
    to_status VARCHAR(30) NULL,
    detail JSON NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    KEY idx_instance_events_instance (instance_id, created_at),
    CONSTRAINT fk_instance_event_instance FOREIGN KEY (instance_id) REFERENCES instances(id),
    CONSTRAINT fk_instance_event_actor FOREIGN KEY (actor_user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS api_keys (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id VARCHAR(40) NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    name VARCHAR(100) NOT NULL,
    key_prefix VARCHAR(24) NOT NULL,
    secret_hash CHAR(64) NOT NULL,
    permission_scope VARCHAR(100) NOT NULL DEFAULT 'models:*',
    monthly_limit DECIMAL(18,8) NULL,
    monthly_used DECIMAL(18,8) NOT NULL DEFAULT 0,
    status ENUM('active', 'paused', 'revoked') NOT NULL DEFAULT 'active',
    last_used_at DATETIME(6) NULL,
    expires_at DATETIME(6) NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_api_keys_public_id (public_id),
    UNIQUE KEY uk_api_keys_secret_hash (secret_hash),
    KEY idx_api_keys_user_status (user_id, status),
    CONSTRAINT fk_api_key_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS ssh_keys (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id VARCHAR(40) NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    name VARCHAR(100) NOT NULL,
    public_key TEXT NOT NULL,
    fingerprint VARCHAR(128) NOT NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_ssh_keys_public_id (public_id),
    UNIQUE KEY uk_ssh_keys_user_name (user_id, name),
    CONSTRAINT fk_ssh_key_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS models (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    code VARCHAR(100) NOT NULL,
    name VARCHAR(120) NOT NULL,
    provider VARCHAR(80) NOT NULL,
    model_type VARCHAR(50) NOT NULL,
    context_tokens INT UNSIGNED NOT NULL,
    input_price_million DECIMAL(18,8) NOT NULL,
    output_price_million DECIMAL(18,8) NOT NULL,
    average_latency_ms INT UNSIGNED NOT NULL DEFAULT 0,
    status ENUM('stable', 'busy', 'disabled') NOT NULL DEFAULT 'stable',
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_models_code (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS model_usage_daily (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NOT NULL,
    api_key_id BIGINT UNSIGNED NULL,
    model_id BIGINT UNSIGNED NOT NULL,
    usage_date DATE NOT NULL,
    request_count BIGINT UNSIGNED NOT NULL DEFAULT 0,
    input_tokens BIGINT UNSIGNED NOT NULL DEFAULT 0,
    output_tokens BIGINT UNSIGNED NOT NULL DEFAULT 0,
    cost DECIMAL(18,8) NOT NULL DEFAULT 0,
    PRIMARY KEY (id),
    UNIQUE KEY uk_model_usage_dimension (user_id, api_key_id, model_id, usage_date),
    KEY idx_model_usage_user_date (user_id, usage_date),
    CONSTRAINT fk_model_usage_user FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT fk_model_usage_key FOREIGN KEY (api_key_id) REFERENCES api_keys(id),
    CONSTRAINT fk_model_usage_model FOREIGN KEY (model_id) REFERENCES models(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS monitor_alerts (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id VARCHAR(40) NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    instance_id BIGINT UNSIGNED NULL,
    name VARCHAR(150) NOT NULL,
    severity ENUM('critical', 'warning', 'info') NOT NULL,
    status ENUM('open', 'acknowledged', 'resolved') NOT NULL DEFAULT 'open',
    metric VARCHAR(80) NOT NULL,
    threshold VARCHAR(80) NOT NULL,
    message VARCHAR(255) NOT NULL,
    fired_at DATETIME(6) NOT NULL,
    resolved_at DATETIME(6) NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_monitor_alert_public_id (public_id),
    KEY idx_monitor_alert_user_status (user_id, status, fired_at),
    CONSTRAINT fk_monitor_alert_user FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT fk_monitor_alert_instance FOREIGN KEY (instance_id) REFERENCES instances(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS notifications (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id VARCHAR(40) NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    category VARCHAR(50) NOT NULL,
    title VARCHAR(150) NOT NULL,
    content TEXT NOT NULL,
    is_read BOOLEAN NOT NULL DEFAULT FALSE,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    read_at DATETIME(6) NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uk_notification_public_id (public_id),
    KEY idx_notification_user_read (user_id, is_read, created_at),
    CONSTRAINT fk_notification_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NULL,
    action VARCHAR(80) NOT NULL,
    resource_type VARCHAR(50) NOT NULL,
    resource_id VARCHAR(64) NULL,
    ip_address VARCHAR(45) NULL,
    user_agent VARCHAR(255) NULL,
    detail JSON NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    KEY idx_audit_user_created (user_id, created_at),
    CONSTRAINT fk_audit_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT IGNORE INTO regions (code, name, country) VALUES
    ('ap-sg-1', 'Singapore', 'Singapore'),
    ('ap-hk-1', 'Hong Kong', 'China'),
    ('ap-tk-1', 'Tokyo', 'Japan'),
    ('eu-fra-1', 'Frankfurt', 'Germany'),
    ('us-la-1', 'Los Angeles', 'United States'),
    ('cn-cq-2', 'China Chongqing 2', 'China');

INSERT IGNORE INTO offerings
    (code, name, category, region_id, zone, cpu_model, vcpu, memory_gib, gpu_model, gpu_count, gpu_memory_gib, disk_gib, network_mbps, price_hourly, price_monthly, currency, stock)
SELECT 'c-16', 'Compute C16', 'cpu', id, 'ap-sg-1a', 'AMD EPYC 9354P', 16, 64, NULL, 0, 0, 480, 1000, 0.084, NULL, 'USDT', 12 FROM regions WHERE code='ap-sg-1';
INSERT IGNORE INTO offerings
    (code, name, category, region_id, zone, cpu_model, vcpu, memory_gib, gpu_model, gpu_count, gpu_memory_gib, disk_gib, network_mbps, price_hourly, price_monthly, currency, stock)
SELECT 'gpu-4090', 'NVIDIA RTX 4090', 'gpu', id, 'ap-sg-1c', 'AMD EPYC', 16, 64, 'NVIDIA RTX 4090', 1, 24, 480, 1000, 0.420, 248.00, 'USDT', 18 FROM regions WHERE code='ap-sg-1';
INSERT IGNORE INTO offerings
    (code, name, category, region_id, zone, cpu_model, vcpu, memory_gib, gpu_model, gpu_count, gpu_memory_gib, disk_gib, network_mbps, price_hourly, price_monthly, currency, stock)
SELECT 'gpu-a100', 'NVIDIA A100 SXM', 'gpu', id, 'ap-hk-1b', 'AMD EPYC', 24, 180, 'NVIDIA A100', 1, 80, 1200, 2000, 0.960, 568.00, 'USDT', 11 FROM regions WHERE code='ap-hk-1';
INSERT IGNORE INTO offerings
    (code, name, category, region_id, zone, cpu_model, vcpu, memory_gib, gpu_model, gpu_count, gpu_memory_gib, disk_gib, network_mbps, price_hourly, price_monthly, currency, stock)
SELECT 'gpu-l40s', 'NVIDIA L40S', 'gpu', id, 'ap-tk-1a', 'AMD EPYC', 20, 96, 'NVIDIA L40S', 1, 48, 480, 2000, 0.720, 424.00, 'USDT', 4 FROM regions WHERE code='ap-tk-1';

INSERT IGNORE INTO models
    (code, name, provider, model_type, context_tokens, input_price_million, output_price_million, average_latency_ms, status)
VALUES
    ('qwen3-235b-a22b', 'Qwen3-235B-A22B', 'Qwen', 'text', 131072, 0.18, 0.72, 412, 'stable'),
    ('deepseek-v3.1', 'DeepSeek-V3.1', 'DeepSeek', 'reasoning', 131072, 0.14, 0.56, 536, 'stable'),
    ('glm-4.7', 'GLM-4.7', 'Zhipu AI', 'tools', 131072, 0.22, 0.88, 468, 'stable'),
    ('kimi-k2-instruct', 'Kimi-K2-Instruct', 'Moonshot', 'text', 262144, 0.20, 0.80, 621, 'busy');
