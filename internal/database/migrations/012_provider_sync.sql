-- Provider inventory reconciliation. Snapshots are kept per cloud account so
-- an account can be synchronized before it is assigned to a tenant user.
CREATE TABLE IF NOT EXISTS provider_sync_jobs (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id VARCHAR(40) NOT NULL,
    provider_account_id BIGINT UNSIGNED NOT NULL,
    name VARCHAR(100) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    interval_seconds INT UNSIGNED NOT NULL DEFAULT 3600,
    resource_types VARCHAR(255) NOT NULL DEFAULT 'instance,vpc,subnet,eip,disk,security_group,mysql,redis',
    last_run_at DATETIME(6) NULL,
    next_run_at DATETIME(6) NULL,
    last_status VARCHAR(24) NOT NULL DEFAULT 'never',
    last_error VARCHAR(500) NULL,
    last_synced_count INT UNSIGNED NOT NULL DEFAULT 0,
    created_by BIGINT UNSIGNED NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_provider_sync_job_public_id (public_id),
    UNIQUE KEY uk_provider_sync_job_account_name (provider_account_id, name),
    KEY idx_provider_sync_job_due (enabled, next_run_at),
    CONSTRAINT fk_provider_sync_job_account FOREIGN KEY (provider_account_id) REFERENCES provider_accounts(id) ON DELETE CASCADE,
    CONSTRAINT fk_provider_sync_job_creator FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS provider_sync_runs (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id VARCHAR(40) NOT NULL,
    job_id BIGINT UNSIGNED NOT NULL,
    trigger_type VARCHAR(16) NOT NULL,
    status VARCHAR(24) NOT NULL DEFAULT 'queued',
    started_at DATETIME(6) NULL,
    finished_at DATETIME(6) NULL,
    synced_count INT UNSIGNED NOT NULL DEFAULT 0,
    error_message VARCHAR(500) NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_provider_sync_run_public_id (public_id),
    KEY idx_provider_sync_run_job (job_id, created_at),
    CONSTRAINT fk_provider_sync_run_job FOREIGN KEY (job_id) REFERENCES provider_sync_jobs(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS provider_sync_resources (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    provider_account_id BIGINT UNSIGNED NOT NULL,
    resource_type VARCHAR(32) NOT NULL,
    provider_resource_id VARCHAR(128) NOT NULL,
    region_id VARCHAR(64) NULL,
    name VARCHAR(255) NULL,
    status VARCHAR(64) NOT NULL DEFAULT 'available',
    metadata JSON NULL,
    first_seen_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    last_seen_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_provider_sync_resource (provider_account_id, resource_type, provider_resource_id),
    KEY idx_provider_sync_resource_account (provider_account_id, resource_type, status),
    CONSTRAINT fk_provider_sync_resource_account FOREIGN KEY (provider_account_id) REFERENCES provider_accounts(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
