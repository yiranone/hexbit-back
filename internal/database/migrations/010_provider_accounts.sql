-- System-admin managed Alibaba Cloud accounts. Credentials are write-only
-- through the API and are never returned in list or detail responses.
CREATE TABLE IF NOT EXISTS provider_accounts (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id VARCHAR(40) NOT NULL,
    provider_name VARCHAR(32) NOT NULL DEFAULT 'aliyun',
    name VARCHAR(100) NOT NULL,
    account_id VARCHAR(128) NULL,
    region_id VARCHAR(64) NOT NULL,
    access_key_id VARCHAR(128) NULL,
    access_key_secret VARCHAR(255) NULL,
    security_token VARCHAR(512) NULL,
    role_arn VARCHAR(255) NULL,
    role_session_name VARCHAR(100) NULL,
    endpoint VARCHAR(255) NULL,
    default_instance_type VARCHAR(100) NULL,
    default_image_id VARCHAR(128) NULL,
    default_vswitch_id VARCHAR(128) NULL,
    default_security_group_id VARCHAR(128) NULL,
    status VARCHAR(24) NOT NULL DEFAULT 'active',
    created_by BIGINT UNSIGNED NULL,
    last_tested_at DATETIME(6) NULL,
    last_test_status VARCHAR(24) NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_provider_account_public_id (public_id),
    UNIQUE KEY uk_provider_account_name (provider_name, name),
    KEY idx_provider_account_status (provider_name, status),
    CONSTRAINT fk_provider_account_creator FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS provider_account_users (
    provider_account_id BIGINT UNSIGNED NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (provider_account_id, user_id),
    KEY idx_provider_account_user (user_id, is_default),
    CONSTRAINT fk_provider_account_user_account FOREIGN KEY (provider_account_id) REFERENCES provider_accounts(id) ON DELETE CASCADE,
    CONSTRAINT fk_provider_account_user_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE provider_resources
    ADD COLUMN provider_account_id BIGINT UNSIGNED NULL AFTER provider_name,
    ADD KEY idx_provider_resource_account (provider_account_id),
    ADD CONSTRAINT fk_provider_resource_account FOREIGN KEY (provider_account_id) REFERENCES provider_accounts(id) ON DELETE SET NULL;

ALTER TABLE instances
    ADD COLUMN provider_account_id BIGINT UNSIGNED NULL AFTER provider_name,
    ADD KEY idx_instance_provider_account (provider_account_id),
    ADD CONSTRAINT fk_instance_provider_account FOREIGN KEY (provider_account_id) REFERENCES provider_accounts(id) ON DELETE SET NULL;

-- The development login is the system administrator used by the local demo.
UPDATE users SET role='admin' WHERE email='admin' AND role='owner';
