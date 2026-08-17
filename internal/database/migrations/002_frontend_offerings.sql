INSERT IGNORE INTO offerings
    (code, name, category, region_id, zone, cpu_model, vcpu, memory_gib, disk_gib, network_mbps, price_hourly, currency, stock)
SELECT 'c-32', 'Compute C32', 'cpu', id, 'ap-hk-1b', 'AMD EPYC 9354P', 32, 128, 960, 2000, 0.158, 'USDT', 7 FROM regions WHERE code='ap-hk-1';

INSERT IGNORE INTO offerings
    (code, name, category, region_id, zone, cpu_model, vcpu, memory_gib, disk_gib, network_mbps, price_hourly, currency, stock)
SELECT 'p-24', 'Performance P24', 'cpu', id, 'ap-tk-1a', 'Intel Xeon 8470', 24, 96, 1024, 2000, 0.139, 'USDT', 3 FROM regions WHERE code='ap-tk-1';

INSERT IGNORE INTO offerings
    (code, name, category, region_id, zone, cpu_model, vcpu, memory_gib, disk_gib, network_mbps, price_hourly, currency, stock)
SELECT 'm-8', 'Memory M8', 'cpu', id, 'ap-sg-1b', 'AMD EPYC 9334', 8, 128, 480, 1000, 0.094, 'USDT', 9 FROM regions WHERE code='ap-sg-1';

INSERT IGNORE INTO offerings
    (code, name, category, region_id, zone, cpu_model, vcpu, memory_gib, disk_gib, network_mbps, price_hourly, currency, stock)
SELECT 'c-64', 'Compute C64', 'cpu', id, 'eu-fra-1a', 'AMD EPYC 9654', 64, 256, 1946, 5000, 0.312, 'USDT', 2 FROM regions WHERE code='eu-fra-1';

INSERT IGNORE INTO offerings
    (code, name, category, region_id, zone, cpu_model, vcpu, memory_gib, disk_gib, network_mbps, price_hourly, currency, stock)
SELECT 'e-4', 'Edge E4', 'cpu', id, 'us-la-1a', 'AMD EPYC 9174F', 4, 16, 160, 500, 0.028, 'USDT', 18 FROM regions WHERE code='us-la-1';
