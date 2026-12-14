package domain

import (
	"fmt"
	"math"
	"strings"
)

// WaveEnemySpec defines one ship type inside a multi-enemy PvE or Abyssal wave.
type WaveEnemySpec struct {
	Name          string        `json:"name"`
	Class         string        `json:"class"` // Frigate | Destroyer | Cruiser | Battlecruiser | Battleship
	Count         int           `json:"count"`
	EHP           float64       `json:"ehp"`
	DPS           float64       `json:"dps"`
	OptimalKM     float64       `json:"optimal_km"`
	FalloffKM     float64       `json:"falloff_km"`
	TrackingScore float64       `json:"tracking_score"`
	SpeedMS       float64       `json:"speed_ms"`
	SigRadiusM    float64       `json:"sig_radius_m"`
	HasWeb        bool          `json:"has_web"`
	HasScram      bool          `json:"has_scram"`
	NeutGJs       float64       `json:"neut_gjs"`
	IsTrigRamp    bool          `json:"is_trig_ramp"`
	DamageProfile DamageProfile `json:"damage_profile"`
}

// WaveScenarioPreset defines a complete multi-ship PvE or Abyssal room.
type WaveScenarioPreset struct {
	Key          string          `json:"key"`
	Name         string          `json:"name"`
	Category     string          `json:"category"` // High-Sec | Mission | Abyssal
	EstRewardISK float64         `json:"est_reward_isk"`
	DefaultRange float64         `json:"default_range_km"`
	Summary      string          `json:"summary"`
	Enemies      []WaveEnemySpec `json:"enemies"`
}

// BuiltInWaveScenarios returns curated multi-enemy PvE & Abyssal rooms for survival & ISK-risk testing.
func BuiltInWaveScenarios() []WaveScenarioPreset {
	return []WaveScenarioPreset{
		{
			Key: "hs_anomaly", Name: "High-Sec Combat Anomaly (Den)", Category: "High-Sec",
			EstRewardISK: 4_200_000, DefaultRange: 18,
			Summary: "3 Web Frigates + 2 Destroyers + 1 Cruiser Commander. Great starter income benchmark.",
			Enemies: []WaveEnemySpec{
				{
					Name: "Pirate Web Frigate", Class: "Frigate", Count: 3, EHP: 900, DPS: 32,
					OptimalKM: 10, FalloffKM: 6, TrackingScore: 140, SpeedMS: 620, SigRadiusM: 38, HasWeb: true,
					DamageProfile: DamageProfile{EM: 0.15, Thermal: 0.35, Kinetic: 0.35, Explosive: 0.15},
				},
				{
					Name: "Pirate Destroyer", Class: "Destroyer", Count: 2, EHP: 2400, DPS: 78,
					OptimalKM: 16, FalloffKM: 8, TrackingScore: 75, SpeedMS: 340, SigRadiusM: 68,
					DamageProfile: DamageProfile{EM: 0.15, Thermal: 0.35, Kinetic: 0.35, Explosive: 0.15},
				},
				{
					Name: "Cruiser Commander", Class: "Cruiser", Count: 1, EHP: 9500, DPS: 140,
					OptimalKM: 22, FalloffKM: 10, TrackingScore: 34, SpeedMS: 220, SigRadiusM: 130,
					DamageProfile: DamageProfile{EM: 0.20, Thermal: 0.35, Kinetic: 0.30, Explosive: 0.15},
				},
			},
		},
		{
			Key: "l3_mission", Name: "Level 3 Security Mission Room", Category: "Mission",
			EstRewardISK: 9_500_000, DefaultRange: 20,
			Summary: "3 Elite Tackler Frigates + 3 Cruisers + 1 Battlecruiser Boss. Tests sustained tank & target priority.",
			Enemies: []WaveEnemySpec{
				{
					Name: "Elite Tackler Frigate", Class: "Frigate", Count: 3, EHP: 1600, DPS: 45,
					OptimalKM: 10, FalloffKM: 6, TrackingScore: 150, SpeedMS: 720, SigRadiusM: 40, HasWeb: true, HasScram: true,
					DamageProfile: DamageProfile{EM: 0.20, Thermal: 0.35, Kinetic: 0.30, Explosive: 0.15},
				},
				{
					Name: "Pirate Assault Cruiser", Class: "Cruiser", Count: 3, EHP: 7800, DPS: 115,
					OptimalKM: 22, FalloffKM: 12, TrackingScore: 35, SpeedMS: 240, SigRadiusM: 135,
					DamageProfile: DamageProfile{EM: 0.20, Thermal: 0.35, Kinetic: 0.30, Explosive: 0.15},
				},
				{
					Name: "Battlecruiser Boss", Class: "Battlecruiser", Count: 1, EHP: 22000, DPS: 205,
					OptimalKM: 26, FalloffKM: 14, TrackingScore: 22, SpeedMS: 165, SigRadiusM: 260,
					DamageProfile: DamageProfile{EM: 0.25, Thermal: 0.35, Kinetic: 0.25, Explosive: 0.15},
				},
			},
		},
		{
			Key: "abyssal_t2", Name: "Abyssal T2 Agitated Pocket", Category: "Abyssal",
			EstRewardISK: 18_000_000, DefaultRange: 18,
			Summary: "2 Damavik Web/Neut + 2 Ramping Kikimoras + 1 Vedmak. Punishes poor capacitor & ignoring frigates.",
			Enemies: []WaveEnemySpec{
				{
					Name: "Starving Damavik", Class: "Frigate", Count: 2, EHP: 2100, DPS: 62,
					OptimalKM: 14, FalloffKM: 6, TrackingScore: 135, SpeedMS: 680, SigRadiusM: 42, HasWeb: true, NeutGJs: 8, IsTrigRamp: true,
					DamageProfile: DamageProfile{EM: 0.0, Thermal: 0.60, Kinetic: 0.0, Explosive: 0.40},
				},
				{
					Name: "Harrowing Kikimora", Class: "Destroyer", Count: 2, EHP: 4800, DPS: 130,
					OptimalKM: 22, FalloffKM: 8, TrackingScore: 72, SpeedMS: 460, SigRadiusM: 72, IsTrigRamp: true,
					DamageProfile: DamageProfile{EM: 0.0, Thermal: 0.60, Kinetic: 0.0, Explosive: 0.40},
				},
				{
					Name: "Starving Vedmak", Class: "Cruiser", Count: 1, EHP: 16500, DPS: 230,
					OptimalKM: 20, FalloffKM: 8, TrackingScore: 48, SpeedMS: 360, SigRadiusM: 125, NeutGJs: 14, IsTrigRamp: true,
					DamageProfile: DamageProfile{EM: 0.0, Thermal: 0.60, Kinetic: 0.0, Explosive: 0.40},
				},
			},
		},
		{
			Key: "l4_mission", Name: "Level 4 Security Mission Pocket", Category: "Mission",
			EstRewardISK: 28_000_000, DefaultRange: 25,
			Summary: "4 Elite Web/Scram Frigates + 2 Cruisers + 2 Battleships. Heavy sustained incoming DPS test.",
			Enemies: []WaveEnemySpec{
				{
					Name: "Elite Web/Scram Frigate", Class: "Frigate", Count: 4, EHP: 2200, DPS: 55,
					OptimalKM: 10, FalloffKM: 6, TrackingScore: 155, SpeedMS: 750, SigRadiusM: 42, HasWeb: true, HasScram: true,
					DamageProfile: DamageProfile{EM: 0.25, Thermal: 0.35, Kinetic: 0.25, Explosive: 0.15},
				},
				{
					Name: "Elite Pirate Cruiser", Class: "Cruiser", Count: 2, EHP: 10500, DPS: 145,
					OptimalKM: 24, FalloffKM: 12, TrackingScore: 34, SpeedMS: 230, SigRadiusM: 140,
					DamageProfile: DamageProfile{EM: 0.25, Thermal: 0.35, Kinetic: 0.25, Explosive: 0.15},
				},
				{
					Name: "Pirate Battleship", Class: "Battleship", Count: 2, EHP: 42000, DPS: 285,
					OptimalKM: 38, FalloffKM: 18, TrackingScore: 10, SpeedMS: 120, SigRadiusM: 400,
					DamageProfile: DamageProfile{EM: 0.25, Thermal: 0.35, Kinetic: 0.25, Explosive: 0.15},
				},
			},
		},
	}
}

