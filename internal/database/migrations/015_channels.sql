-- A channel is a tenant grouping. User-owned resources inherit their channel
-- through users.channel_id, so reassignment does not require rewriting assets.
CREATE TABLE IF NOT EXISTS channels (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id VARCHAR(40) NOT NULL,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(100) NOT NULL,
    description VARCHAR(255) NOT NULL DEFAULT '',
    status ENUM('active', 'disabled') NOT NULL DEFAULT 'active',
    created_by BIGINT UNSIGNED NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_channels_public_id (public_id),
    UNIQUE KEY uk_channels_code (code),
    KEY idx_channels_status (status),
    CONSTRAINT fk_channel_creator FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE users
    ADD COLUMN channel_id BIGINT UNSIGNED NULL AFTER role,
    ADD KEY idx_users_channel_id (channel_id),
    ADD CONSTRAINT fk_users_channel FOREIGN KEY (channel_id) REFERENCES channels(id) ON DELETE SET NULL;
