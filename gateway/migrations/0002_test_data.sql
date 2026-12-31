-- =============================================================
-- 0002_test_data.sql - development / test fixtures. DO NOT run in production.
--
-- Plaintext test keys (only their sha256 is stored below):
--   tenant-a  sk-test-tenant-a          active
--   tenant-a  sk-test-tenant-a-revoked  revoked (should return 401)
--   tenant-b  sk-test-tenant-b          active
--   tenant-c  sk-test-tenant-c          tenant suspended (should return 401)
--
-- Re-runnable: rows are upserted / skipped on conflict.
-- Verify a hash locally with:  echo -n 'sk-test-tenant-a' | sha256sum
--
-- Apply with:
--   docker exec -i gateway-postgres psql -U gateway -d gateway_db \
--     < migrations/0002_test_data.sql
-- =============================================================

BEGIN;

INSERT INTO sui_tenants (id, name, rps, burst, daily_cap, status) VALUES
    ('tenant-a', 'Order System A',    2, 2, 1000, 'active'),    -- low limits: easy to hit 429
    ('tenant-b', 'Order System B',    5, 5, 4000, 'active'),
    ('tenant-c', 'Suspended Tenant',  1, 1,  100, 'suspended')  -- authentication should fail
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name, rps = EXCLUDED.rps, burst = EXCLUDED.burst,
    daily_cap = EXCLUDED.daily_cap, status = EXCLUDED.status, updated_at = now();

INSERT INTO sui_api_keys (key_hash, tenant_id, label, revoked_at) VALUES
    ('704b02feb99d633c972bdaa2fe0347f27d18af2626c2767c52f5130d456ed49e', 'tenant-a', 'test',         NULL),
    ('4efdae68d62f0250807706a5284e3a80533b519762ba41bf9765ea4b67e391a6', 'tenant-a', 'test-revoked', '2026-01-01 00:00:00+00'),
    ('003ceed40cc8794f4a9d042317977dd9ff08ca6313b942a18b377bb619e7f2c6', 'tenant-b', 'test',         NULL),
    ('fe6d23898acc5cc780d5925eb6c05e4c0877e197f264e0bc15d3606de9df6246', 'tenant-c', 'test',         NULL)
ON CONFLICT (key_hash) DO NOTHING;

-- Sample usage: two billable successes and one refunded 502, for testing cmd/billing
INSERT INTO sui_usage_logs
    (request_id, tenant_id, model, status, billable, input_tokens, output_tokens, cost_micro, latency_ms, created_at)
VALUES
    ('test-0001', 'tenant-a', 'qwen2.5', 200, true,  30, 29, 234, 5169, '2026-12-01 10:00:00+08'),
    ('test-0002', 'tenant-a', 'qwen2.5', 200, true,  30, 10, 120,  497, '2026-12-01 10:05:00+08'),
    ('test-0003', 'tenant-a', 'qwen2.5', 502, false,  0,  0,   0,    4, '2026-12-01 10:06:00+08'),
    ('test-0004', 'tenant-b', 'qwen2.5', 200, true,  30, 40, 300, 4911, '2026-12-01 11:00:00+08')
ON CONFLICT (request_id) DO NOTHING;

COMMIT;

-- Then try:
--   go run ./cmd/billing -config config/config.yaml -tz Asia/Shanghai rollup -day 2026-12-01
--   go run ./cmd/billing -config config/config.yaml -tz Asia/Shanghai invoice -month 2026-12
-- Expected: tenant-a 2 requests / cost 354 micro, tenant-b 1 request / cost 300 micro.
