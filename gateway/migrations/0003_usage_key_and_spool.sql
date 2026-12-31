-- Add a stable API-key identifier for usage reporting and keep historical rows compatible.
ALTER TABLE sui_usage_logs
    ADD COLUMN IF NOT EXISTS api_key_hash TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_usage_key_time
    ON sui_usage_logs (api_key_hash, created_at);

CREATE INDEX IF NOT EXISTS idx_usage_model_time
    ON sui_usage_logs (model, created_at);
