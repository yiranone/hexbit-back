CREATE TABLE IF NOT EXISTS provider_resources (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id VARCHAR(40) NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    resource_type VARCHAR(32) NOT NULL,
    provider_name VARCHAR(32) NOT NULL,
    provider_resource_id VARCHAR(128) NOT NULL,
    region_id VARCHAR(64) NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'available',
    metadata JSON NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_provider_resource_public_id (public_id),
    UNIQUE KEY uk_provider_resource_owner (user_id, resource_type, provider_name, provider_resource_id),
    KEY idx_provider_resource_lookup (user_id, resource_type, status),
    CONSTRAINT fk_provider_resource_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