// LookupWaveScenario returns the requested wave preset or the High-Sec Anomaly default.
func LookupWaveScenario(key string) WaveScenarioPreset {
	k := strings.ToLower(strings.TrimSpace(key))
	for _, sc := range BuiltInWaveScenarios() {
		if sc.Key == k {
			return sc
		}
	}
	return BuiltInWaveScenarios()[0]
}

// WaveCustomNPCRequest specifies a real CCP SDE/ESI NPC ship and quantity for Custom Wave simulation.
type WaveCustomNPCRequest struct {
	TypeID int32  `json:"type_id"`
	Name   string `json:"name"`
	Count  int    `json:"count"`
}

// NPCCatalogItem represents a searchable EVE Online PvE NPC ship from local SDE or built-in catalog.
type NPCCatalogItem struct {
	TypeID    int32  `json:"type_id"`
	Name      string `json:"name"`
	GroupName string `json:"group_name"`
	Faction   string `json:"faction"`
	Class     string `json:"class"`
}

// BuiltInSDECombatNPCs returns curated official CCP EVE Online NPC TypeIDs across major pirate & Abyssal factions.
// Real Dogma stats (HP, Resists, DPS, EWAR, Bounty ISK) are fetched live via ESI /universe/types/{id} (cached in DB).
func BuiltInSDECombatNPCs() []NPCCatalogItem {
	return []NPCCatalogItem{
		// Sansha's Nation (EM / Thermal)
		{TypeID: 16827, Name: "Centii Butcher", GroupName: "Asteroid Sansha's Nation Frigate", Faction: "Sansha", Class: "Frigate"},
		{TypeID: 23315, Name: "Centior Abomination", GroupName: "Asteroid Sansha's Nation Destroyer", Faction: "Sansha", Class: "Destroyer"},
		{TypeID: 16834, Name: "Centum Fiend", GroupName: "Asteroid Sansha's Nation Cruiser", Faction: "Sansha", Class: "Cruiser"},
		{TypeID: 23320, Name: "Centatis Specter", GroupName: "Asteroid Sansha's Nation Battlecruiser", Faction: "Sansha", Class: "Battlecruiser"},
		{TypeID: 16838, Name: "Centus Dark Lord", GroupName: "Asteroid Sansha's Nation Battleship", Faction: "Sansha", Class: "Battleship"},
		// Guristas Pirates (Kinetic / Thermal)
		{TypeID: 16802, Name: "Pithi Infiltrator", GroupName: "Asteroid Guristas Frigate", Faction: "Guristas", Class: "Frigate"},
		{TypeID: 23285, Name: "Pithior Nihilist", GroupName: "Asteroid Guristas Destroyer", Faction: "Guristas", Class: "Destroyer"},
		{TypeID: 16807, Name: "Pithum Killer", GroupName: "Asteroid Guristas Cruiser", Faction: "Guristas", Class: "Cruiser"},
		{TypeID: 23290, Name: "Pithatis Assassin", GroupName: "Asteroid Guristas Battlecruiser", Faction: "Guristas", Class: "Battlecruiser"},
		{TypeID: 16811, Name: "Pith Conquistador", GroupName: "Asteroid Guristas Battleship", Faction: "Guristas", Class: "Battleship"},
		// Serpentis Corporation (Thermal / Kinetic)
		{TypeID: 16849, Name: "Coreli Defender", GroupName: "Asteroid Serpentis Frigate", Faction: "Serpentis", Class: "Frigate"},
		{TypeID: 16854, Name: "Corelum Chief Guard", GroupName: "Asteroid Serpentis Cruiser", Faction: "Serpentis", Class: "Cruiser"},
		{TypeID: 16858, Name: "Core Admiral", GroupName: "Asteroid Serpentis Battleship", Faction: "Serpentis", Class: "Battleship"},
		// Angel Cartel (Explosive / Kinetic)
		{TypeID: 16769, Name: "Gistii Ambusher", GroupName: "Asteroid Angel Cartel Frigate", Faction: "Angel", Class: "Frigate"},
		{TypeID: 16774, Name: "Gistum Breaker", GroupName: "Asteroid Angel Cartel Cruiser", Faction: "Angel", Class: "Cruiser"},
		{TypeID: 16779, Name: "Gist Warlord", GroupName: "Asteroid Angel Cartel Battleship", Faction: "Angel", Class: "Battleship"},
		// Blood Raiders (EM / Thermal + Neut)
		{TypeID: 16786, Name: "Corpii Diviner", GroupName: "Asteroid Blood Raiders Frigate", Faction: "Blood Raiders", Class: "Frigate"},
		{TypeID: 16791, Name: "Corpum Arch Sage", GroupName: "Asteroid Blood Raiders Cruiser", Faction: "Blood Raiders", Class: "Cruiser"},
		// Triglavian / Abyssal (Thermal / Explosive + Ramp)
		{TypeID: 47910, Name: "Starving Damavik", GroupName: "Abyssal Spaceship Entities", Faction: "Triglavian", Class: "Frigate"},
		{TypeID: 49724, Name: "Harrowing Kikimora", GroupName: "Abyssal Spaceship Entities", Faction: "Triglavian", Class: "Destroyer"},
		{TypeID: 47914, Name: "Starving Vedmak", GroupName: "Abyssal Spaceship Entities", Faction: "Triglavian", Class: "Cruiser"},
	}
}

// InferNPCClassAndFaction derives ship class and pirate faction from an EVE SDE NPC name & groupName.
func InferNPCClassAndFaction(name, groupName string) (cls, faction string) {
	comb := strings.ToLower(name + " " + groupName)
	switch {
	case strings.Contains(comb, "battleship") || strings.Contains(comb, "centus ") || strings.Contains(comb, "pith ") || strings.Contains(comb, "core ") || strings.Contains(comb, "gist ") || strings.Contains(comb, "corpus "):
		cls = "Battleship"
	case strings.Contains(comb, "battlecruiser") || strings.Contains(comb, "centatis") || strings.Contains(comb, "pithatis") || strings.Contains(comb, "corelatis") || strings.Contains(comb, "gistatis"):
		cls = "Battlecruiser"
	case strings.Contains(comb, "cruiser") || strings.Contains(comb, "centum") || strings.Contains(comb, "pithum") || strings.Contains(comb, "corelum") || strings.Contains(comb, "gistum") || strings.Contains(comb, "corpum") || strings.Contains(comb, "vedmak"):
		cls = "Cruiser"
	case strings.Contains(comb, "destroyer") || strings.Contains(comb, "centior") || strings.Contains(comb, "pithior") || strings.Contains(comb, "kikimora"):
		cls = "Destroyer"
	default:
		cls = "Frigate"
	}
	switch {
	case strings.Contains(comb, "sansha") || strings.Contains(comb, "centi") || strings.Contains(comb, "centu") || strings.Contains(comb, "centa"):
		faction = "Sansha"
	case strings.Contains(comb, "guristas") || strings.Contains(comb, "pith"):
		faction = "Guristas"
	case strings.Contains(comb, "serpentis") || strings.Contains(comb, "core"):
		faction = "Serpentis"
	case strings.Contains(comb, "angel") || strings.Contains(comb, "gist"):
		faction = "Angel"
	case strings.Contains(comb, "blood") || strings.Contains(comb, "corp"):
		faction = "Blood Raiders"
	case strings.Contains(comb, "triglavian") || strings.Contains(comb, "abyssal") || strings.Contains(comb, "damavik") || strings.Contains(comb, "kikimora") || strings.Contains(comb, "vedmak"):
		faction = "Triglavian"
	case strings.Contains(comb, "drone"):
		faction = "Rogue Drones"
	case strings.Contains(comb, "sleeper") || strings.Contains(comb, "drifter"):
		faction = "Sleeper"
	default:
		faction = "Pirate"
	}
	return cls, faction
}

