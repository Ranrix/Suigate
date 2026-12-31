-- =============================================================
-- 0001_schema.sql - complete database schema for the gateway
--
-- Creates every table the gateway and its tools use:
--   sui_tenants        tenant master data (rate limit / quota parameters)
--   sui_api_keys       API keys (only the SHA-256 hash is stored)
--   sui_model_prices   per-model prices, versioned by effective_from
--   sui_usage_logs     one row per proxied request (written by the gateway)
--   sui_usage_daily    daily rollup (written by cmd/billing rollup)
--
-- Idempotent: safe to run repeatedly (IF NOT EXISTS everywhere).
--
-- Apply with:
--   docker exec -i gateway-postgres psql -U gateway -d gateway_db \
--     < migrations/0001_schema.sql
--
-- The sui_ table prefix is historical and hard-coded in the application SQL;
-- renaming requires updating internal/pgstore and internal/usage as well.
-- Amounts are integer micro-units (1 unit = 1,000,000 micro) to avoid float drift.
-- =============================================================

-- Tenants: rate-limit/quota parameters are loaded after authentication
CREATE TABLE IF NOT EXISTS sui_tenants (
    id         TEXT             PRIMARY KEY,
    name       TEXT             NOT NULL,
    rps        DOUBLE PRECISION NOT NULL DEFAULT 1,   -- token bucket refill rate (tokens/second)
    burst      INTEGER          NOT NULL DEFAULT 1,   -- token bucket capacity (max burst)
    daily_cap  INTEGER          NOT NULL DEFAULT 0,   -- daily request quota; 0 = unlimited (still counted)
    status     TEXT             NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ      NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ      NOT NULL DEFAULT now(),
    CONSTRAINT sui_tenants_status_check    CHECK (status IN ('active', 'suspended')),
    CONSTRAINT sui_tenants_rps_check       CHECK (rps > 0),
    CONSTRAINT sui_tenants_burst_check     CHECK (burst > 0),
    CONSTRAINT sui_tenants_daily_cap_check CHECK (daily_cap >= 0)
);
COMMENT ON COLUMN sui_tenants.daily_cap IS
    'Daily request quota; 0 = unlimited (still counted); negative values are invalid';
COMMENT ON COLUMN sui_tenants.status IS
    'active / suspended; only active tenants pass authentication';

-- API keys: only sha256(plaintext) is stored, so a database leak does not expose raw keys
CREATE TABLE IF NOT EXISTS sui_api_keys (
    key_hash   TEXT        PRIMARY KEY,               -- hex-encoded sha256 of the plaintext key
    tenant_id  TEXT        NOT NULL REFERENCES sui_tenants (id) ON DELETE CASCADE,
    label      TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    revoked_at TIMESTAMPTZ                            -- non-NULL = revoked; rejected during authentication
);
-- Authentication uses the key_hash primary key; this index serves per-tenant admin queries.
CREATE INDEX IF NOT EXISTS idx_sui_api_keys_tenant_id ON sui_api_keys (tenant_id);

-- Model prices: price changes never rewrite past bills (logs store the computed cost)
CREATE TABLE IF NOT EXISTS sui_model_prices (
    model              TEXT        NOT NULL,
    input_price_micro  BIGINT      NOT NULL CHECK (input_price_micro  >= 0), -- per 1M input tokens
    output_price_micro BIGINT      NOT NULL CHECK (output_price_micro >= 0), -- per 1M output tokens
    effective_from     TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (model, effective_from)
);

-- Per-request usage records
CREATE TABLE IF NOT EXISTS sui_usage_logs (
    request_id    TEXT        PRIMARY KEY,            -- idempotency: duplicate writes are not double-billed
    tenant_id     TEXT        NOT NULL,
    api_key_hash  TEXT        NOT NULL DEFAULT '',    -- stable SHA-256 identifier; never stores the plaintext key
    model         TEXT        NOT NULL,
    status        INT         NOT NULL DEFAULT 0,
    billable      BOOLEAN     NOT NULL,
    input_tokens  INT         NOT NULL DEFAULT 0,
    output_tokens INT         NOT NULL DEFAULT 0,
    cost_micro    BIGINT      NOT NULL DEFAULT 0,
    latency_ms    INT         NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_usage_tenant_time ON sui_usage_logs (tenant_id, created_at);
CREATE INDEX IF NOT EXISTS idx_usage_key_time ON sui_usage_logs (api_key_hash, created_at);
CREATE INDEX IF NOT EXISTS idx_usage_model_time ON sui_usage_logs (model, created_at);

-- Daily rollup: invoices are generated from this table only
CREATE TABLE IF NOT EXISTS sui_usage_daily (
    tenant_id     TEXT   NOT NULL,
    day           DATE   NOT NULL,
    model         TEXT   NOT NULL,
    requests      BIGINT NOT NULL,
    input_tokens  BIGINT NOT NULL,
    output_tokens BIGINT NOT NULL,
    cost_micro    BIGINT NOT NULL,
    PRIMARY KEY (tenant_id, day, model)
);

-- Baseline price (adjust as needed): qwen2.5 input 2 / 1M tokens, output 6 / 1M tokens
INSERT INTO sui_model_prices (model, input_price_micro, output_price_micro, effective_from)
VALUES ('qwen2.5', 2000000, 6000000, '2026-01-01 00:00:00+00')
ON CONFLICT DO NOTHING;
