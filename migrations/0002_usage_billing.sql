-- Usage persistence + billing
-- All monetary amounts are stored as integer "micro" units (1 currency unit = 1_000_000 micro) to avoid floating-point drift.

-- Model price table with effective dates; price changes do not affect past invoices (usage logs store the cost computed at the time).
CREATE TABLE IF NOT EXISTS sui_model_prices (
    model              TEXT        NOT NULL,
    input_price_micro  BIGINT      NOT NULL CHECK (input_price_micro  >= 0), -- per 1M input tokens
    output_price_micro BIGINT      NOT NULL CHECK (output_price_micro >= 0), -- per 1M output tokens
    effective_from     TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (model, effective_from)
);

-- Per-request usage records
CREATE TABLE IF NOT EXISTS sui_usage_logs (
    request_id    TEXT        PRIMARY KEY,          -- idempotent: duplicate writes are not billed twice
    tenant_id     TEXT        NOT NULL,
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

-- Daily rollup: invoicing queries only this table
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

-- Sample pricing (adjust as needed): qwen2.5 input 2 units/1M tokens, output 6 units/1M tokens
INSERT INTO sui_model_prices (model, input_price_micro, output_price_micro)
VALUES ('qwen2.5', 2000000, 6000000)
ON CONFLICT DO NOTHING;