// NPCSpecToWaveEnemy converts an official CCP SDE/ESI Entity ItemSpecDetail into a WaveEnemySpec
// using real Dogma HP, resistances, turret/missile DPS, optimal/falloff, tracking, EWAR, and Bounty ISK (attr 481).
func NPCSpecToWaveEnemy(spec *ItemSpecDetail, count int) (WaveEnemySpec, float64) {
	if count < 1 {
		count = 1
	}
	if spec == nil {
		return WaveEnemySpec{Name: "Unknown NPC", Class: "Cruiser", Count: count, EHP: 8000, DPS: 120, OptimalKM: 18, FalloffKM: 10, TrackingScore: 35, SpeedMS: 240, SigRadiusM: 130, DamageProfile: DamageProfile{EM: 0.25, Thermal: 0.25, Kinetic: 0.25, Explosive: 0.25}}, 0
	}
	a := spec.Attributes
	cls, faction := InferNPCClassAndFaction(spec.Name, spec.GroupName)

	// 1. Official CCP EHP from Shield (263) + Armor (265) + Hull (9) with average Dogma resonances
	avgRes := func(ids [4]int32, def float64) float64 {
		sum, n := 0.0, 0.0
		for _, id := range ids {
			if v, ok := a[id]; ok && v > 0 && v <= 1.0 {
				sum += v
				n++
			}
		}
		if n == 0 {
			return def
		}
		return math.Max(0.15, sum/n)
	}
	sHP := a[263]
	aHP := a[265]
	hHP := a[9]
	ehp := sHP/avgRes([4]int32{271, 274, 273, 272}, 0.70) +
		aHP/avgRes([4]int32{267, 270, 269, 268}, 0.65) +
		hHP/avgRes([4]int32{113, 110, 109, 111}, 0.90)
	if ehp < 400 {
		switch cls {
		case "Battleship":
			ehp = 32000
		case "Battlecruiser":
			ehp = 18000
		case "Cruiser":
			ehp = 8500
		case "Destroyer":
			ehp = 2800
		default:
			ehp = 1200
		}
	}

	// 2. Official CCP NPC Turret DPS & Damage Mix (attrs 114 EM, 116 Ex, 117 Ki, 118 Th, 64 mult, 51 speed ms)
	em, ex, ki, th := a[114], a[116], a[117], a[118]
	dmgSum := em + ex + ki + th
	mult := a[64]
	if mult <= 0 {
		mult = 1.0
	}
	cycSec := a[51] / 1000.0
	if cycSec <= 0 {
		cycSec = 4.0
	}
	dps := (dmgSum * mult) / cycSec
	if dps <= 5 {
		// Fallback for missile-only or unpopulated NPCs scaled by class
		switch cls {
		case "Battleship":
			dps = 260
		case "Battlecruiser":
			dps = 185
		case "Cruiser":
			dps = 115
		case "Destroyer":
			dps = 75
		default:
			dps = 38
		}
	}
	var prof DamageProfile
	if dmgSum > 0 {
		prof = DamageProfile{EM: em / dmgSum, Thermal: th / dmgSum, Kinetic: ki / dmgSum, Explosive: ex / dmgSum}
	} else {
		switch faction {
		case "Sansha", "Blood Raiders":
			prof = DamageProfile{EM: 0.55, Thermal: 0.45}
		case "Guristas":
			prof = DamageProfile{Kinetic: 0.75, Thermal: 0.25}
		case "Serpentis":
			prof = DamageProfile{Thermal: 0.55, Kinetic: 0.45}
		case "Angel":
			prof = DamageProfile{Explosive: 0.65, Kinetic: 0.25, Thermal: 0.10}
		case "Triglavian":
			prof = DamageProfile{Thermal: 0.60, Explosive: 0.40}
		default:
			prof = DamageProfile{EM: 0.25, Thermal: 0.25, Kinetic: 0.25, Explosive: 0.25}
		}
	}

	// 3. Official Range, Tracking, Speed, Signature
	optKM := a[54] / 1000.0
	if optKM <= 0 {
		optKM = a[417] / 1000.0 // entityAttackRange
	}
	if optKM <= 0 {
		optKM = 18.0
	}
	fallKM := a[158] / 1000.0
	if fallKM <= 0 {
		fallKM = math.Max(4.0, optKM*0.45)
	}
	sigRes := a[620]
	if sigRes <= 0 {
		sigRes = 125.0
	}
	tracking := a[160]
	if tracking > 0 && tracking <= 2.0 {
		tracking = tracking * (40000.0 / sigRes)
	} else if tracking <= 0 {
		switch cls {
		case "Frigate":
			tracking = 135
		case "Destroyer":
			tracking = 75
		case "Battleship":
			tracking = 12
		default:
			tracking = 36
		}
	}
	spd := a[37]
	if spd <= 0 {
		spd = a[508] // entityCruiseSpeed
	}
	if spd <= 0 {
		spd = 260
	}
	sigM := a[552]
	if sigM <= 0 {
		switch cls {
		case "Frigate":
			sigM = 40
		case "Destroyer":
			sigM = 70
		case "Battleship":
			sigM = 380
		default:
			sigM = 130
		}
	}

	// 4. Official EWAR & Bounty ISK (attr 481)
	hasWeb := a[514] > 0 || (a[20] < 0)
	hasScram := a[504] > 0 || a[105] > 0
	neutGJs := 0.0
	if a[97] > 0 {
		neutDur := a[942] / 1000.0
		if neutDur <= 0 {
			neutDur = 12.0
		}
		neutGJs = a[97] / neutDur
	}
	bounty := a[481]

	return WaveEnemySpec{
		Name:          spec.Name,
		Class:         cls,
		Count:         count,
		EHP:           math.Round(ehp),
		DPS:           math.Round(dps*10) / 10,
		OptimalKM:     math.Round(optKM*10) / 10,
		FalloffKM:     math.Round(fallKM*10) / 10,
		TrackingScore: math.Round(tracking*10) / 10,
		SpeedMS:       math.Round(spd),
		SigRadiusM:    math.Round(sigM),
		HasWeb:        hasWeb,
		HasScram:      hasScram,
		NeutGJs:       math.Round(neutGJs*10) / 10,
		IsTrigRamp:    faction == "Triglavian",
		DamageProfile: prof,
	}, bounty
}

// PVESiteWave defines one sequential spawn wave inside a multi-wave PvE Site.
type PVESiteWave struct {
	WaveNumber  int                    `json:"wave_number"`
	Label       string                 `json:"label"`
	TriggerNote string                 `json:"trigger_note,omitempty"`
	NPCs        []WaveCustomNPCRequest `json:"npcs"`
}

// PVESiteRecord represents either a curated built-in PvE Site or a user-saved custom multi-wave site in PostgreSQL.
type PVESiteRecord struct {
	ID             int64         `json:"id"`
	UserID         int64         `json:"user_id,omitempty"`
	Key            string        `json:"key"`
	Name           string        `json:"name"`
	Faction        string        `json:"faction"`
	Category       string        `json:"category"` // High-Sec Anomaly | DED Site | Mission | Abyssal | Custom
	DefaultRangeKM float64       `json:"default_range_km"`
	IsBuiltIn      bool          `json:"is_built_in"`
	Summary        string        `json:"summary,omitempty"`
	Waves          []PVESiteWave `json:"waves"`
}

