-- cn-chongqing is a console/provider region label used by the reference
-- platform, not an Alibaba Cloud public ECS region. Keep existing records for
-- audit, but prevent it from being selected for new Alibaba accounts.
UPDATE aliyun_regions SET status='disabled' WHERE code='cn-chongqing';

INSERT IGNORE INTO aliyun_regions (public_id, code, name, status)
VALUES ('aliyun-region-cn-chengdu', 'cn-chengdu', '中国成都', 'active');

INSERT IGNORE INTO aliyun_zones (public_id, region_id, zone_code, name, status)
SELECT 'aliyun-zone-cn-chengdu-a', id, 'cn-chengdu-a', '可用区 A', 'active' FROM aliyun_regions WHERE code='cn-chengdu'
UNION ALL SELECT 'aliyun-zone-cn-chengdu-b', id, 'cn-chengdu-b', '可用区 B', 'active' FROM aliyun_regions WHERE code='cn-chengdu'
UNION ALL SELECT 'aliyun-zone-cn-chengdu-c', id, 'cn-chengdu-c', '可用区 C', 'active' FROM aliyun_regions WHERE code='cn-chengdu';
