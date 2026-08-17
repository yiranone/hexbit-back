CREATE TABLE IF NOT EXISTS orders (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id VARCHAR(40) NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    order_type ENUM('purchase', 'renewal', 'refund') NOT NULL DEFAULT 'purchase',
    status ENUM('pending_payment', 'processing', 'successful', 'payment_failed', 'creation_failed', 'cancelled') NOT NULL DEFAULT 'pending_payment',
    original_amount DECIMAL(20,8) NOT NULL,
    discount_amount DECIMAL(20,8) NOT NULL DEFAULT 0,
    final_amount DECIMAL(20,8) NOT NULL,
    currency CHAR(8) NOT NULL,
    payment_method VARCHAR(32) NULL,
    idempotency_key VARCHAR(100) NULL,
    paid_at DATETIME(6) NULL,
    effective_at DATETIME(6) NULL,
    finished_at DATETIME(6) NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_orders_public_id (public_id),
    UNIQUE KEY uk_orders_user_idempotency (user_id, idempotency_key),
    KEY idx_orders_user_status_created (user_id, status, created_at),
    CONSTRAINT fk_orders_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS order_items (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    order_id BIGINT UNSIGNED NOT NULL,
    offering_id BIGINT UNSIGNED NOT NULL,
    resource_name VARCHAR(100) NOT NULL,
    quantity INT UNSIGNED NOT NULL,
    billing_mode ENUM('hourly', 'monthly') NOT NULL,
    duration INT UNSIGNED NOT NULL,
    unit_price DECIMAL(20,8) NOT NULL,
    amount DECIMAL(20,8) NOT NULL,
    image VARCHAR(120) NOT NULL,
    vpc VARCHAR(100) NOT NULL DEFAULT 'default',
    private_ip VARCHAR(45) NULL,
    auto_renew BOOLEAN NOT NULL DEFAULT FALSE,
    resource_group_id BIGINT UNSIGNED NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    KEY idx_order_items_order (order_id),
    CONSTRAINT fk_order_items_order FOREIGN KEY (order_id) REFERENCES orders(id),
    CONSTRAINT fk_order_items_offering FOREIGN KEY (offering_id) REFERENCES offerings(id),
    CONSTRAINT fk_order_items_resource_group FOREIGN KEY (resource_group_id) REFERENCES resource_groups(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE instances
    ADD COLUMN order_id BIGINT UNSIGNED NULL AFTER resource_group_id,
    ADD KEY idx_instances_order (order_id),
    ADD CONSTRAINT fk_instances_order FOREIGN KEY (order_id) REFERENCES orders(id);
