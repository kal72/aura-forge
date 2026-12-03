package domain

import (
	"context"
	"fmt"
	"math"
)

// SkillDogmaModifier represents one official CCP Dogma modifier rule from dogmaEffects.jsonl
// linked to an EVE Online skill via typeDogma.jsonl.
type SkillDogmaModifier struct {
	Func            string  `json:"func"` // ItemModifier | LocationRequiredSkillModifier | LocationGroupModifier | OwnerRequiredSkillModifier
	Domain          string  `json:"domain,omitempty"`
	ModifiedAttrID  int32   `json:"modified_attr_id"`
	ModifyingAttrID int32   `json:"modifying_attr_id"`
	BonusPerLevel   float64 `json:"bonus_per_level"`
	Operator        int     `json:"operator"` // 6=PostPercent, 2=ModAdd, 4=PostMul, etc.
	SkillTypeID     int32   `json:"skill_type_id,omitempty"`
	GroupID         int32   `json:"group_id,omitempty"`
	EffectName      string  `json:"effect_name,omitempty"`
}

// SDESkill represents one published EVE Online skill (categoryID=16) with its Dogma rank,
// attributes, and parsed modifier effects from the official CCP SDE.
type SDESkill struct {
	TypeID        int32                `json:"type_id"`
	Name          string               `json:"name"`
	GroupName     string               `json:"group_name"`
	Description   string               `json:"description,omitempty"`
	Rank          int                  `json:"rank"`
	PrimaryAttr   int32                `json:"primary_attr,omitempty"`
	SecondaryAttr int32                `json:"secondary_attr,omitempty"`
	Attributes    map[int32]float64    `json:"attributes,omitempty"`
	Modifiers     []SkillDogmaModifier `json:"modifiers,omitempty"`
}

// SDESkillRepository persists and queries the CCP SDE skill catalog in PostgreSQL.
type SDESkillRepository interface {
	UpsertSDESkills(ctx context.Context, skills []SDESkill) error
	ListSDESkills(ctx context.Context, query, group string, limit int) ([]SDESkill, error)
	GetSDESkillsMap(ctx context.Context) (map[int32]SDESkill, error)
}

// SkillLevelSP returns the official EVE Online cumulative Skill Points required for a skill
// of the given rank (Training Time Multiplier, 1..16) at level 0..5.
func SkillLevelSP(rank, level int) int64 {
	if rank <= 0 {
		rank = 1
	}
	if level <= 0 {
		return 0
	}
	if level > 5 {
		level = 5
	}
	// Official EVE Online formula: ceil(250 * rank * (sqrt(32))^(level - 1))
	sp := 250.0 * float64(rank) * math.Pow(math.Sqrt(32.0), float64(level-1))
	return int64(math.Ceil(sp))
}

// SkillGapSP returns the SP required to train a skill from currentLevel to requiredLevel.
func SkillGapSP(rank, currentLevel, requiredLevel int) int64 {
	if requiredLevel <= currentLevel {
		return 0
	}
	delta := SkillLevelSP(rank, requiredLevel) - SkillLevelSP(rank, currentLevel)
	if delta < 0 {
		return 0
	}
	return delta
}

// FormatTrainingDuration formats needed Skill Points into an EVE-style training duration
// at a standard beginner rate of 2,100 SP/hour (35 SP/min).
func FormatTrainingDuration(sp int64) string {
	if sp <= 0 {
		return "0m"
	}
	totalMinutes := int64(math.Ceil(float64(sp) / 35.0))
	days := totalMinutes / (24 * 60)
	rem := totalMinutes % (24 * 60)
	hours := rem / 60
	mins := rem % 60
	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh", days, hours)
	case hours > 0:
		return fmt.Sprintf("%dh %dm", hours, mins)
	default:
		return fmt.Sprintf("%dm", mins)
	}
}

// EnrichMissingSkills populates Rank, NeededSP, and EstTrainText on each MissingSkillGap
// using the CCP SDE skill catalog and returns the deduplicated total SP & training time needed.
func EnrichMissingSkills(gaps []MissingSkillGap, catalog map[int32]SDESkill) (int64, string) {
	if len(gaps) == 0 {
		return 0, ""
	}
	type skillNeed struct {
		rank, pilot, req int
	}
	bySkill := make(map[int32]skillNeed, len(gaps))
	for i := range gaps {
		rank := 1
		if sk, ok := catalog[gaps[i].SkillTypeID]; ok && sk.Rank > 0 {
			rank = sk.Rank
		}
		sp := SkillGapSP(rank, gaps[i].PilotLevel, gaps[i].RequiredLevel)
		gaps[i].Rank = rank
		gaps[i].NeededSP = sp
		gaps[i].EstTrainText = FormatTrainingDuration(sp)

		prev, exists := bySkill[gaps[i].SkillTypeID]
		if !exists || gaps[i].RequiredLevel > prev.req {
			bySkill[gaps[i].SkillTypeID] = skillNeed{
				rank:  rank,
				pilot: gaps[i].PilotLevel,
				req:   gaps[i].RequiredLevel,
			}
		}
	}
	var totalSP int64
	for _, sn := range bySkill {
		totalSP += SkillGapSP(sn.rank, sn.pilot, sn.req)
	}
	return totalSP, FormatTrainingDuration(totalSP)
}