// BuiltInCuratedPVESites returns 10 real EVE Online multi-wave PvE sites using official CCP NPC TypeIDs.
// Every NPC's HP, Resistances, DPS, EWAR, and Bounty ISK are hydrated from CCP Dogma (cached in PostgreSQL).
func BuiltInCuratedPVESites() []PVESiteRecord {
	return []PVESiteRecord{
		{
			Key: "sansha_refuge", Name: "Sansha Refuge", Faction: "Sansha", Category: "High-Sec Anomaly",
			DefaultRangeKM: 18, IsBuiltIn: true,
			Summary: "3 sequential High-Sec waves (Frigates → Destroyers → Cruisers). Great beginner EM/Thermal site.",
			Waves: []PVESiteWave{
				{WaveNumber: 1, Label: "Wave 1 (Initial)", TriggerNote: "Last frigate triggers Wave 2", NPCs: []WaveCustomNPCRequest{{TypeID: 16827, Name: "Centii Butcher", Count: 3}}},
				{WaveNumber: 2, Label: "Wave 2 (Destroyers)", TriggerNote: "Last destroyer triggers Wave 3", NPCs: []WaveCustomNPCRequest{{TypeID: 16827, Name: "Centii Butcher", Count: 2}, {TypeID: 23315, Name: "Centior Abomination", Count: 2}}},
				{WaveNumber: 3, Label: "Wave 3 (Boss)", NPCs: []WaveCustomNPCRequest{{TypeID: 23315, Name: "Centior Abomination", Count: 1}, {TypeID: 16834, Name: "Centum Fiend", Count: 2}}},
			},
		},
		{
			Key: "sansha_den", Name: "Sansha Den", Faction: "Sansha", Category: "High-Sec Anomaly",
			DefaultRangeKM: 20, IsBuiltIn: true,
			Summary: "3 waves escalating to Battlecruiser. Can escalate to Sansha DED 5/10.",
			Waves: []PVESiteWave{
				{WaveNumber: 1, Label: "Wave 1 (Initial)", NPCs: []WaveCustomNPCRequest{{TypeID: 16827, Name: "Centii Butcher", Count: 3}, {TypeID: 16834, Name: "Centum Fiend", Count: 2}}},
				{WaveNumber: 2, Label: "Wave 2 (Cruisers)", NPCs: []WaveCustomNPCRequest{{TypeID: 23315, Name: "Centior Abomination", Count: 2}, {TypeID: 16834, Name: "Centum Fiend", Count: 3}}},
				{WaveNumber: 3, Label: "Wave 3 (Battlecruiser)", NPCs: []WaveCustomNPCRequest{{TypeID: 16834, Name: "Centum Fiend", Count: 2}, {TypeID: 23320, Name: "Centatis Specter", Count: 1}}},
			},
		},
		{
			Key: "guristas_refuge", Name: "Guristas Refuge", Faction: "Guristas", Category: "High-Sec Anomaly",
			DefaultRangeKM: 18, IsBuiltIn: true,
			Summary: "3 High-Sec Kinetic/Thermal waves. Can escalate to Guristas DED 4/10.",
			Waves: []PVESiteWave{
				{WaveNumber: 1, Label: "Wave 1 (Initial)", NPCs: []WaveCustomNPCRequest{{TypeID: 16802, Name: "Pithi Infiltrator", Count: 3}}},
				{WaveNumber: 2, Label: "Wave 2 (Destroyers)", NPCs: []WaveCustomNPCRequest{{TypeID: 16802, Name: "Pithi Infiltrator", Count: 2}, {TypeID: 23285, Name: "Pithior Nihilist", Count: 2}}},
				{WaveNumber: 3, Label: "Wave 3 (Cruisers)", NPCs: []WaveCustomNPCRequest{{TypeID: 23285, Name: "Pithior Nihilist", Count: 1}, {TypeID: 16807, Name: "Pithum Killer", Count: 2}}},
			},
		},
		{
			Key: "guristas_den", Name: "Guristas Den", Faction: "Guristas", Category: "High-Sec Anomaly",
			DefaultRangeKM: 20, IsBuiltIn: true,
			Summary: "3 waves up to Pithatis Battlecruiser. Strong Kinetic/Thermal tank check.",
			Waves: []PVESiteWave{
				{WaveNumber: 1, Label: "Wave 1 (Initial)", NPCs: []WaveCustomNPCRequest{{TypeID: 16802, Name: "Pithi Infiltrator", Count: 3}, {TypeID: 16807, Name: "Pithum Killer", Count: 2}}},
				{WaveNumber: 2, Label: "Wave 2 (Cruisers)", NPCs: []WaveCustomNPCRequest{{TypeID: 23285, Name: "Pithior Nihilist", Count: 2}, {TypeID: 16807, Name: "Pithum Killer", Count: 3}}},
				{WaveNumber: 3, Label: "Wave 3 (Battlecruiser)", NPCs: []WaveCustomNPCRequest{{TypeID: 16807, Name: "Pithum Killer", Count: 2}, {TypeID: 23290, Name: "Pithatis Assassin", Count: 1}}},
			},
		},
		{
			Key: "serpentis_den", Name: "Serpentis Den", Faction: "Serpentis", Category: "High-Sec Anomaly",
			DefaultRangeKM: 18, IsBuiltIn: true,
			Summary: "2 Thermal/Kinetic waves with Serpentis Coreli frigates & Corelum cruisers.",
			Waves: []PVESiteWave{
				{WaveNumber: 1, Label: "Wave 1 (Initial)", NPCs: []WaveCustomNPCRequest{{TypeID: 16849, Name: "Coreli Defender", Count: 3}, {TypeID: 16854, Name: "Corelum Chief Guard", Count: 2}}},
				{WaveNumber: 2, Label: "Wave 2 (Reinforcements)", NPCs: []WaveCustomNPCRequest{{TypeID: 16849, Name: "Coreli Defender", Count: 2}, {TypeID: 16854, Name: "Corelum Chief Guard", Count: 3}}},
			},
		},
		{
			Key: "angel_den", Name: "Angel Den", Faction: "Angel", Category: "High-Sec Anomaly",
			DefaultRangeKM: 18, IsBuiltIn: true,
			Summary: "2 fast Explosive/Kinetic waves with Angel Cartel Gistii & Gistum hulls.",
			Waves: []PVESiteWave{
				{WaveNumber: 1, Label: "Wave 1 (Initial)", NPCs: []WaveCustomNPCRequest{{TypeID: 16769, Name: "Gistii Ambusher", Count: 3}, {TypeID: 16774, Name: "Gistum Breaker", Count: 2}}},
				{WaveNumber: 2, Label: "Wave 2 (Reinforcements)", NPCs: []WaveCustomNPCRequest{{TypeID: 16769, Name: "Gistii Ambusher", Count: 2}, {TypeID: 16774, Name: "Gistum Breaker", Count: 3}}},
			},
		},
		{
			Key: "blood_den", Name: "Blood Raider Den", Faction: "Blood Raiders", Category: "High-Sec Anomaly",
			DefaultRangeKM: 18, IsBuiltIn: true,
			Summary: "2 EM/Thermal waves with Blood Raider capacitor neutralizer threat.",
			Waves: []PVESiteWave{
				{WaveNumber: 1, Label: "Wave 1 (Initial)", NPCs: []WaveCustomNPCRequest{{TypeID: 16786, Name: "Corpii Diviner", Count: 3}, {TypeID: 16791, Name: "Corpum Arch Sage", Count: 2}}},
				{WaveNumber: 2, Label: "Wave 2 (Reinforcements)", NPCs: []WaveCustomNPCRequest{{TypeID: 16786, Name: "Corpii Diviner", Count: 2}, {TypeID: 16791, Name: "Corpum Arch Sage", Count: 3}}},
			},
		},
		{
			Key: "sansha_ded_4", Name: "Sansha DED 4/10 (Final Room)", Faction: "Sansha", Category: "DED Site",
			DefaultRangeKM: 22, IsBuiltIn: true,
			Summary: "2 heavy DED waves culminating in Centus Dark Lord Battleship.",
			Waves: []PVESiteWave{
				{WaveNumber: 1, Label: "Wave 1 (Escorts)", NPCs: []WaveCustomNPCRequest{{TypeID: 16827, Name: "Centii Butcher", Count: 3}, {TypeID: 16834, Name: "Centum Fiend", Count: 3}}},
				{WaveNumber: 2, Label: "Wave 2 (Overseer)", NPCs: []WaveCustomNPCRequest{{TypeID: 23320, Name: "Centatis Specter", Count: 2}, {TypeID: 16838, Name: "Centus Dark Lord", Count: 1}}},
			},
		},
		{
			Key: "guristas_l4_pocket", Name: "Guristas L4 Mission Pocket", Faction: "Guristas", Category: "Mission",
			DefaultRangeKM: 26, IsBuiltIn: true,
			Summary: "2 heavy L4 waves with Pith Conquistador Battleships.",
			Waves: []PVESiteWave{
				{WaveNumber: 1, Label: "Wave 1 (Vanguard)", NPCs: []WaveCustomNPCRequest{{TypeID: 16802, Name: "Pithi Infiltrator", Count: 4}, {TypeID: 16807, Name: "Pithum Killer", Count: 2}, {TypeID: 16811, Name: "Pith Conquistador", Count: 1}}},
				{WaveNumber: 2, Label: "Wave 2 (Main Fleet)", NPCs: []WaveCustomNPCRequest{{TypeID: 23290, Name: "Pithatis Assassin", Count: 2}, {TypeID: 16811, Name: "Pith Conquistador", Count: 2}}},
			},
		},
		{
			Key: "abyssal_t2_pocket", Name: "Abyssal T2 Agitated Pocket", Faction: "Triglavian", Category: "Abyssal",
			DefaultRangeKM: 18, IsBuiltIn: true,
			Summary: "2 Triglavian rooms: Starving Damavik + Harrowing Kikimora + Starving Vedmak.",
			Waves: []PVESiteWave{
				{WaveNumber: 1, Label: "Room 1 (Vanguard)", NPCs: []WaveCustomNPCRequest{{TypeID: 47910, Name: "Starving Damavik", Count: 2}, {TypeID: 49724, Name: "Harrowing Kikimora", Count: 2}}},
				{WaveNumber: 2, Label: "Room 2 (Vedmak)", NPCs: []WaveCustomNPCRequest{{TypeID: 47910, Name: "Starving Damavik", Count: 2}, {TypeID: 47914, Name: "Starving Vedmak", Count: 1}}},
			},
		},
	}
}

