CREATE TABLE IF NOT EXISTS tactical_pve_sites (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES app_users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    faction TEXT NOT NULL DEFAULT 'Custom',
    category TEXT NOT NULL DEFAULT 'Custom',
    default_range_km DOUBLE PRECISION NOT NULL DEFAULT 18,
    waves_json JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tactical_pve_sites_user_updated
    ON tactical_pve_sites (user_id, updated_at DESC);
