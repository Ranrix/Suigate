CREATE TABLE IF NOT EXISTS sui_ai_providers (
    id                    TEXT PRIMARY KEY,
    name                  TEXT NOT NULL,
    protocol              TEXT NOT NULL CHECK (protocol IN ('openai-compatible', 'ollama')),
    endpoint              TEXT NOT NULL,
    enabled               BOOLEAN NOT NULL DEFAULT TRUE,
    credential_ciphertext BYTEA,
    credential_nonce      BYTEA,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_sui_ai_providers_name
    ON sui_ai_providers (lower(name));
