CREATE TABLE IF NOT EXISTS sui_ai_models (
    id           TEXT PRIMARY KEY,
    model_id     TEXT NOT NULL UNIQUE,
    display_name TEXT NOT NULL,
    description  TEXT NOT NULL DEFAULT '',
    enabled      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS sui_ai_model_mappings (
    id                TEXT PRIMARY KEY,
    model_id          TEXT NOT NULL REFERENCES sui_ai_models(id) ON DELETE CASCADE,
    provider_id       TEXT NOT NULL REFERENCES sui_ai_providers(id) ON DELETE CASCADE,
    provider_model_id TEXT NOT NULL,
    enabled           BOOLEAN NOT NULL DEFAULT TRUE,
    priority          INTEGER NOT NULL DEFAULT 100 CHECK (priority >= 0),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (model_id, provider_id)
);

CREATE INDEX IF NOT EXISTS idx_sui_ai_model_mappings_route
    ON sui_ai_model_mappings (model_id, enabled, priority);