// LookupCuratedPVESite returns a built-in curated multi-wave PvE site by key.
func LookupCuratedPVESite(key string) (PVESiteRecord, bool) {
	k := strings.ToLower(strings.TrimSpace(key))
	for _, s := range BuiltInCuratedPVESites() {
		if s.Key == k {
			return s, true
		}
	}
	return PVESiteRecord{}, false
}

// WaveSimRequest configures a multi-enemy or multi-wave PvE/Abyssal simulation.
type WaveSimRequest struct {
	Fit         ShipFit                `json:"fit"`
	ScenarioKey string                 `json:"scenario_key"`
	SiteKey     string                 `json:"site_key,omitempty"`     // Curated multi-wave PvE site key
	Priority    string                 `json:"priority"`               // ewar_first | smallest_first | boss_first
	RangeKM     float64                `json:"range_km"`
	CustomNPCs  []WaveCustomNPCRequest `json:"custom_npcs,omitempty"`  // Single-wave real CCP NPC list
	CustomWaves []PVESiteWave          `json:"custom_waves,omitempty"` // Chained multi-wave real CCP NPC list
}

// WaveStageSummary captures the clear time and remaining pilot status after each sequential wave.
type WaveStageSummary struct {
	WaveNumber     int     `json:"wave_number"`
	Label          string  `json:"label"`
	ClearedAtSec   int     `json:"cleared_at_sec"`
	EnemiesInWave  int     `json:"enemies_in_wave"`
	RemainingHPPct float64 `json:"remaining_hp_pct"`
}

// WaveKillEntry records when an individual enemy ship in the wave was destroyed.
type WaveKillEntry struct {
	EnemyName      string  `json:"enemy_name"`
	Class          string  `json:"class"`
	DestroyedAtSec int     `json:"destroyed_at_sec"`
	AppliedDPS     float64 `json:"applied_dps"`
	HadEWAR        bool    `json:"had_ewar"`
}

// WaveTimelinePoint captures pilot survival & remaining wave pressure at second t.
type WaveTimelinePoint struct {
	Second       int     `json:"second"`
	PilotHPPct   float64 `json:"pilot_hp_pct"`
	PilotCapPct  float64 `json:"pilot_cap_pct"`
	EnemiesAlive int     `json:"enemies_alive"`
	IncomingDPS  float64 `json:"incoming_dps"`
}

// WaveSimulationResult is the full outcome of a multi-enemy PvE/Abyssal room simulation.
type WaveSimulationResult struct {
	Scenario        WaveScenarioPreset  `json:"scenario"`
	Priority        string              `json:"priority"`
	RangeKM         float64             `json:"range_km"`
	Verdict         string              `json:"verdict"` // CLEAR | DESTROYED | TIMEOUT
	VerdictDetail   string              `json:"verdict_detail"`
	ClearTimeSec    int                 `json:"clear_time_sec"`
	TimeToDieSec    int                 `json:"time_to_die_sec"`
	CapBurnoutSec   int                 `json:"cap_burnout_sec"`
	PeakIncomingDPS float64             `json:"peak_incoming_dps"`
	RemainingHPPct  float64             `json:"remaining_hp_pct"`
	TotalEnemies    int                 `json:"total_enemies"`
	EnemiesKilled   int                 `json:"enemies_killed"`
	EstRewardISK      float64             `json:"est_reward_isk"`
	FitCostISK        float64             `json:"fit_cost_isk"`
	EstISKPerHour     float64             `json:"est_isk_per_hour"`
	PaybackClears     int                 `json:"payback_clears"`
	PaybackHours      float64             `json:"payback_hours"`
	WalletSharePct    float64             `json:"wallet_share_pct,omitempty"`
	WalletRiskWarning string              `json:"wallet_risk_warning,omitempty"`
	RiskRewardNote    string              `json:"risk_reward_note"`
	WaveBreakdown     []WaveStageSummary  `json:"wave_breakdown,omitempty"`
	ResolvedWaves     [][]WaveEnemySpec   `json:"resolved_waves,omitempty"`
	KillLog           []WaveKillEntry     `json:"kill_log"`
	Points            []WaveTimelinePoint `json:"points"`
}

// ApplyWaveFarmROI enriches a WaveSimulationResult with realistic PvE ISK/hour (including 90s warp/loot overhead),
// ship+fit payback clears/hours, and a beginner anti-bankruptcy wallet risk warning (>30% of wallet).
func ApplyWaveFarmROI(res *WaveSimulationResult, walletISK float64) {
	if res == nil {
		return
	}
	if res.Verdict == "CLEAR" && res.EstRewardISK > 0 && res.ClearTimeSec > 0 {
		cycleSec := float64(res.ClearTimeSec) + 90.0 // realistic warp + loot + align overhead between sites
		res.EstISKPerHour = RoundISK(res.EstRewardISK * (3600.0 / cycleSec))
		if res.FitCostISK > 0 {
			res.PaybackClears = int(math.Ceil(res.FitCostISK / res.EstRewardISK))
			if res.EstISKPerHour > 0 {
				res.PaybackHours = math.Round((res.FitCostISK/res.EstISKPerHour)*10) / 10
			}
		}
	}
	if walletISK > 0 && res.FitCostISK > 0 {
		share := (res.FitCostISK / walletISK) * 100.0
		res.WalletSharePct = math.Round(share*10) / 10
		if share > 30.0 {
			res.WalletRiskWarning = fmt.Sprintf(
				"Rule of Thumb Warning: Fit costs %.0f%% of your available wallet — keep combat hulls ≤ 30%% of wallet so an unexpected loss never sets you back.",
				share,
			)
		}
	}
}

type liveWaveEnemy struct {
	spec           WaveEnemySpec
	label          string
	waveNum        int
	hp             float64
	alive          bool
	destroyedAtSec int
}

// SimulateWaveRoom runs a deterministic 1-second multi-enemy PvE/Abyssal wave simulation (up to 300s).
func SimulateWaveRoom(sim *FitSimulationResult, req WaveSimRequest) *WaveSimulationResult {
	return SimulateWaveRoomWithCustomEnemies(sim, req, nil, 0)
}

// SimulateWaveRoomWithCustomEnemies runs a deterministic 1-second single-wave simulation.
func SimulateWaveRoomWithCustomEnemies(sim *FitSimulationResult, req WaveSimRequest, customEnemies []WaveEnemySpec, totalBountyISK float64) *WaveSimulationResult {
	if len(customEnemies) > 0 {
		return SimulateMultiWaveSite(
			sim, req,
			fmt.Sprintf("Custom CCP SDE Wave (%d ship types)", len(customEnemies)),
			[]string{"Wave 1"},
			[][]WaveEnemySpec{customEnemies},
			totalBountyISK,
		)
	}
	sc := LookupWaveScenario(req.ScenarioKey)
	return SimulateMultiWaveSite(sim, req, sc.Name, []string{"Wave 1"}, [][]WaveEnemySpec{sc.Enemies}, sc.EstRewardISK)
}

