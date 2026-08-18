-- Provider identifiers are deliberately separate from customer-facing IDs.
-- They let reconciliation workers recover from network timeouts without
-- exposing Alibaba Cloud IDs as the public API contract.
ALTER TABLE instances
    ADD COLUMN provider_name VARCHAR(32) NOT NULL DEFAULT 'local' AFTER order_id,
    ADD COLUMN provider_resource_id VARCHAR(128) NULL AFTER provider_name,
    ADD COLUMN provider_region VARCHAR(64) NULL AFTER provider_resource_id,
    ADD COLUMN provider_status VARCHAR(32) NULL AFTER provider_region,
    ADD COLUMN provider_metadata JSON NULL AFTER provider_status,
    ADD COLUMN last_synced_at DATETIME(6) NULL AFTER provider_metadata,
    ADD UNIQUE KEY uk_instances_provider_resource (provider_name, provider_resource_id);

ALTER TABLE orders
    ADD COLUMN provider_order_id VARCHAR(128) NULL AFTER idempotency_key,
    ADD COLUMN provider_name VARCHAR(32) NOT NULL DEFAULT 'local' AFTER provider_order_id;

CREATE TABLE IF NOT EXISTS wallet_reservations (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id VARCHAR(40) NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    wallet_id BIGINT UNSIGNED NOT NULL,
    order_id BIGINT UNSIGNED NULL,
    amount DECIMAL(20,8) NOT NULL,
    currency CHAR(8) NOT NULL,
    status ENUM('held', 'captured', 'released') NOT NULL DEFAULT 'held',
    idempotency_key VARCHAR(100) NOT NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    captured_at DATETIME(6) NULL,
    released_at DATETIME(6) NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uk_wallet_reservation_public_id (public_id),
    UNIQUE KEY uk_wallet_reservation_idempotency (wallet_id, idempotency_key),
    KEY idx_wallet_reservation_status (status, created_at),
    CONSTRAINT fk_wallet_reservation_user FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT fk_wallet_reservation_wallet FOREIGN KEY (wallet_id) REFERENCES wallets(id),
    CONSTRAINT fk_wallet_reservation_order FOREIGN KEY (order_id) REFERENCES orders(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS resource_operations (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id VARCHAR(40) NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    resource_type VARCHAR(40) NOT NULL,
    resource_id VARCHAR(64) NOT NULL,
    operation VARCHAR(40) NOT NULL,
    status ENUM('queued', 'running', 'succeeded', 'failed', 'cancelled') NOT NULL DEFAULT 'queued',
    idempotency_key VARCHAR(100) NULL,
    provider_request_id VARCHAR(128) NULL,
    error_code VARCHAR(80) NULL,
    error_message VARCHAR(255) NULL,
    attempts INT UNSIGNED NOT NULL DEFAULT 0,
    next_retry_at DATETIME(6) NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    started_at DATETIME(6) NULL,
    finished_at DATETIME(6) NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uk_resource_operation_public_id (public_id),
    UNIQUE KEY uk_resource_operation_idempotency (user_id, idempotency_key),
    KEY idx_resource_operation_retry (status, next_retry_at),
    KEY idx_resource_operation_resource (resource_type, resource_id),
    CONSTRAINT fk_resource_operation_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
