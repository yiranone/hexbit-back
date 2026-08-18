CREATE TABLE IF NOT EXISTS aliyun_regions (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id VARCHAR(40) NOT NULL,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(100) NOT NULL,
    status VARCHAR(24) NOT NULL DEFAULT 'active',
    created_by BIGINT UNSIGNED NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_aliyun_region_public_id (public_id),
    UNIQUE KEY uk_aliyun_region_code (code),
    KEY idx_aliyun_region_status (status),
    CONSTRAINT fk_aliyun_region_creator FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS aliyun_zones (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id VARCHAR(40) NOT NULL,
    region_id BIGINT UNSIGNED NOT NULL,
    zone_code VARCHAR(100) NOT NULL,
    name VARCHAR(100) NOT NULL,
    status VARCHAR(24) NOT NULL DEFAULT 'active',
    created_by BIGINT UNSIGNED NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_aliyun_zone_public_id (public_id),
    UNIQUE KEY uk_aliyun_zone_region_code (region_id, zone_code),
    KEY idx_aliyun_zone_status (status),
    CONSTRAINT fk_aliyun_zone_region FOREIGN KEY (region_id) REFERENCES aliyun_regions(id) ON DELETE CASCADE,
    CONSTRAINT fk_aliyun_zone_creator FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT IGNORE INTO aliyun_regions (public_id, code, name, status)
VALUES
    ('aliyun-region-cn-chongqing', 'cn-chongqing', '中国重庆', 'active'),
    ('aliyun-region-cn-hangzhou', 'cn-hangzhou', '中国杭州', 'active'),
    ('aliyun-region-cn-shanghai', 'cn-shanghai', '中国上海', 'active'),
    ('aliyun-region-cn-beijing', 'cn-beijing', '中国北京', 'active'),
    ('aliyun-region-cn-shenzhen', 'cn-shenzhen', '中国深圳', 'active'),
    ('aliyun-region-cn-hongkong', 'cn-hongkong', '中国香港', 'active'),
    ('aliyun-region-ap-southeast-1', 'ap-southeast-1', '新加坡', 'active'),
    ('aliyun-region-ap-northeast-1', 'ap-northeast-1', '日本东京', 'active'),
    ('aliyun-region-us-west-1', 'us-west-1', '美国硅谷', 'active'),
    ('aliyun-region-eu-central-1', 'eu-central-1', '德国法兰克福', 'active');

INSERT IGNORE INTO aliyun_zones (public_id, region_id, zone_code, name, status)
SELECT 'aliyun-zone-cn-chongqing-a', id, 'cn-chongqing-a', '可用区 A', 'active' FROM aliyun_regions WHERE code='cn-chongqing'
UNION ALL SELECT 'aliyun-zone-cn-chongqing-b', id, 'cn-chongqing-b', '可用区 B', 'active' FROM aliyun_regions WHERE code='cn-chongqing'
UNION ALL SELECT 'aliyun-zone-cn-hangzhou-h', id, 'cn-hangzhou-h', '可用区 H', 'active' FROM aliyun_regions WHERE code='cn-hangzhou'
UNION ALL SELECT 'aliyun-zone-cn-hangzhou-i', id, 'cn-hangzhou-i', '可用区 I', 'active' FROM aliyun_regions WHERE code='cn-hangzhou'
UNION ALL SELECT 'aliyun-zone-cn-shanghai-a', id, 'cn-shanghai-a', '可用区 A', 'active' FROM aliyun_regions WHERE code='cn-shanghai'
UNION ALL SELECT 'aliyun-zone-cn-shanghai-b', id, 'cn-shanghai-b', '可用区 B', 'active' FROM aliyun_regions WHERE code='cn-shanghai'
UNION ALL SELECT 'aliyun-zone-cn-beijing-a', id, 'cn-beijing-a', '可用区 A', 'active' FROM aliyun_regions WHERE code='cn-beijing'
UNION ALL SELECT 'aliyun-zone-cn-beijing-b', id, 'cn-beijing-b', '可用区 B', 'active' FROM aliyun_regions WHERE code='cn-beijing'
UNION ALL SELECT 'aliyun-zone-cn-shenzhen-a', id, 'cn-shenzhen-a', '可用区 A', 'active' FROM aliyun_regions WHERE code='cn-shenzhen'
UNION ALL SELECT 'aliyun-zone-cn-shenzhen-b', id, 'cn-shenzhen-b', '可用区 B', 'active' FROM aliyun_regions WHERE code='cn-shenzhen';
