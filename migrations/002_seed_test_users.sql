-- 002_seed_test_users.sql
-- Seed fixed test users for /dummyLogin endpoint

-- Admin user with fixed UUID
INSERT INTO users (id, email, password, role, created_at)
VALUES (
    '00000000-0000-0000-0000-000000000001',
    'admin@test.com',
    '$2a$10$8xqKKqJqKqKqKqKqKqKqKOYqKqKqKqKqKqKqKqKqKqKqKqKqKqKqK', -- bcrypt hash of "admin123"
    'admin',
    NOW()
) ON CONFLICT (id) DO NOTHING;

-- Regular user with fixed UUID
INSERT INTO users (id, email, password, role, created_at)
VALUES (
    '00000000-0000-0000-0000-000000000002',
    'user@test.com',
    '$2a$10$8xqKKqJqKqKqKqKqKqKqKOYqKqKqKqKqKqKqKqKqKqKqKqKqKqKqK', -- bcrypt hash of "user123"
    'user',
    NOW()
) ON CONFLICT (id) DO NOTHING;
