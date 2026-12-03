-- Synchronize legacy tactical_fittings table and ai_tactical_cache with Aura Tactical v2 schema
ALTER TABLE tactical_fittings
    ADD COLUMN IF NOT EXISTS user_id BIGINT REFERENCES app_users(id) ON DELETE CASCADE,
    ADD COLUMN IF NOT EXISTS hull_class VARCHAR(64) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS tag VARCHAR(32) NOT NULL DEFAULT 'PvE',
    ADD COLUMN IF NOT EXISTS fit_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS estimated_cost_isk NUMERIC(20, 2) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS ehp NUMERIC(14, 2) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS dps NUMERIC(12, 2) NOT NULL DEFAULT 0;

ALTER TABLE tactical_fittings
    ALTER COLUMN skill_profile TYPE VARCHAR(32);

CREATE INDEX IF NOT EXISTS idx_tactical_fittings_user_updated
    ON tactical_fittings (user_id, updated_at DESC);

CREATE INDEX IF NOT EXISTS idx_tactical_fittings_ship
    ON tactical_fittings (ship_type_id);

CREATE TABLE IF NOT EXISTS ai_tactical_cache (
    id BIGSERIAL PRIMARY KEY,
    feature VARCHAR(64) NOT NULL,
    context_hash VARCHAR(64) NOT NULL,
    model VARCHAR(96) NOT NULL DEFAULT '',
    payload_json JSONB NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (feature, context_hash)
);

CREATE INDEX IF NOT EXISTS idx_ai_tactical_cache_expires
    ON ai_tactical_cache (expires_at);
