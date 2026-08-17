INSERT IGNORE INTO users (public_id, email, password_hash, display_name, role, status)
VALUES ('usr_admin_test', 'admin', '$2a$10$CHHeQ30lDXG0UiW4eGqM4.7zjxRiAbeQ0lC6bwRquUstCp/DY.btq', 'Admin', 'owner', 'active');

INSERT IGNORE INTO wallets (user_id, currency, balance)
SELECT id, 'USDT', 0
FROM users
WHERE email = 'admin';

INSERT IGNORE INTO resource_groups (user_id, name, description)
SELECT id, '默认资源组', '开发测试账号默认资源组'
FROM users
WHERE email = 'admin';
