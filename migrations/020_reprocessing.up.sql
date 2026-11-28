-- Reprocessing output materials table populated from official CCP SDE typeMaterials.jsonl
CREATE TABLE IF NOT EXISTS sde_reprocess_materials (
    type_id          INT NOT NULL,
    material_type_id INT NOT NULL,
    quantity         INT NOT NULL,
    PRIMARY KEY (type_id, material_type_id)
);

CREATE INDEX IF NOT EXISTS idx_sde_reprocess_material_id
    ON sde_reprocess_materials (material_type_id);

-- Seed core High-Sec ores (portion_size = 100) so /reprocess works immediately before full CCP SDE re-import
INSERT INTO sde_types (type_id, name, group_name, category, volume_m3, portion_size) VALUES
    (1230, 'Veldspar', 'Veldspar', 'Asteroid', 0.1, 100),
    (17470, 'Concentrated Veldspar', 'Veldspar', 'Asteroid', 0.1, 100),
    (17471, 'Dense Veldspar', 'Veldspar', 'Asteroid', 0.1, 100),
    (1228, 'Scordite', 'Scordite', 'Asteroid', 0.15, 100),
    (17463, 'Condensed Scordite', 'Scordite', 'Asteroid', 0.15, 100),
    (17464, 'Massive Scordite', 'Scordite', 'Asteroid', 0.15, 100),
    (1224, 'Pyroxeres', 'Pyroxeres', 'Asteroid', 0.3, 100),
    (18, 'Plagioclase', 'Plagioclase', 'Asteroid', 0.35, 100),
    (1227, 'Omber', 'Omber', 'Asteroid', 0.6, 100),
    (20, 'Kernite', 'Kernite', 'Asteroid', 1.2, 100)
ON CONFLICT (type_id) DO UPDATE SET
    portion_size = EXCLUDED.portion_size;

INSERT INTO sde_reprocess_materials (type_id, material_type_id, quantity) VALUES
    -- Veldspar -> Tritanium (34)
    (1230, 34, 400),
    (17470, 34, 420),
    (17471, 34, 440),
    -- Scordite -> Tritanium (34), Pyerite (35)
    (1228, 34, 150), (1228, 35, 90),
    (17463, 34, 158), (17463, 35, 95),
    (17464, 34, 165), (17464, 35, 99),
    -- Pyroxeres -> Pyerite (35), Mexallon (36), Nocxium (38)
    (1224, 35, 90), (1224, 36, 30), (1224, 38, 5),
    -- Plagioclase -> Tritanium (34), Mexallon (36)
    (18, 34, 175), (18, 36, 70),
    -- Omber -> Pyerite (35), Isogen (37)
    (1227, 35, 90), (1227, 37, 75),
    -- Kernite -> Mexallon (36), Isogen (37)
    (20, 36, 60), (20, 37, 120)
ON CONFLICT (type_id, material_type_id) DO NOTHING;
