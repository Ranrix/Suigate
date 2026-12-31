-- =============================================================
-- Schema for tenants and API keys (matches the SQL in internal/pgstore)
--
-- Apply with:
--   psql "$POSTGRES_DSN" -f migrations/0001_init_tenants.sql
-- or:
--   docker exec -i gateway-postgres psql -U gateway -d gateway_db \
--     < migrations/0001_init_tenants.sql
--
-- The sui_ table prefix is historical and hard-coded in the application SQL;
-- renaming requires updating internal/pgstore/tenant_store.go as well.
-- =============================================================

-- Tenants: rate-limit/quota parameters live on the tenant and are loaded after authentication
CREATE TABLE IF NOT EXISTS sui_tenants (
    id         TEXT PRIMARY KEY,
    name       TEXT        NOT NULL,
    rps        DOUBLE PRECISION NOT NULL DEFAULT 1,   -- token bucket rate: tokens refilled per second
    burst      INTEGER     NOT NULL DEFAULT 1,        -- token bucket capacity: allowed burst size
    daily_cap  INTEGER     NOT NULL DEFAULT 0,        -- daily request quota (0 = unlimited; interpreted by the application)
    status     TEXT        NOT NULL DEFAULT 'active', -- active / suspended; only active is allowed through
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT sui_tenants_status_check CHECK (status IN ('active', 'suspended'))
);

-- API keys: only the SHA-256 of the plaintext key is stored, so a database leak does not expose raw keys
CREATE TABLE IF NOT EXISTS sui_api_keys (
    key_hash   TEXT PRIMARY KEY,                      -- hex of sha256(plaintext key)
    tenant_id  TEXT        NOT NULL REFERENCES sui_tenants (id) ON DELETE CASCADE,
    label      TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    revoked_at TIMESTAMPTZ                            -- non-NULL means revoked; excluded during authentication
);

-- Authentication filters on key_hash + revoked_at, and the key_hash primary key suffices for that;
-- this index serves admin operations such as listing/revoking all keys of a tenant.
CREATE INDEX IF NOT EXISTS idx_sui_api_keys_tenant_id ON sui_api_keys (tenant_id);