// SimulateMultiWaveSite runs a deterministic 1-second chained multi-wave simulation (Wave 1 -> Wave 2 -> Wave N, up to 480s).
// Pilot Shield, Armor, Hull, and Capacitor carry over seamlessly from one wave to the next.
func SimulateMultiWaveSite(sim *FitSimulationResult, req WaveSimRequest, siteName string, waveLabels []string, resolvedWaves [][]WaveEnemySpec, totalBountyISK float64) *WaveSimulationResult {
	sc := LookupWaveScenario(req.ScenarioKey)
	if siteName != "" {
		var flat []WaveEnemySpec
		for _, w := range resolvedWaves {
			flat = append(flat, w...)
		}
		sc = WaveScenarioPreset{
			Key:          req.SiteKey,
			Name:         siteName,
			Category:     "Multi-Wave Site",
			EstRewardISK: totalBountyISK,
			DefaultRange: 18,
			Enemies:      flat,
		}
	}
	distKM := req.RangeKM
	if distKM <= 0 {
		distKM = sc.DefaultRange
	}
	priority := strings.ToLower(strings.TrimSpace(req.Priority))
	if priority != "smallest_first" && priority != "boss_first" {
		priority = "ewar_first"
	}

	// Build sequential wave batches
	waveBatches := make([][]*liveWaveEnemy, 0, len(resolvedWaves))
	totalEnemies := 0
	var avgDmg DamageProfile
	var totalDPSWeight float64
	for wi, specs := range resolvedWaves {
		batch := make([]*liveWaveEnemy, 0, 8)
		for _, sp := range specs {
			for i := 1; i <= sp.Count; i++ {
				lbl := sp.Name
				if sp.Count > 1 {
					lbl = fmt.Sprintf("%s #%d", sp.Name, i)
				}
				if len(resolvedWaves) > 1 {
					lbl = fmt.Sprintf("[W%d] %s", wi+1, lbl)
				}
				batch = append(batch, &liveWaveEnemy{
					spec:    sp,
					label:   lbl,
					waveNum: wi + 1,
					hp:      sp.EHP,
					alive:   true,
				})
				totalEnemies++
				w := math.Max(sp.DPS, 1)
				avgDmg.EM += sp.DamageProfile.EM * w
				avgDmg.Thermal += sp.DamageProfile.Thermal * w
				avgDmg.Kinetic += sp.DamageProfile.Kinetic * w
				avgDmg.Explosive += sp.DamageProfile.Explosive * w
				totalDPSWeight += w
			}
		}
		if len(batch) > 0 {
			waveBatches = append(waveBatches, batch)
		}
	}
	if len(waveBatches) == 0 {
		return &WaveSimulationResult{Scenario: sc, Priority: priority, RangeKM: distKM, Verdict: "CLEAR", VerdictDetail: "No enemies in site."}
	}
	if totalDPSWeight > 0 {
		avgDmg.EM /= totalDPSWeight
		avgDmg.Thermal /= totalDPSWeight
		avgDmg.Kinetic /= totalDPSWeight
		avgDmg.Explosive /= totalDPSWeight
	} else {
		avgDmg = DamageProfile{EM: 0.25, Thermal: 0.25, Kinetic: 0.25, Explosive: 0.25}
	}

	classWeight := func(cls string) int {
		switch cls {
		case "Frigate":
			return 1
		case "Destroyer":
			return 2
		case "Cruiser":
			return 3
		case "Battlecruiser":
			return 4
		default:
			return 5
		}
	}

	pickTarget := func(active []*liveWaveEnemy) *liveWaveEnemy {
		var best *liveWaveEnemy
		for _, e := range active {
			if !e.alive {
				continue
			}
			if best == nil {
				best = e
				continue
			}
			switch priority {
			case "ewar_first":
				eEwar := e.spec.HasWeb || e.spec.HasScram || e.spec.NeutGJs > 0
				bEwar := best.spec.HasWeb || best.spec.HasScram || best.spec.NeutGJs > 0
				if eEwar != bEwar {
					if eEwar {
						best = e
					}
					continue
				}
				if classWeight(e.spec.Class) < classWeight(best.spec.Class) {
					best = e
				}
			case "smallest_first":
				if classWeight(e.spec.Class) < classWeight(best.spec.Class) {
					best = e
				}
			case "boss_first":
				if e.spec.DPS > best.spec.DPS {
					best = e
				}
			}
		}
		return best
	}

	// Pilot 3-layer HP state
	use3Layer := sim.Shield.RawHP+sim.Armor.RawHP+sim.Structure.RawHP > 0
	var (
		maxShield, shieldHP float64
		maxArmor, armorHP   float64
		maxStruct, structHP float64
		sMult, aMult, hMult float64
		pilotMaxEHP         float64
		pilotLegacyHP       float64
	)
	if use3Layer {
		maxShield, shieldHP = sim.Shield.RawHP, sim.Shield.RawHP
		maxArmor, armorHP = sim.Armor.RawHP, sim.Armor.RawHP
		maxStruct, structHP = sim.Structure.RawHP, sim.Structure.RawHP
		sMult = layerDamageTakenMult(sim.Shield, avgDmg)
		aMult = layerDamageTakenMult(sim.Armor, avgDmg)
		hMult = layerDamageTakenMult(sim.Structure, avgDmg)
		pilotMaxEHP = maxShield/sMult + maxArmor/aMult + maxStruct/hMult
		if pilotMaxEHP < 1000 {
			pilotMaxEHP = 1000
		}
	} else {
		pilotMaxEHP = math.Max(sim.TotalEHP, 1000)
		pilotLegacyHP = pilotMaxEHP
	}

	currentPilotEHP := func() float64 {
		if !use3Layer {
			return math.Max(0, pilotLegacyHP)
		}
		return math.Max(0, shieldHP/sMult+armorHP/aMult+structHP/hMult)
	}
	isPilotDead := func() bool {
		if !use3Layer {
			return pilotLegacyHP <= 0
		}
		return structHP <= 0
	}

	pilotMaxCap := math.Max(sim.Capacitor.CapacityGJ, 100)
	pilotCap := pilotMaxCap
	capPeak := sim.Capacitor.PeakRechargeGJs

	var (
		clearSec        int
		ttdSec          int
		capBurnoutSec   int
		peakIncomingDPS float64
		lockDelaySec    int
		curWaveIdx      int
		waveStartSec    int
		killLog         = make([]WaveKillEntry, 0, totalEnemies)
		waveBreakdown   = make([]WaveStageSummary, 0, len(waveBatches))
		points          = make([]WaveTimelinePoint, 0, 140)
	)

	switchDelay := 2
	if sim.Targeting.ScanResolutionMM >= 450 {
		switchDelay = 1
	} else if sim.Targeting.ScanResolutionMM > 0 && sim.Targeting.ScanResolutionMM < 180 {
		switchDelay = 3
	}

	maxSec := 480
	var currentTarget *liveWaveEnemy
	for t := 0; t <= maxSec; t++ {
		activeEnemies := waveBatches[curWaveIdx]
		aliveInWave := 0
		anyWeb := false
		anyScram := false
		totalNeut := 0.0
		for _, e := range activeEnemies {
			if !e.alive {
				continue
			}
			aliveInWave++
			if e.spec.HasWeb && distKM <= 14 {
				anyWeb = true
			}
			if e.spec.HasScram && distKM <= 12 {
				anyScram = true
			}
			if e.spec.NeutGJs > 0 && distKM <= 24 {
				totalNeut += e.spec.NeutGJs
			}
		}

		// Advance to next wave immediately when current wave is cleared!
		if aliveInWave == 0 {
			wLbl := fmt.Sprintf("Wave %d", curWaveIdx+1)
			if curWaveIdx < len(waveLabels) && waveLabels[curWaveIdx] != "" {
				wLbl = waveLabels[curWaveIdx]
			}
			waveBreakdown = append(waveBreakdown, WaveStageSummary{
				WaveNumber:     curWaveIdx + 1,
				Label:          wLbl,
				ClearedAtSec:   t,
				EnemiesInWave:  len(activeEnemies),
				RemainingHPPct: math.Round(math.Max(0, currentPilotEHP()/pilotMaxEHP*100)*10) / 10,
			})
			if curWaveIdx+1 < len(waveBatches) {
				curWaveIdx++
				waveStartSec = t
				currentTarget = nil
				lockDelaySec = switchDelay
				activeEnemies = waveBatches[curWaveIdx]
				aliveInWave = len(activeEnemies)
			} else {
				clearSec = t
				points = append(points, WaveTimelinePoint{
					Second:       t,
					PilotHPPct:   math.Round(math.Max(0, currentPilotEHP()/pilotMaxEHP*100)*10) / 10,
					PilotCapPct:  math.Round(math.Max(0, pilotCap/pilotMaxCap*100)*10) / 10,
					EnemiesAlive: 0,
					IncomingDPS:  0,
				})
				break
			}
		}

		// Total remaining enemies across current + future waves
		totalRemaining := aliveInWave
		for wi := curWaveIdx + 1; wi < len(waveBatches); wi++ {
			totalRemaining += len(waveBatches[wi])
		}

		pilotSpeed := sim.Navigation.MaxVelocityMS
		pilotSig := sim.Navigation.SignatureRadiusM
		if pilotSig <= 0 {
			pilotSig = 125.0
		}
		if anyScram && sim.Navigation.HasActiveMWD {
			if sim.Navigation.ScrammedVelocityMS > 0 {
				pilotSpeed = sim.Navigation.ScrammedVelocityMS
			}
			if sim.Navigation.ScrammedSignatureM > 0 {
				pilotSig = sim.Navigation.ScrammedSignatureM
			}
		}
		if anyWeb {
			pilotSpeed *= 0.40
		}

		incomingDPS := 0.0
		for _, e := range activeEnemies {
			if !e.alive {
				continue
			}
			eDist := math.Min(distKM, e.spec.OptimalKM)
			if e.spec.Class == "Battleship" || e.spec.Class == "Battlecruiser" {
				eDist = distKM
			}
			ang := pilotSpeed / math.Max(eDist*1000.0, 1000.0)
			hitP := ccpTurretHitChance(eDist, e.spec.OptimalKM, e.spec.FalloffKM, e.spec.TrackingScore, ang, pilotSig)
			ramp := 1.0
			if e.spec.IsTrigRamp {
				ramp = math.Min(2.5, 1.0+float64(t-waveStartSec)*0.02)
			}
			incomingDPS += e.spec.DPS * ccpTurretAvgDamageMult(hitP) * ramp
		}
		if incomingDPS > peakIncomingDPS {
			peakIncomingDPS = incomingDPS
		}

		pEHP := currentPilotEHP()
		if t%3 == 0 || isPilotDead() || t == maxSec {
			points = append(points, WaveTimelinePoint{
				Second:       t,
				PilotHPPct:   math.Round(math.Max(0, pEHP/pilotMaxEHP*100)*10) / 10,
				PilotCapPct:  math.Round(math.Max(0, pilotCap/pilotMaxCap*100)*10) / 10,
				EnemiesAlive: totalRemaining,
				IncomingDPS:  math.Round(incomingDPS*10) / 10,
			})
		}

		if isPilotDead() {
			ttdSec = t
			break
		}

		// Capacitor tick
		capFrac := math.Max(0.01, math.Min(1.0, pilotCap/pilotMaxCap))
		capRegen := 4.0 * capPeak * math.Sqrt(capFrac) * (1.0 - math.Sqrt(capFrac))
		capDrain := sim.Capacitor.ActiveDrainGJs + totalNeut
		pilotCap = math.Min(pilotMaxCap, math.Max(0, pilotCap+capRegen-capDrain))
		cappedOut := pilotCap <= pilotMaxCap*0.04
		if cappedOut && capBurnoutSec == 0 && capDrain > 0 {
			capBurnoutSec = t
		}

		// Pilot 3-layer tank tick
		if use3Layer {
			if maxShield > 0 && shieldHP > 0 {
				sf := math.Max(0.01, math.Min(1.0, shieldHP/maxShield))
				shieldHP = math.Min(maxShield, shieldHP+4.0*sim.PassiveShieldPeakHPs*math.Sqrt(sf)*(1.0-math.Sqrt(sf)))
			}
			if !cappedOut {
				if sim.ActiveShieldRepHPs > 0 && maxShield > 0 {
					shieldHP = math.Min(maxShield, shieldHP+sim.ActiveShieldRepHPs)
				}
				if sim.ActiveArmorRepHPs > 0 && maxArmor > 0 && armorHP < maxArmor {
					armorHP = math.Min(maxArmor, armorHP+sim.ActiveArmorRepHPs)
				}
			}
			remRaw := incomingDPS
			if shieldHP > 0 && remRaw > 0 {
				dmg := remRaw * sMult
				if dmg <= shieldHP {
					shieldHP -= dmg
					remRaw = 0
				} else {
					remRaw -= shieldHP / sMult
					shieldHP = 0
				}
			}
			if armorHP > 0 && remRaw > 0 {
				dmg := remRaw * aMult
				if dmg <= armorHP {
					armorHP -= dmg
					remRaw = 0
				} else {
					remRaw -= armorHP / aMult
					armorHP = 0
				}
			}
			if remRaw > 0 {
				structHP = math.Max(0, structHP-remRaw*hMult)
			}
		} else {
			activeTank := sim.SustainedTankEHPs
			if cappedOut {
				activeTank *= 0.15
			}
			pilotLegacyHP = math.Min(pilotMaxEHP, pilotLegacyHP+activeTank-incomingDPS)
		}

		// Pilot offense tick against priority target in current wave
		if currentTarget == nil || !currentTarget.alive {
			currentTarget = pickTarget(activeEnemies)
			if t > 0 && currentTarget != nil {
				lockDelaySec = switchDelay
			}
		}
		if currentTarget != nil {
			if lockDelaySec > 0 {
				lockDelaySec--
			} else {
				tDist := distKM
				if currentTarget.spec.Class == "Frigate" && tDist > 12 {
					tDist = 10
				}
				applied := computeAppliedDPSAtRange(sim.Offense, sim.Targeting.MaxTargetingRangeKM, tDist, currentTarget.spec.SpeedMS, currentTarget.spec.SigRadiusM, false)
				currentTarget.hp -= applied
				if currentTarget.hp <= 0 {
					currentTarget.alive = false
					currentTarget.destroyedAtSec = t + 1
					killLog = append(killLog, WaveKillEntry{
						EnemyName:      currentTarget.label,
						Class:          currentTarget.spec.Class,
						DestroyedAtSec: t + 1,
						AppliedDPS:     math.Round(applied*10) / 10,
						HadEWAR:        currentTarget.spec.HasWeb || currentTarget.spec.HasScram || currentTarget.spec.NeutGJs > 0,
					})
					currentTarget = nil
				}
			}
		}
	}

	remPct := math.Round(math.Max(0, currentPilotEHP()/pilotMaxEHP*100)*10) / 10
	verdict := "TIMEOUT"
	detail := fmt.Sprintf("Cleared %d/%d enemies in %ds (%.0f%% EHP left). Increase DPS or switch ammo for faster clears.", len(killLog), totalEnemies, maxSec, remPct)
	switch {
	case clearSec > 0:
		verdict = "CLEAR"
		detail = fmt.Sprintf("Cleared all %d wave(s) (%d ships) in %ds with %.0f%% EHP remaining (peak %.0f DPS).", len(waveBatches), totalEnemies, clearSec, remPct, peakIncomingDPS)
	case ttdSec > 0:
		verdict = "DESTROYED"
		detail = fmt.Sprintf("Destroyed on Wave %d at %ds (%d/%d killed, peak %.0f DPS). Try 'Kill EWAR First' or upgrade tank.", curWaveIdx+1, ttdSec, len(killLog), totalEnemies, peakIncomingDPS)
	}

	riskNote := "Configure Jita pricing to compare fit cost vs site bounty."
	if sim.TotalFitCostISK > 0 && sc.EstRewardISK > 0 {
		roomsToPay := math.Ceil(sim.TotalFitCostISK / sc.EstRewardISK)
		if verdict == "CLEAR" {
			riskNote = fmt.Sprintf("Safe ISK Loop: Fit costs %.1fM ISK vs %.2fM ISK official CCP Bounty (~%.0f sites to pay off fit).", sim.TotalFitCostISK/1e6, sc.EstRewardISK/1e6, roomsToPay)
		} else {
			riskNote = fmt.Sprintf("ISK Loss Warning: Risking %.1fM ISK fit for %.2fM ISK bounty! Do not fly this site until tank survives.", sim.TotalFitCostISK/1e6, sc.EstRewardISK/1e6)
		}
	} else if sc.EstRewardISK > 0 {
		riskNote = fmt.Sprintf("Official CCP Bounty Total: %.2fM ISK across %d wave(s).", sc.EstRewardISK/1e6, len(waveBatches))
	}

	return &WaveSimulationResult{
		Scenario:        sc,
		Priority:        priority,
		RangeKM:         distKM,
		Verdict:         verdict,
		VerdictDetail:   detail,
		ClearTimeSec:    clearSec,
		TimeToDieSec:    ttdSec,
		CapBurnoutSec:   capBurnoutSec,
		PeakIncomingDPS: math.Round(peakIncomingDPS*10) / 10,
		RemainingHPPct:  remPct,
		TotalEnemies:    totalEnemies,
		EnemiesKilled:   len(killLog),
		EstRewardISK:    sc.EstRewardISK,
		FitCostISK:      sim.TotalFitCostISK,
		RiskRewardNote:  riskNote,
		WaveBreakdown:   waveBreakdown,
		ResolvedWaves:   resolvedWaves,
		KillLog:         killLog,
		Points:          points,
	}
}

