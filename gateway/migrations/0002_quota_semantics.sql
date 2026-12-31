-- =============================================================
-- Define the semantics of daily_cap and reject invalid values at the database level.
--
--   daily_cap > 0  : daily request limit
--   daily_cap = 0  : unlimited (still counted in Redis so today's usage can be displayed)
--   daily_cap < 0  : invalid, rejected by the CHECK constraint below
--
-- Previously, 0 was treated as "limit of 0", causing every request for that tenant to get 429,
-- which contradicted the "0 means unlimited" comment in the 0001 schema script.
--
-- Note: sui_tenants.daily_cap defaults to 0, so a tenant created without daily_cap
-- is now unlimited. To require an explicit value instead, run
--   ALTER TABLE sui_tenants ALTER COLUMN daily_cap DROP DEFAULT;
-- so that an INSERT omitting it fails rather than silently granting unlimited quota.
--
-- Apply the same way as 0001:
--   docker exec -i gateway-postgres psql -U gateway -d gateway_db \
--     < migrations/0002_quota_semantics.sql
-- =============================================================

ALTER TABLE sui_tenants
    DROP CONSTRAINT IF EXISTS sui_tenants_daily_cap_check;

ALTER TABLE sui_tenants
    ADD CONSTRAINT sui_tenants_daily_cap_check CHECK (daily_cap >= 0);

COMMENT ON COLUMN sui_tenants.daily_cap IS
    'Daily request quota; 0 means unlimited (still counted); negative values are invalid';
