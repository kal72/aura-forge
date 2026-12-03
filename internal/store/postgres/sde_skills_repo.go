package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"aura-forge/internal/domain"
)

// UpsertSDESkills bulk-upserts published EVE Online skills and their CCP Dogma modifiers into sde_skills.
func (r *SDERepo) UpsertSDESkills(ctx context.Context, skills []domain.SDESkill) error {
	if len(skills) == 0 {
		return nil
	}
	ids := make([]int32, 0, len(skills))
	names := make([]string, 0, len(skills))
	groups := make([]string, 0, len(skills))
	descs := make([]string, 0, len(skills))
	ranks := make([]int32, 0, len(skills))
	primaries := make([]int32, 0, len(skills))
	secondaries := make([]int32, 0, len(skills))
	attrsJSON := make([]string, 0, len(skills))
	modsJSON := make([]string, 0, len(skills))

	for _, sk := range skills {
		if sk.TypeID <= 0 || strings.TrimSpace(sk.Name) == "" {
			continue
		}
		rank := sk.Rank
		if rank <= 0 {
			rank = 1
		}
		ab, _ := json.Marshal(sk.Attributes)
		if len(ab) == 0 || string(ab) == "null" {
			ab = []byte("{}")
		}
		mb, _ := json.Marshal(sk.Modifiers)
		if len(mb) == 0 || string(mb) == "null" {
			mb = []byte("[]")
		}
		ids = append(ids, sk.TypeID)
		names = append(names, sk.Name)
		groups = append(groups, sk.GroupName)
		descs = append(descs, sk.Description)
		ranks = append(ranks, int32(rank))
		primaries = append(primaries, sk.PrimaryAttr)
		secondaries = append(secondaries, sk.SecondaryAttr)
		attrsJSON = append(attrsJSON, string(ab))
		modsJSON = append(modsJSON, string(mb))
	}
	if len(ids) == 0 {
		return nil
	}

	_, err := r.pool.Exec(ctx, `
		INSERT INTO sde_skills
			(type_id, name, group_name, description, rank, primary_attr, secondary_attr, attributes_json, modifiers_json, updated_at)
		SELECT
			u.type_id, u.name, u.group_name, u.description, u.rank, u.primary_attr, u.secondary_attr,
			u.attributes_json::jsonb, u.modifiers_json::jsonb, NOW()
		FROM UNNEST(
			$1::integer[], $2::text[], $3::text[], $4::text[], $5::integer[],
			$6::integer[], $7::integer[], $8::text[], $9::text[]
		) AS u(type_id, name, group_name, description, rank, primary_attr, secondary_attr, attributes_json, modifiers_json)
		ON CONFLICT (type_id) DO UPDATE SET
			name            = EXCLUDED.name,
			group_name      = EXCLUDED.group_name,
			description     = EXCLUDED.description,
			rank            = EXCLUDED.rank,
			primary_attr    = EXCLUDED.primary_attr,
			secondary_attr  = EXCLUDED.secondary_attr,
			attributes_json = EXCLUDED.attributes_json,
			modifiers_json  = EXCLUDED.modifiers_json,
			updated_at      = NOW()
	`, ids, names, groups, descs, ranks, primaries, secondaries, attrsJSON, modsJSON)
	if err != nil {
		return fmt.Errorf("upserting sde_skills: %w", err)
	}
	return nil
}

// ListSDESkills searches the imported CCP SDE skill catalog by optional name/group filter.
func (r *SDERepo) ListSDESkills(ctx context.Context, query, group string, limit int) ([]domain.SDESkill, error) {
	if limit <= 0 || limit > 600 {
		limit = 200
	}
	q := strings.ToLower(strings.TrimSpace(query))
	g := strings.ToLower(strings.TrimSpace(group))

	rows, err := r.pool.Query(ctx, `
		SELECT type_id, name, group_name, description, rank, primary_attr, secondary_attr,
		       attributes_json::text, modifiers_json::text
		FROM sde_skills
		WHERE ($1 = '' OR LOWER(name) LIKE '%' || $1 || '%' OR LOWER(group_name) LIKE '%' || $1 || '%')
		  AND ($2 = '' OR LOWER(group_name) = $2)
		ORDER BY group_name ASC, name ASC
		LIMIT $3
	`, q, g, limit)
	if err != nil {
		return nil, fmt.Errorf("listing sde_skills: %w", err)
	}
	defer rows.Close()

	out := make([]domain.SDESkill, 0, 64)
	for rows.Next() {
		var sk domain.SDESkill
		var attrRaw, modRaw string
		if err := rows.Scan(&sk.TypeID, &sk.Name, &sk.GroupName, &sk.Description, &sk.Rank,
			&sk.PrimaryAttr, &sk.SecondaryAttr, &attrRaw, &modRaw); err != nil {
			return nil, fmt.Errorf("scanning sde_skills: %w", err)
		}
		_ = json.Unmarshal([]byte(attrRaw), &sk.Attributes)
		_ = json.Unmarshal([]byte(modRaw), &sk.Modifiers)
		out = append(out, sk)
	}
	return out, rows.Err()
}

// GetSDESkillsMap returns all imported CCP SDE skills indexed by TypeID.
func (r *SDERepo) GetSDESkillsMap(ctx context.Context) (map[int32]domain.SDESkill, error) {
	list, err := r.ListSDESkills(ctx, "", "", 600)
	if err != nil {
		return nil, err
	}
	m := make(map[int32]domain.SDESkill, len(list))
	for _, sk := range list {
		m[sk.TypeID] = sk
	}
	return m, nil
}