// GankSimRequest configures a High-Sec CONCORD gank survival check.
type GankSimRequest struct {
	Fit            ShipFit `json:"fit"`
	SecurityStatus float64 `json:"security_status"` // 1.0, 0.9, 0.8, 0.7, 0.6, 0.5
	GankerType     string  `json:"ganker_type"`     // catalyst | thrasher | tornado
	GankerCount    int     `json:"ganker_count"`    // 1..10
}

// GankSurvivalResult reports whether a ship survives a High-Sec gank until CONCORD arrives.
type GankSurvivalResult struct {
	SecurityStatus     float64 `json:"security_status"`
	ConcordArrivalSec  int     `json:"concord_arrival_sec"`
	GankerType         string  `json:"ganker_type"`
	GankerLabel        string  `json:"ganker_label"`
	GankerCount        int     `json:"ganker_count"`
	TotalIncomingBurst float64 `json:"total_incoming_burst"`
	EffectiveEHPvsGank float64 `json:"effective_ehp_vs_gank"`
	Survives           bool    `json:"survives"`
	Verdict            string  `json:"verdict"` // SURVIVES CONCORD | GANKED
	VerdictDetail      string  `json:"verdict_detail"`
	TimeToDieSec       int     `json:"time_to_die_sec"`
	ShieldRemPct       float64 `json:"shield_rem_pct"`
	ArmorRemPct        float64 `json:"armor_rem_pct"`
	HullRemPct         float64 `json:"hull_rem_pct"`
	MaxGankersSurvived int     `json:"max_gankers_survived"`
	GankersToKill      int     `json:"gankers_to_kill"`
	FitCostISK         float64 `json:"fit_cost_isk"`
}

