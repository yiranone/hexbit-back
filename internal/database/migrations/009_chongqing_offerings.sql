-- Provider-backed catalog entries used by the Chongqing second-phase console.
-- The codes are stable platform offering ids; Alibaba instance type mapping
-- remains a private deployment configuration concern.
INSERT IGNORE INTO offerings
    (code, name, category, region_id, zone, cpu_model, vcpu, memory_gib, gpu_model, gpu_count, gpu_memory_gib, disk_gib, network_mbps, price_hourly, price_monthly, currency, stock)
SELECT 'cq-c4', '通用型 C4', 'cpu', id, 'cn-cq-02-a', 'AMD EPYC', 4, 16, NULL, 0, 0, 80, 500, 0.12, 68.00, 'USDT', 100
FROM regions WHERE code='cn-cq-2';
INSERT IGNORE INTO offerings
    (code, name, category, region_id, zone, cpu_model, vcpu, memory_gib, gpu_model, gpu_count, gpu_memory_gib, disk_gib, network_mbps, price_hourly, price_monthly, currency, stock)
SELECT 'cq-c8', '计算型 C8', 'cpu', id, 'cn-cq-02-b', 'AMD EPYC', 8, 32, NULL, 0, 0, 160, 1000, 0.24, 136.00, 'USDT', 100
FROM regions WHERE code='cn-cq-2';
INSERT IGNORE INTO offerings
    (code, name, category, region_id, zone, cpu_model, vcpu, memory_gib, gpu_model, gpu_count, gpu_memory_gib, disk_gib, network_mbps, price_hourly, price_monthly, currency, stock)
SELECT 'cq-a10', 'GPU 型 A10', 'gpu', id, 'cn-cq-02-a', 'AMD EPYC', 16, 64, 'NVIDIA A10', 1, 24, 320, 2000, 18.50, 10656.00, 'USDT', 50
FROM regions WHERE code='cn-cq-2';
INSERT IGNORE INTO offerings
    (code, name, category, region_id, zone, cpu_model, vcpu, memory_gib, gpu_model, gpu_count, gpu_memory_gib, disk_gib, network_mbps, price_hourly, price_monthly, currency, stock)
SELECT 'cq-a100', 'GPU 型 A100', 'gpu', id, 'cn-cq-02-a', 'AMD EPYC', 32, 128, 'NVIDIA A100', 1, 40, 480, 5000, 48.00, 27648.00, 'USDT', 20
FROM regions WHERE code='cn-cq-2';
