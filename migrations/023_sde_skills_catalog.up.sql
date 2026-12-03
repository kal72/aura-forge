-- Official CCP SDE Skill Catalog & Dogma Effect Modifiers
CREATE TABLE IF NOT EXISTS sde_skills (
    type_id INTEGER PRIMARY KEY,
    name VARCHAR(160) NOT NULL,
    group_name VARCHAR(120) NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    rank INTEGER NOT NULL DEFAULT 1,
    primary_attr INTEGER NOT NULL DEFAULT 0,
    secondary_attr INTEGER NOT NULL DEFAULT 0,
    attributes_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    modifiers_json JSONB NOT NULL DEFAULT '[]'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_sde_skills_group
    ON sde_skills (group_name);

CREATE INDEX IF NOT EXISTS idx_sde_skills_name
    ON sde_skills (LOWER(name));