func concordArrivalSeconds(sec float64) int {
	switch {
	case sec >= 0.95:
		return 6
	case sec >= 0.85:
		return 7
	case sec >= 0.75:
		return 9
	case sec >= 0.65:
		return 12
	case sec >= 0.55:
		return 16
	default:
		return 21
	}
}

// SimulateHighSecGank evaluates exact 3-layer survival against High-Sec gankers before CONCORD arrives.
func SimulateHighSecGank(sim *FitSimulationResult, req GankSimRequest) *GankSurvivalResult {
	sec := req.SecurityStatus
	if sec < 0.5 || sec > 1.0 {
		sec = 0.6
	}
	count := req.GankerCount
	if count < 1 {
		count = 3
	}
	if count > 15 {
		count = 15
	}
	gType := strings.ToLower(strings.TrimSpace(req.GankerType))

	var (
		label      string
		dpsPerShip float64
		alphaOnly  bool
		alphaPer   float64
		dmgProf    DamageProfile
	)
	switch gType {
	case "thrasher":
		label = "Thrasher (Autocannon/Arty)"
		dpsPerShip = 420
		dmgProf = DamageProfile{EM: 0.10, Thermal: 0.15, Kinetic: 0.35, Explosive: 0.40}
	case "tornado":
		label = "Tornado (1400mm Alpha Strike)"
		alphaOnly = true
		alphaPer = 10500
		dmgProf = DamageProfile{EM: 0.10, Thermal: 0.15, Kinetic: 0.25, Explosive: 0.50}
	default:
		gType = "catalyst"
		label = "Catalyst (T2 Void Blaster)"
		dpsPerShip = 560
		dmgProf = DamageProfile{EM: 0.0, Thermal: 0.50, Kinetic: 0.50, Explosive: 0.0}
	}

	concordSec := concordArrivalSeconds(sec)

	evalCount := func(n int) (survives bool, ttd int, shPct, arPct, huPct, totalRawDmg, effEHP float64) {
		use3Layer := sim.Shield.RawHP+sim.Armor.RawHP+sim.Structure.RawHP > 0
		if !use3Layer {
			effEHP = math.Max(sim.TotalEHP, 1000)
			if alphaOnly {
				totalRawDmg = float64(n) * alphaPer
			} else {
				totalRawDmg = float64(n) * dpsPerShip * float64(concordSec)
			}
			hp := effEHP - totalRawDmg + sim.SustainedTankEHPs*float64(concordSec)
			return hp > 0, concordSec, 0, 0, math.Max(0, hp/effEHP*100), totalRawDmg, effEHP
		}

		maxS, sHP := sim.Shield.RawHP, sim.Shield.RawHP
		maxA, aHP := sim.Armor.RawHP, sim.Armor.RawHP
		maxH, hHP := sim.Structure.RawHP, sim.Structure.RawHP
		sM := layerDamageTakenMult(sim.Shield, dmgProf)
		aM := layerDamageTakenMult(sim.Armor, dmgProf)
		hM := layerDamageTakenMult(sim.Structure, dmgProf)
		effEHP = maxS/sM + maxA/aM + maxH/hM

		applyBurst := func(rawDmg float64) {
			rem := rawDmg
			if sHP > 0 && rem > 0 {
				d := rem * sM
				if d <= sHP {
					sHP -= d
					rem = 0
				} else {
					rem -= sHP / sM
					sHP = 0
				}
			}
			if aHP > 0 && rem > 0 {
				d := rem * aM
				if d <= aHP {
					aHP -= d
					rem = 0
				} else {
					rem -= aHP / aM
					aHP = 0
				}
			}
			if rem > 0 {
				hHP = math.Max(0, hHP-rem*hM)
			}
		}

		if alphaOnly {
			// 1400mm Artillery Tornado fires at t=0s and can land a 2nd volley if CONCORD takes >= 16s (0.5–0.6 Sec)
			volleys := 1 + concordSec/16
			volleyDmg := float64(n) * alphaPer
			totalRawDmg = volleyDmg * float64(volleys)
			for v := 0; v < volleys; v++ {
				applyBurst(volleyDmg)
				if hHP <= 0 {
					if v == 0 {
						ttd = 1
					} else {
						ttd = 16
					}
					break
				}
			}
		} else {
			perSec := float64(n) * dpsPerShip
			totalRawDmg = perSec * float64(concordSec)
			for secTick := 1; secTick <= concordSec; secTick++ {
				if maxS > 0 && sHP > 0 {
					sf := math.Max(0.01, math.Min(1.0, sHP/maxS))
					sHP = math.Min(maxS, sHP+4.0*sim.PassiveShieldPeakHPs*math.Sqrt(sf)*(1.0-math.Sqrt(sf)))
				}
				if sim.ActiveShieldRepHPs > 0 && maxS > 0 {
					sHP = math.Min(maxS, sHP+sim.ActiveShieldRepHPs)
				}
				if sim.ActiveArmorRepHPs > 0 && maxA > 0 && aHP < maxA {
					aHP = math.Min(maxA, aHP+sim.ActiveArmorRepHPs)
				}
				applyBurst(perSec)
				if hHP <= 0 {
					ttd = secTick
					break
				}
			}
		}

		if maxS > 0 {
			shPct = math.Round(math.Max(0, sHP/maxS*100)*10) / 10
		}
		if maxA > 0 {
			arPct = math.Round(math.Max(0, aHP/maxA*100)*10) / 10
		}
		if maxH > 0 {
			huPct = math.Round(math.Max(0, hHP/maxH*100)*10) / 10
		}
		return hHP > 0, ttd, shPct, arPct, huPct, totalRawDmg, effEHP
	}

	survives, ttd, shPct, arPct, huPct, totalBurst, effEHP := evalCount(count)

	// Find exact max gankers survived (1..25)
	maxSurvived := 0
	for n := 1; n <= 25; n++ {
		ok, _, _, _, _, _, _ := evalCount(n)
		if ok {
			maxSurvived = n
		} else {
			break
		}
	}

	verdict := "GANKED"
	detail := fmt.Sprintf("Destroyed in %ds before CONCORD arrived (%ds in %.1f Sec). Add Damage Control II / Multispectrum Hardener / Buffer.", ttd, concordSec, sec)
	if survives {
		verdict = "SURVIVES CONCORD"
		detail = fmt.Sprintf("Survives %d× %s until CONCORD arrives at %ds (%.1f Sec) with %.0f%% Shield / %.0f%% Armor / %.0f%% Hull left!", count, label, concordSec, sec, shPct, arPct, huPct)
	}

	return &GankSurvivalResult{
		SecurityStatus:     sec,
		ConcordArrivalSec:  concordSec,
		GankerType:         gType,
		GankerLabel:        label,
		GankerCount:        count,
		TotalIncomingBurst: math.Round(totalBurst),
		EffectiveEHPvsGank: math.Round(effEHP),
		Survives:           survives,
		Verdict:            verdict,
		VerdictDetail:      detail,
		TimeToDieSec:       ttd,
		ShieldRemPct:       shPct,
		ArmorRemPct:        arPct,
		HullRemPct:         huPct,
		MaxGankersSurvived: maxSurvived,
		GankersToKill:      maxSurvived + 1,
		FitCostISK:         sim.TotalFitCostISK,
	}
}
