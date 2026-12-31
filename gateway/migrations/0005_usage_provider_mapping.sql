ALTER TABLE sui_usage_logs
    ADD COLUMN IF NOT EXISTS mapping_id TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_usage_mapping_time
    ON sui_usage_logs (mapping_id, created_at);
