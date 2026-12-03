package domain

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// StackingPenalty returns the official EVE Online Dogma stacking effectiveness S(n) = exp(-(n/2.67)^2)
// where n is the 0-based rank (0 = strongest modifier = 1.000, 1 = 0.869, 2 = 0.571, 3 = 0.283).
func StackingPenalty(rank int) float64 {
	if rank <= 0 {
		return 1.0
	}
	x := float64(rank) / 2.67
	return math.Exp(-(x * x))
}

// DamageProfile represents a 4-element damage share or DPS split (EM, Thermal, Kinetic, Explosive).
type DamageProfile struct {
	EM        float64 `json:"em"`
	Thermal   float64 `json:"thermal"`
	Kinetic   float64 `json:"kinetic"`
	Explosive float64 `json:"explosive"`
}

// PvEFactionPreset defines an EVE Online pirate faction or combat scenario for readiness checks.
type PvEFactionPreset struct {
	Key            string        `json:"key"`
	Name           string        `json:"name"`
	ShortLabel     string        `json:"short_label"`
	Color          string        `json:"color"` // sky | amber | rose | emerald | violet | orange
	IncomingDamage DamageProfile `json:"incoming_damage"`
	WeakAgainst    []string      `json:"weak_against"`
	EWARWarning    string        `json:"ewar_warning,omitempty"`
	BenchmarkDPS   float64       `json:"benchmark_dps"` // Typical L3 Mission / Anomaly incoming DPS
	RecommendedTip string        `json:"recommended_tip"`
}

// BuiltInPvEFactions returns the standard EVE Online PvE pirate & anti-gank target profiles.
func BuiltInPvEFactions() []PvEFactionPreset {
	return []PvEFactionPreset{
		{
			Key:            "guristas",
			Name:           "Guristas Pirates",
			ShortLabel:     "Guristas",
			Color:          "sky",
			IncomingDamage: DamageProfile{EM: 0.05, Thermal: 0.25, Kinetic: 0.65, Explosive: 0.05},
			WeakAgainst:    []string{"Kinetic", "Thermal"},
			EWARWarning:    "ECM Jamming (Target Lock Breaks)",
			BenchmarkDPS:   180,
			RecommendedTip: "Stack Kinetic & Thermal hardeners; bring drones or Kinetic missiles.",
		},
		{
			Key:            "sansha",
			Name:           "Sansha's Nation",
			ShortLabel:     "Sansha",
			Color:          "amber",
			IncomingDamage: DamageProfile{EM: 0.55, Thermal: 0.45, Kinetic: 0.00, Explosive: 0.00},
			WeakAgainst:    []string{"Electromagnetic", "Thermal"},
			EWARWarning:    "Tracking Disruption",
			BenchmarkDPS:   210,
			RecommendedTip: "Plug your Shield EM hole immediately — Sansha lasers punish 0% EM resist.",
		},
		{
			Key:            "blood_raiders",
			Name:           "Blood Raiders",
			ShortLabel:     "Blood Raiders",
			Color:          "rose",
			IncomingDamage: DamageProfile{EM: 0.50, Thermal: 0.50, Kinetic: 0.00, Explosive: 0.00},
			WeakAgainst:    []string{"Electromagnetic", "Thermal"},
			EWARWarning:    "Capacitor Neutralizers & Webifiers",
			BenchmarkDPS:   195,
			RecommendedTip: "Maintain high Cap Stability (>55%) or passive tank; prioritize neuting frigates first.",
		},
		{
			Key:            "serpentis",
			Name:           "Serpentis Corporation",
			ShortLabel:     "Serpentis",
			Color:          "emerald",
			IncomingDamage: DamageProfile{EM: 0.00, Thermal: 0.55, Kinetic: 0.45, Explosive: 0.00},
			WeakAgainst:    []string{"Kinetic", "Thermal"},
			EWARWarning:    "Sensor Dampeners & Stasis Webifiers",
			BenchmarkDPS:   190,
			RecommendedTip: "Fit Thermal/Kinetic resists and watch lock range reduction from dampeners.",
		},
		{
			Key:            "angel",
			Name:           "Angel Cartel",
			ShortLabel:     "Angel Cartel",
			Color:          "orange",
			IncomingDamage: DamageProfile{EM: 0.05, Thermal: 0.10, Kinetic: 0.25, Explosive: 0.60},
			WeakAgainst:    []string{"Explosive", "Kinetic"},
			EWARWarning:    "Target Painters (Signature Bloom)",
			BenchmarkDPS:   220,
			RecommendedTip: "Plug Armor Explosive hole; fast Angel frigates close range rapidly.",
		},
		{
			Key:            "triglavian",
			Name:           "Triglavian / Abyssal",
			ShortLabel:     "Triglavian",
			Color:          "violet",
			IncomingDamage: DamageProfile{EM: 0.10, Thermal: 0.50, Kinetic: 0.10, Explosive: 0.30},
			WeakAgainst:    []string{"Explosive", "Thermal"},
			EWARWarning:    "Ramping Disintegrator DPS & Neutralizers",
			BenchmarkDPS:   280,
			RecommendedTip: "Kill ramping Damavik/Vedmak hulls early before their damage multiplier peaks.",
		},
	}
}

// LookupPvEFaction returns the matching PvE preset or Guristas by default.
func LookupPvEFaction(key string) PvEFactionPreset {
	k := strings.ToLower(strings.TrimSpace(key))
	for _, f := range BuiltInPvEFactions() {
		if f.Key == k {
			return f
		}
	}
	return BuiltInPvEFactions()[0]
}

// ResourceGauge holds usage, total capacity, percentage, and overload status for CPU/PG/Calibration.
type ResourceGauge struct {
	Used       float64 `json:"used"`
	Total      float64 `json:"total"`
	Percent    float64 `json:"percent"`
	Remaining  float64 `json:"remaining"`
	Overloaded bool    `json:"overloaded"`
}

// DefenseLayerStats holds Raw HP, Effective HP (against chosen damage profile), and 4 resistances.
type DefenseLayerStats struct {
	RawHP      float64           `json:"raw_hp"`
	EHP        float64           `json:"ehp"`
	Resists    ResistanceProfile `json:"resists"`
	LowestType string            `json:"lowest_type"`
	HasHole    bool              `json:"has_hole"`
}

// CapacitorStats holds EVE Capacitor stability metrics.
type CapacitorStats struct {
	CapacityGJ      float64 `json:"capacity_gj"`
	RechargeSeconds float64 `json:"recharge_seconds"`
	PeakRechargeGJs float64 `json:"peak_recharge_gjs"`
	ActiveDrainGJs  float64 `json:"active_drain_gjs"`
	PropDrainGJs    float64 `json:"prop_drain_gjs"`   // Exact GJ/s drained by active propulsion (MWD/AB)
	RepDrainGJs     float64 `json:"rep_drain_gjs"`    // Exact GJ/s drained by active Shield Booster / Armor Repairer
	WeaponDrainGJs  float64 `json:"weapon_drain_gjs"` // Exact GJ/s drained by cap-using turrets (Energy/Hybrid)
	DeltaGJs        float64 `json:"delta_gjs"`
	Stable          bool    `json:"stable"`
	StablePercent   float64 `json:"stable_percent"`
	TimeToEmptySec  float64 `json:"time_to_empty_sec"`
	FormattedTime   string  `json:"formatted_time"`
}

// OffenseStats holds weapon + drone DPS, volley, damage mix, and CCP Combat Arena application stats.
type OffenseStats struct {
	TurretDPS         float64       `json:"turret_dps"`
	MissileDPS        float64       `json:"missile_dps"`
	DroneDPS          float64       `json:"drone_dps"`
	TotalDPS          float64       `json:"total_dps"`
	AlphaVolley       float64       `json:"alpha_volley"`
	OptimalRangeKM    float64       `json:"optimal_range_km"`
	FalloffRangeKM    float64       `json:"falloff_range_km"`
	TurretTracking    float64       `json:"turret_tracking"`      // CCP tracking speed (rad/s at 40,000m sig res)
	MissileRangeKM    float64       `json:"missile_range_km"`     // Actual missile flight range (velocity * flight time)
	MissileExpRadiusM float64       `json:"missile_exp_radius_m"` // Missile explosion radius (attr 654)
	MissileExpVelMS   float64       `json:"missile_exp_vel_ms"`   // Missile explosion velocity (attr 653)
	MissileDRF        float64       `json:"missile_drf"`          // Missile damage reduction factor (attr 1353)
	DroneRangeKM      float64       `json:"drone_range_km"`       // Official Drone Control Range (20km + 5km/lvl + DLA)
	HasPilotWeb       bool          `json:"has_pilot_web"`        // Active/Overheated Stasis Webifier fitted on pilot ship
	PilotWebFactor    float64       `json:"pilot_web_factor"`     // Speed reduction fraction (e.g. 0.55..0.60)
	PilotWebRangeKM   float64       `json:"pilot_web_range_km"`   // Stasis Webifier optimal range (km)
	DamageMix         DamageProfile `json:"damage_mix"`
}

// NavigationStats holds propulsion, agility, warp, and cargo metrics.
type NavigationStats struct {
	MaxVelocityMS      float64 `json:"max_velocity_ms"`
	ScrammedVelocityMS float64 `json:"scrammed_velocity_ms"` // Velocity when MWD is shut down by Warp Scrambler
	HasActiveMWD       bool    `json:"has_active_mwd"`
	WarpSpeedAUS       float64 `json:"warp_speed_aus"`
	InertiaModifier    float64 `json:"inertia_modifier"`
	MassKG             float64 `json:"mass_kg"`
	AlignTimeSeconds   float64 `json:"align_time_seconds"`
	AlignRating        string  `json:"align_rating"` // INSTA-WARP | AGILE | STANDARD | HEAVY
	SignatureRadiusM   float64 `json:"signature_radius_m"`
	ScrammedSignatureM float64 `json:"scrammed_signature_m"` // Signature radius with MWD bloom removed
	CargoCapacityM3    float64 `json:"cargo_capacity_m3"`
	DroneBandwidth     float64 `json:"drone_bandwidth"`
	DroneBandwidthUsed float64 `json:"drone_bandwidth_used"`
	DroneBayM3         float64 `json:"drone_bay_m3"`
	DroneBayUsedM3     float64 `json:"drone_bay_used_m3"`
}

// TargetingStats holds official CCP EVE Online targeting & sensor metrics.
type TargetingStats struct {
	MaxTargetingRangeKM float64 `json:"max_targeting_range_km"` // attr 76 + Long Range Targeting (+5%/lvl) + SeBo/SigAmp
	MaxLockedTargets    int     `json:"max_locked_targets"`     // min(ship attr 192 + flat mods, pilot Target Management cap)
	ScanResolutionMM    float64 `json:"scan_resolution_mm"`     // attr 564 + Signature Analysis (+5%/lvl) + SeBo + Exotic weather
	SensorStrength      float64 `json:"sensor_strength"`        // attr 208..211 + ECCM/SeBo stacking penalized
	SensorType          string  `json:"sensor_type"`            // RADAR | LADAR | Magnetometric | Gravimetric
}

// ReadinessFinding represents one beginner-friendly diagnostic warning or pass check.
type ReadinessFinding struct {
	Severity string `json:"severity"` // critical | warn | ok
	Title    string `json:"title"`
	Detail   string `json:"detail"`
}

// RangeCurvePoint represents Applied DPS at a specific distance (km) for visual charting.
type RangeCurvePoint struct {
	DistanceKM float64 `json:"distance_km"`
	AppliedDPS float64 `json:"applied_dps"`
}

// LiveModuleSpec describes one fitted active module for the 60 fps Live Sandbox EVE icon rack.
type LiveModuleSpec struct {
	ID           string     `json:"id"`
	SlotKind     string     `json:"slot_kind"`
	SlotIndex    int        `json:"slot_index"`
	TypeID       int32      `json:"type_id"`
	Name         string     `json:"name"`
	Category     string     `json:"category"` // prop_mwd | prop_ab | shield_rep | armor_rep | shield_hardener | armor_hardener | web | cap_booster | utility
	CapDrainGJs  float64    `json:"cap_drain_gjs"`
	CapNeedGJ    float64    `json:"cap_need_gj"`
	CycleSec     float64    `json:"cycle_sec"`
	UsesCharges  bool       `json:"uses_charges"`
	MaxCharges   int        `json:"max_charges"`
	ChargeName   string     `json:"charge_name,omitempty"`
	CapInjectGJ  float64    `json:"cap_inject_gj,omitempty"`
	ShieldRepHPs float64    `json:"shield_rep_hps,omitempty"`
	ArmorRepHPs  float64    `json:"armor_rep_hps,omitempty"`
	WebFactor    float64    `json:"web_factor,omitempty"`
	WebRangeKM   float64    `json:"web_range_km,omitempty"`
	ShieldResBon [4]float64 `json:"shield_res_bon,omitempty"` // [EM, Th, Ki, Ex] bonus fractions
	ArmorResBon  [4]float64 `json:"armor_res_bon,omitempty"`  // [EM, Th, Ki, Ex] bonus fractions
	StartsActive bool       `json:"starts_active"`
}

// FitSimulationResult is the complete deterministic calculation output rendered in the Tactical HUD.
type FitSimulationResult struct {
	Fit               ShipFit            `json:"fit"`
	Slots             SlotLayout         `json:"slots"`
	Traits            *ItemTraits        `json:"traits,omitempty"`
	CPU               ResourceGauge      `json:"cpu"`
	Powergrid         ResourceGauge      `json:"powergrid"`
	Calibration       ResourceGauge      `json:"calibration"`
	TurretsUsed       int                `json:"turrets_used"`
	LaunchersUsed     int                `json:"launchers_used"`
	Shield            DefenseLayerStats  `json:"shield"`
	Armor             DefenseLayerStats  `json:"armor"`
	Structure         DefenseLayerStats  `json:"structure"`
	BaseShieldResists ResistanceProfile  `json:"base_shield_resists"` // Shield resists without active cap-draining hardeners
	BaseArmorResists  ResistanceProfile  `json:"base_armor_resists"`  // Armor resists without active cap-draining hardeners
	LiveModules       []LiveModuleSpec   `json:"live_modules,omitempty"`
	TotalRawHP           float64            `json:"total_raw_hp"`
	TotalEHP             float64            `json:"total_ehp"`
	SustainedTankEHPs    float64            `json:"sustained_tank_ehps"`
	ActiveShieldRepHPs   float64            `json:"active_shield_rep_hps"`
	ActiveArmorRepHPs    float64            `json:"active_armor_rep_hps"`
	PassiveShieldPeakHPs float64            `json:"passive_shield_peak_hps"`
	Capacitor            CapacitorStats     `json:"capacitor"`
	Offense           OffenseStats       `json:"offense"`
	Navigation        NavigationStats    `json:"navigation"`
	Targeting         TargetingStats     `json:"targeting"`
	TargetFaction     PvEFactionPreset   `json:"target_faction"`
	ReadinessGrade    string             `json:"readiness_grade"` // S | A | B | C | RISK
	Findings          []ReadinessFinding `json:"findings"`
	MissingSkills     []MissingSkillGap  `json:"missing_skills,omitempty"`
	MissingTotalSP    int64              `json:"missing_total_sp,omitempty"`
	MissingTrainText  string             `json:"missing_train_text,omitempty"`
	LockedSlotKeys    []string           `json:"locked_slot_keys,omitempty"` // e.g. "high-0", "mid-2"
	PilotSkillsActive bool               `json:"pilot_skills_active"`
	PilotTotalSP      int64              `json:"pilot_total_sp,omitempty"`
	RangeCurve        []RangeCurvePoint  `json:"range_curve"`
	TotalFitCostISK   float64            `json:"total_fit_cost_isk"`
	HullCostISK       float64            `json:"hull_cost_isk"`
	ModulesCostISK    float64            `json:"modules_cost_isk"`
	HubName           string             `json:"hub_name"`
	EFTExport         string             `json:"eft_export"`
	MultibuyText      string             `json:"multibuy_text"`
}

// ResolveSkillProfileLevel maps a SkillProfilePreset to its effective scaling level (0..5)
// and prerequisite gap evaluation cap (0..5).
func ResolveSkillProfileLevel(profile SkillProfilePreset) (float64, int) {
	switch profile {
	case SkillProfileAll0:
		return 0.0, 0
	case SkillProfileAll1:
		return 1.0, 1
	case SkillProfileAll2:
		return 2.0, 2
	case SkillProfileAll3, SkillProfileBeginner:
		return 3.0, 3
	case SkillProfileAll4, SkillProfileIntermediate:
		return 4.0, 4
	case SkillProfileAll5, SkillProfileMaxed:
		return 5.0, 5
	case SkillProfileMaxAlpha:
		// Max Alpha clone: core fitting & combat skills capped at Alpha limits (Level IV cap for prerequisites)
		return 4.0, 4
	default:
		return 4.0, 4
	}
}

// ComputePilotCoreSkillLevel averages the pilot's real EVE SSO core fitting/combat skills
// (CPU Management, Power Grid Management, Capacitor Management/Ops, Shield/Armor/Hull, Navigation).
func ComputePilotCoreSkillLevel(liveSkills map[int32]int) float64 {
	if len(liveSkills) == 0 {
		return 4.0
	}
	coreSkillIDs := []int32{
		3426, // CPU Management
		3413, // Power Grid Management
		3418, // Capacitor Management
		3417, // Capacitor Systems Operation
		3419, // Shield Management
		3394, // Hull Upgrades
		3392, // Mechanics
		3449, // Navigation
		3453, // Evasive Maneuvering
	}
	sum := 0.0
	for _, id := range coreSkillIDs {
		sum += float64(liveSkills[id])
	}
	return sum / float64(len(coreSkillIDs))
}

// ComputeFitSimulation performs full deterministic EVE Dogma simulation for a ShipFit
// given the ship's ItemSpecDetail and a lookup map of fitted module/drone ItemSpecDetails.
func ComputeFitSimulation(
	fit ShipFit,
	shipSpec *ItemSpecDetail,
	itemSpecs map[int32]*ItemSpecDetail,
	hubName string,
) *FitSimulationResult {
	return ComputeFitSimulationWithSkills(fit, shipSpec, itemSpecs, hubName, nil)
}

// ComputeFitSimulationWithSkills performs deterministic EVE Dogma simulation with an optional
// live EVE SSO character skill map.
func ComputeFitSimulationWithSkills(
	fit ShipFit,
	shipSpec *ItemSpecDetail,
	itemSpecs map[int32]*ItemSpecDetail,
	hubName string,
	liveSkills map[int32]int,
) *FitSimulationResult {
	if shipSpec == nil {
		return nil
	}
	if fit.SkillProfile == "" {
		fit.SkillProfile = SkillProfileAll4
	}
	if fit.FactionTheme == "" {
		fit.FactionTheme = InferFactionTheme(shipSpec.Name, shipSpec.Description)
	}
	faction := LookupPvEFaction(fit.TargetPreset)
	fit.TargetPreset = faction.Key

	skillLevel, gapCapLevel := ResolveSkillProfileLevel(fit.SkillProfile)
	var liveSkillMap map[int32]int
	if fit.SkillProfile == SkillProfilePilotLive && len(liveSkills) > 0 {
		skillLevel = ComputePilotCoreSkillLevel(liveSkills)
		liveSkillMap = liveSkills
	}
	hullTraits := parseShipHullTraitBonuses(shipSpec.Traits, skillLevel, liveSkillMap)

	// Helper to read exact EVE skill level in Pilot Live mode (0 if untrained; falls back to skillLevel for All 0..5)
	getSkillLvl := func(skillID int32) float64 {
		if len(liveSkillMap) > 0 {
			return float64(liveSkillMap[skillID])
		}
		return skillLevel
	}
	getItemPrimarySkillLvl := func(sp *ItemSpecDetail) float64 {
		if len(liveSkillMap) == 0 || sp == nil || len(sp.RequiredSkills) == 0 {
			return skillLevel
		}
		return float64(liveSkillMap[sp.RequiredSkills[0].SkillTypeID])
	}
	cpuMgmtLvl := getSkillLvl(3426)       // CPU Management (+5%/lvl CPU output)
	pgMgmtLvl := getSkillLvl(3413)        // Power Grid Management (+5%/lvl PG output)
	weaponUpgLvl := getSkillLvl(3318)     // Weapon Upgrades (-5%/lvl weapon & damage mod CPU need)
	advWeaponUpgLvl := getSkillLvl(11207) // Advanced Weapon Upgrades (-2%/lvl turret & launcher PG need)
	elecUpgLvl := getSkillLvl(3432)       // Electronics Upgrades (-5%/lvl sensor/ewar/cloak CPU need)
	engGridUpgLvl := getSkillLvl(3424)    // Energy Grid Upgrades (-5%/lvl cap/power mod CPU need)
	shieldUpgLvl := getSkillLvl(3425)     // Shield Upgrades (-5%/lvl shield extender/recharger PG need)

	shieldMgmtLvl := getSkillLvl(3419)  // Shield Management (+5%/lvl Shield HP)
	shieldOpLvl := getSkillLvl(3416)    // Shield Operation (-5%/lvl Shield Recharge Time)
	shieldCompLvl := getSkillLvl(21059) // Shield Compensation (-2%/lvl Shield Booster cap)
	hullUpgLvl := getSkillLvl(3394)     // Hull Upgrades (+5%/lvl Armor HP)
	mechanicsLvl := getSkillLvl(3392)   // Mechanics (+5%/lvl Structure HP)
	repairSysLvl := getSkillLvl(3393)   // Repair Systems (-5%/lvl Armor Repairer cycle)
	capMgmtLvl := getSkillLvl(3418)     // Capacitor Management (+5%/lvl Cap Capacity)
	capSysOpLvl := getSkillLvl(3417)    // Capacitor Systems Operation (-5%/lvl Cap Recharge Time)

	navLvl := getSkillLvl(3449)      // Navigation (+5%/lvl Max Velocity)
	evasiveLvl := getSkillLvl(3453)  // Evasive Maneuvering (-5%/lvl Inertia)
	accelCtrlLvl := getSkillLvl(3452) // Acceleration Control (+5%/lvl MWD/AB speed)
	fuelConsLvl := getSkillLvl(3451) // Fuel Conservation (-10%/lvl AB cap)
	hsmLvl := getSkillLvl(3454)      // High Speed Maneuvering (-5%/lvl MWD cap)

	longRangeTgtLvl := getSkillLvl(3428) // Long Range Targeting (+5%/lvl Max Lock Range)
	sigAnalysisLvl := getSkillLvl(3431)  // Signature Analysis (+5%/lvl Scan Res)
	tgtMgmtLvl := getSkillLvl(3429)      // Target Management (+1 max locked target/lvl)
	advTgtMgmtLvl := getSkillLvl(3430)   // Advanced Target Management (+1 max locked target/lvl)

	gunneryLvl := getSkillLvl(3300)      // Gunnery (-2%/lvl turret cycle)
	rapidFireLvl := getSkillLvl(3310)    // Rapid Firing (-4%/lvl turret cycle)
	surgStrikeLvl := getSkillLvl(3312)   // Surgical Strike (+3%/lvl turret damage)
	sharpshooterLvl := getSkillLvl(3311) // Sharpshooter (+5%/lvl optimal)
	trajAnalysisLvl := getSkillLvl(3317) // Trajectory Analysis (+5%/lvl falloff)
	motionPredLvl := getSkillLvl(3315)   // Motion Prediction (+5%/lvl tracking)
	ctrlBurstsLvl := getSkillLvl(3316)   // Controlled Bursts (-5%/lvl turret cap)

	mloLvl := getSkillLvl(3319)          // Missile Launcher Operation (-2%/lvl launcher cycle)
	rapidLaunchLvl := getSkillLvl(21071) // Rapid Launch (-3%/lvl launcher cycle)
	warheadUpgLvl := getSkillLvl(25719)  // Warhead Upgrades (+2%/lvl missile damage)
	missileBombLvl := getSkillLvl(12441) // Missile Bombardment (+10%/lvl flight time)
	missileProjLvl := getSkillLvl(12442) // Missile Projection (+10%/lvl velocity)
	guidedPrecLvl := getSkillLvl(20312)  // Guided Missile Precision (-5%/lvl exp radius)
	tgtNavPredLvl := getSkillLvl(20314)  // Target Navigation Prediction (+10%/lvl exp velocity)

	dronesLvl := getSkillLvl(3436)     // Drones (max active drones 0..5)
	droneIntLvl := getSkillLvl(3442)   // Drone Interfacing (+10%/lvl drone damage)
	droneAvionLvl := getSkillLvl(3437) // Drone Avionics (+5km/lvl drone control range)

	// Base ship attributes with exact pilot skill scaling
	attrs := shipSpec.Attributes
	baseCPU := attrs[48]
	basePG := attrs[11]
	baseCalib := attrs[1132]
	if baseCalib <= 0 && shipSpec.Slots.RigSlots > 0 {
		baseCalib = 400
	}

	shieldHP := attrs[263]
	armorHP := attrs[265]
	structHP := attrs[9] * (1.0 + 0.05*mechanicsLvl) // Mechanics +5%/lvl
	if structHP <= 0 {
		structHP = 500 * (1.0 + 0.05*mechanicsLvl)
	}

	capCapacity := attrs[482] * (1.0 + 0.05*capMgmtLvl)
	capRechargeMs := attrs[55] * (1.0 - 0.05*capSysOpLvl)
	if capRechargeMs <= 0 {
		capRechargeMs = 150000
	}

	maxVelocity := attrs[37] * (1.0 + 0.05*navLvl)
	warpSpeed := attrs[600]
	if warpSpeed <= 0 {
		warpSpeed = 3.0
	}
	inertia := attrs[70] * (1.0 - 0.05*evasiveLvl)
	if inertia <= 0 {
		inertia = 1.0
	}
	mass := shipSpec.Mass
	if mass <= 0 {
		mass = 1_000_000
	}
	sigRadius := attrs[552]
	if sigRadius <= 0 {
		sigRadius = 40
	}
	cargoCap := shipSpec.Capacity
	droneBay := attrs[283]
	droneBW := attrs[1271]

	// Base resonances (1.0 - resistPct/100)
	shieldRes := [4]float64{
		1.0 - shipSpec.ShieldResists.EM/100.0,
		1.0 - shipSpec.ShieldResists.Thermal/100.0,
		1.0 - shipSpec.ShieldResists.Kinetic/100.0,
		1.0 - shipSpec.ShieldResists.Explosive/100.0,
	}
	armorRes := [4]float64{
		1.0 - shipSpec.ArmorResists.EM/100.0,
		1.0 - shipSpec.ArmorResists.Thermal/100.0,
		1.0 - shipSpec.ArmorResists.Kinetic/100.0,
		1.0 - shipSpec.ArmorResists.Explosive/100.0,
	}
	// Hull (structure) base resonance is data-driven from the ship's own Dogma attributes
	// (attr 113 EM, 110 Thermal, 109 Kinetic, 111 Explosive); absent attribute = 0% resist (resonance 1.0).
	hullRes := func(id int32) float64 {
		if v := attrs[id]; v > 0 && v <= 1.0 {
			return v
		}
		return 1.0
	}
	structRes := [4]float64{hullRes(113), hullRes(110), hullRes(109), hullRes(111)}

	// Accumulators for stacking-penalized bonuses
	var (
		shieldResistMods [4][]float64 // negative percentages like -30 -> 0.70 resonance multiplier
		armorResistMods  [4][]float64
		turretDmgMods    []float64 // Gyrostabilizer / Heat Sink / Magnetic Field Stabilizer (turrets only)
		turretRofMods    []float64
		turretOptMods    []float64 // Tracking Computer / Tracking Enhancer / Locus Rigs (optimal range)
		turretFallMods   []float64 // Tracking Computer / Tracking Enhancer (falloff range)
		turretTrackMods  []float64 // Tracking Computer / Tracking Enhancer (tracking speed)
		missileDmgMods   []float64 // Ballistic Control System / Warhead Rigs (missiles only)
		missileRofMods   []float64
		missileRangeMods []float64 // Missile Guidance Computer / Enhancer (range)
		droneDmgMods     []float64 // Drone Damage Amplifier (drones only)
		targetRangeMods  []float64 // Sensor Booster / Signal Amplifier / Ionic Field Projector (attr 237)
		scanResMods      []float64 // Sensor Booster / Signal Amplifier / Targeting System Subcontroller (attr 566)
		sensorStrMods    []float64 // Sensor Booster ECCM / Sensor Backup Array (attr 240..243)
		lockedTargetFlat int       // Signal Amplifier / Auto Targeting System (attr 235)
		speedMods        []float64
		inertiaMods      []float64
		shieldFlatHP     float64 // Shield Extenders
		armorFlatHP      float64 // Armor Plates
		shieldPctMods []float64
		armorPctMods  []float64
		propulsion    []struct {
			speedFactor, thrust, heat float64
			isMWD                     bool
		}
		missileRangeKM float64
	)

	var (
		cpuUsed, pgUsed, calibUsed     float64
		turretsUsed, launchersUsed     int
		activeCapDrain                 float64
		propCapDrain                   float64
		repCapDrain                    float64
		weaponCapDrain                 float64
		capInjectionGJs                float64
		shieldBoostHPs                 float64
		armorRepHPs                    float64
		turretDPS, missileDPS          float64
		alphaVolley                    float64
		alphaTurret, alphaMissile      float64
		bestOptimalKM                  float64
		bestFalloffKM                  float64
		turretTrackingSum              float64
		turretTrackingWeight           float64
		missileExpRadSum               float64
		missileExpVelSum               float64
		missileDRFSum                  float64
		missileAppWeight               float64
		droneRangeBonusKM              float64
		hasPilotWeb                    bool
		pilotWebFactor                 float64
		pilotWebRangeKM                float64
		hasActiveMWD                   bool
		mwdSigBloomM                   float64
		dmgEM, dmgTh, dmgKi, dmgEx     float64
		modulesCostISK                 float64
		cpuFlatBonus, pgFlatBonus      float64
		dcApplied                      bool
		passiveShieldResistMods        [4][]float64
		passiveArmorResistMods         [4][]float64
		liveModules                    []LiveModuleSpec
	)
	cpuOutputMult := 1.0
	pgOutputMult := 1.0
	baseShieldRes := shieldRes
	baseArmorRes := armorRes

	for _, mod := range fit.Modules {
		if mod.TypeID <= 0 {
			continue
		}
		spec := itemSpecs[mod.TypeID]
		if spec != nil && spec.LiveSellPrice > 0 {
			modulesCostISK += spec.LiveSellPrice
		} else if mod.UnitPriceISK > 0 {
			modulesCostISK += mod.UnitPriceISK
		}
		if mod.State == ModuleOffline || spec == nil {
			continue
		}

		ma := spec.Attributes
		lowerName := strings.ToLower(spec.Name)
		groupLower := strings.ToLower(spec.GroupName)

		// Official EVE CPU & Powergrid usage reductions from pilot fitting skills:
		//   Weapon Upgrades (-5%/lvl CPU) -> Turrets, Launchers, Damage Amps, Tracking/Guidance mods
		//   Electronics Upgrades (-5%/lvl CPU) -> Sensor Booster, Signal Amp, Sensor Backup, Target Painter, Cloak
		//   Energy Grid Upgrades (-5%/lvl CPU) -> Cap Recharger, Cap Power Relay, PDS, Cap Flux Coil, RCU
		//   Advanced Weapon Upgrades (-2%/lvl PG) -> Turrets & Launchers
		//   Shield Upgrades (-5%/lvl PG) -> Shield Extenders & Shield Rechargers
		modCPU := ma[50]
		modPG := ma[30]
		isWeaponMod := mod.SlotKind == SlotHigh && (strings.Contains(lowerName, "launcher") || strings.Contains(groupLower, "launcher") ||
			strings.Contains(lowerName, "blaster") || strings.Contains(lowerName, "railgun") ||
			strings.Contains(lowerName, "laser") || strings.Contains(lowerName, "beam") || strings.Contains(lowerName, "pulse") ||
			strings.Contains(lowerName, "autocannon") || strings.Contains(lowerName, "artillery") ||
			strings.Contains(lowerName, "disintegrator") || strings.Contains(lowerName, "vorton"))
		isWeaponUpgradeMod := strings.Contains(lowerName, "gyrostabilizer") || strings.Contains(lowerName, "heat sink") ||
			strings.Contains(lowerName, "magnetic field stabilizer") || strings.Contains(lowerName, "ballistic control") ||
			strings.Contains(lowerName, "entropic radiation sink") || strings.Contains(lowerName, "tracking computer") ||
			strings.Contains(lowerName, "tracking enhancer") || strings.Contains(lowerName, "missile guidance")
		isElectronicsUpgradeMod := strings.Contains(lowerName, "sensor booster") || strings.Contains(lowerName, "signal amplifier") ||
			strings.Contains(lowerName, "sensor backup") || strings.Contains(lowerName, "target painter") ||
			strings.Contains(lowerName, "cloaking device")
		isEnergyGridUpgradeMod := strings.Contains(lowerName, "cap recharger") || strings.Contains(lowerName, "capacitor power relay") ||
			strings.Contains(lowerName, "power diagnostic") || strings.Contains(lowerName, "capacitor flux coil") ||
			strings.Contains(lowerName, "reactor control unit") || strings.Contains(lowerName, "co-processor")
		isShieldUpgradeMod := strings.Contains(lowerName, "shield extender") || strings.Contains(lowerName, "shield recharger")

		if modCPU > 0 {
			switch {
			case isWeaponMod || isWeaponUpgradeMod:
				modCPU *= math.Max(0.5, 1.0-0.05*weaponUpgLvl)
			case isElectronicsUpgradeMod:
				modCPU *= math.Max(0.5, 1.0-0.05*elecUpgLvl)
			case isEnergyGridUpgradeMod:
				modCPU *= math.Max(0.5, 1.0-0.05*engGridUpgLvl)
			}
		}
		if modPG > 0 {
			switch {
			case isWeaponMod:
				modPG *= math.Max(0.5, 1.0-0.02*advWeaponUpgLvl)
			case isShieldUpgradeMod:
				modPG *= math.Max(0.5, 1.0-0.05*shieldUpgLvl)
			}
		}
		cpuUsed += modCPU
		pgUsed += modPG
		if mod.SlotKind == SlotRig {
			calibUsed += ma[1153] // upgradeCost
		}

		// Overheat bonus (+15% performance when overheated)
		heatMult := 1.0
		if mod.State == ModuleOverheated {
			heatMult = 1.15
		}

		var loadedCharge *ItemSpecDetail
		if mod.ChargeTypeID > 0 {
			loadedCharge = itemSpecs[mod.ChargeTypeID]
		}

		// Capacitor Booster injection (attr 67 capacitorBonus on loaded Cap Booster charge)
		if (mod.State == ModuleActive || mod.State == ModuleOverheated) && strings.Contains(lowerName, "capacitor booster") {
			cycleSec := ma[73] / 1000.0
			if cycleSec <= 0 {
				cycleSec = 12.0
			}
			capGain := 0.0
			if loadedCharge != nil {
				capGain = loadedCharge.Attributes[67]
			}
			if capGain <= 0 && mod.ChargeName != "" {
				capGain = parseCapBoosterChargeGJ(mod.ChargeName)
			}
			if capGain > 0 {
				capInjectionGJs += capGain / cycleSec
			}
		}

		// Capacitor drain for active modules (Ancillary Shield Booster with loaded Cap Booster charges drains 0 cap)
		// Official EVE skill reductions: High Speed Maneuvering (-5%/lvl MWD cap), Fuel Conservation (-10%/lvl AB cap),
		// Shield Compensation (-2%/lvl Shield Booster cap), Repair Systems (-5%/lvl Armor Rep cycle), Controlled Bursts (-5%/lvl Turret cap).
		isAncillaryShieldWithCharge := strings.Contains(lowerName, "ancillary shield booster") && mod.ChargeTypeID > 0
		isMWDMod := strings.Contains(lowerName, "microwarpdrive")
		isABMod := strings.Contains(lowerName, "afterburner")
		isShieldBoosterMod := ma[68] > 0 || strings.Contains(lowerName, "shield booster")
		isArmorRepMod := ma[84] > 0 || strings.Contains(lowerName, "armor repairer")
		isTurretCapMod := mod.SlotKind == SlotHigh && ma[6] > 0 && !strings.Contains(lowerName, "launcher")
		if (mod.State == ModuleActive || mod.State == ModuleOverheated) && ma[6] > 0 && ma[73] > 0 && !isAncillaryShieldWithCharge {
			cycleSec := ma[73] / 1000.0
			if isArmorRepMod {
				cycleSec *= math.Max(0.5, 1.0-0.05*repairSysLvl) // Repair Systems -5%/lvl cycle time
			}
			if cycleSec > 0 {
				capNeedMult := 1.0
				if loadedCharge != nil && loadedCharge.Attributes[604] > 0 {
					capNeedMult = loadedCharge.Attributes[604]
				}
				switch {
				case isMWDMod:
					capNeedMult *= math.Max(0.5, 1.0-0.05*hsmLvl) // High Speed Maneuvering -5%/lvl
				case isABMod:
					capNeedMult *= math.Max(0.4, 1.0-0.10*fuelConsLvl) // Fuel Conservation -10%/lvl
				case isShieldBoosterMod:
					capNeedMult *= math.Max(0.7, 1.0-0.02*shieldCompLvl) // Shield Compensation -2%/lvl
				case isTurretCapMod:
					capNeedMult *= math.Max(0.5, 1.0-0.05*ctrlBurstsLvl) * hullTraits.TurretCapMult // Controlled Bursts -5%/lvl + Hull trait
				}
				modDrain := (ma[6] * capNeedMult) / cycleSec
				activeCapDrain += modDrain
				if isMWDMod || isABMod {
					propCapDrain += modDrain
				} else if ma[68] > 0 || ma[84] > 0 {
					repCapDrain += modDrain
				}
			}
		}

		// Flat HP bonuses (Shield Extenders attr 72, Armor Plates attr 1159) — added BEFORE skill/rig multipliers
		if ma[72] > 0 {
			shieldFlatHP += ma[72]
		}
		if ma[1159] > 0 {
			armorFlatHP += ma[1159]
		}
		// Percentage HP bonuses (Shield/Armor Rigs) — stacking penalized, applied after the loop
		if ma[150] > 0 {
			shieldPctMods = append(shieldPctMods, ma[150]/100.0)
		}
		if ma[335] > 0 {
			armorPctMods = append(armorPctMods, ma[335]/100.0)
		}
		// CPU / Powergrid output mods (multiplicative, unpenalized in EVE):
		// Co-Processor & Processor Overclocking Unit Rig (attr 202 % / attr 424 flat)
		// Reactor Control Unit & Ancillary Current Router (attr 145 % / attr 549 flat)
		if ma[202] > 0 {
			cpuOutputMult *= (1.0 + ma[202]/100.0)
		} else if strings.Contains(lowerName, "processor overclocking unit") && ma[424] <= 0 {
			b := 0.10
			if spec.TechLevel >= 2 {
				b = 0.125
			}
			cpuOutputMult *= (1.0 + b)
		}
		if ma[424] > 0 {
			cpuFlatBonus += ma[424]
		}
		if ma[145] > 0 {
			pgOutputMult *= (1.0 + ma[145]/100.0)
		}
		if ma[549] > 0 {
			pgFlatBonus += ma[549]
		}

		// Signature radius & mass penalties (Shield Extenders / MWD / Plates)
		if ma[554] > 0 {
			sigRadius += ma[554]
			if isMWDMod && (mod.State == ModuleActive || mod.State == ModuleOverheated) {
				mwdSigBloomM += ma[554]
			}
		}
		if isMWDMod && (mod.State == ModuleActive || mod.State == ModuleOverheated) && ma[552] > 0 {
			// MWD signatureRadiusBonus percentage (attr 552, e.g. +500% -> 5x base bloom)
			bloom := sigRadius * (ma[552] / 100.0)
			sigRadius += bloom
			mwdSigBloomM += bloom
		}
		if ma[796] > 0 {
			mass += ma[796]
		}

		// Pilot Stasis Webifier detection (for accurate Combat Arena enemy slowdown)
		if (mod.State == ModuleActive || mod.State == ModuleOverheated) && strings.Contains(lowerName, "webifier") {
			hasPilotWeb = true
			wf := math.Abs(ma[20]) / 100.0
			if wf <= 0 || wf >= 0.95 {
				wf = 0.55
				if spec.TechLevel >= 2 {
					wf = 0.60
				}
			}
			if wf > pilotWebFactor {
				pilotWebFactor = wf
			}
			wr := ma[54] / 1000.0
			if wr <= 0 {
				wr = 10.0
			}
			if wr > pilotWebRangeKM {
				pilotWebRangeKM = wr
			}
		}

		// Sensor Booster / Signal Amplifier / Sensor Backup Array / Targeting Rigs
		isSeBo := strings.Contains(lowerName, "sensor booster")
		isPassiveTargetMod := strings.Contains(lowerName, "signal amplifier") ||
			strings.Contains(lowerName, "sensor backup array") ||
			strings.Contains(lowerName, "ionic field projector") ||
			strings.Contains(lowerName, "targeting system subcontroller") ||
			strings.Contains(lowerName, "auto targeting system")
		if (isSeBo && (mod.State == ModuleActive || mod.State == ModuleOverheated)) || isPassiveTargetMod {
			trB := ma[237] / 100.0
			srB := ma[566] / 100.0
			ssB := math.Max(math.Max(ma[240], ma[241]), math.Max(ma[242], ma[243])) / 100.0
			if isSeBo && trB <= 0 && srB <= 0 && ssB <= 0 {
				trB, srB, ssB = 0.25, 0.25, 0.40
				if spec.TechLevel >= 2 {
					trB, srB, ssB = 0.30, 0.30, 0.48
				}
			}
			if isSeBo {
				trB *= heatMult
				srB *= heatMult
				ssB *= heatMult
				if loadedCharge != nil {
					cn := strings.ToLower(loadedCharge.Name)
					switch {
					case strings.Contains(cn, "targeting range script"):
						trB *= 2.0
						srB = 0
						ssB = 0
					case strings.Contains(cn, "scan resolution script"):
						srB *= 2.0
						trB = 0
						ssB = 0
					case strings.Contains(cn, "eccm script"):
						ssB *= 2.0
						trB = 0
						srB = 0
					}
				}
			}
			if trB > 0 {
				targetRangeMods = append(targetRangeMods, trB)
			}
			if srB > 0 {
				scanResMods = append(scanResMods, srB)
			}
			if ssB > 0 {
				sensorStrMods = append(sensorStrMods, ssB)
			}
			if ma[235] > 0 {
				lockedTargetFlat += int(math.Round(ma[235]))
			}
		}

		// Drone Link Augmentor control range bonus (attr 459 droneRangeBonus in meters)
		if ma[459] > 0 {
			droneRangeBonusKM += ma[459] / 1000.0
		}

		// Tracking Computer / Tracking Enhancer (optimal attr 351, falloff attr 349, tracking attr 767)
		if strings.Contains(lowerName, "tracking computer") || strings.Contains(lowerName, "tracking enhancer") {
			if mod.State == ModuleActive || mod.State == ModuleOverheated || strings.Contains(lowerName, "tracking enhancer") {
				optB := ma[351] / 100.0
				fallB := ma[349] / 100.0
				trkB := ma[767] / 100.0
				if optB <= 0 && fallB <= 0 && trkB <= 0 {
					// Fallback for standard T1/T2 Tracking Computer / Enhancer
					optB, fallB, trkB = 0.075, 0.15, 0.15
					if spec.TechLevel >= 2 {
						optB, fallB, trkB = 0.10, 0.15, 0.15
					}
				}
				if loadedCharge != nil {
					cn := strings.ToLower(loadedCharge.Name)
					if strings.Contains(cn, "optimal range script") {
						optB *= 2.0
						fallB *= 2.0
						trkB = 0
					} else if strings.Contains(cn, "tracking speed script") {
						trkB *= 2.0
						optB = 0
						fallB = 0
					}
				}
				if optB > 0 {
					turretOptMods = append(turretOptMods, optB)
				}
				if fallB > 0 {
					turretFallMods = append(turretFallMods, fallB)
				}
				if trkB > 0 {
					turretTrackMods = append(turretTrackMods, trkB)
				}
			}
		}

		// Missile Guidance Computer / Missile Guidance Enhancer
		if strings.Contains(lowerName, "missile guidance") {
			if mod.State == ModuleActive || mod.State == ModuleOverheated || strings.Contains(lowerName, "enhancer") {
				velB := ma[547] / 100.0
				ftB := ma[557] / 100.0
				if velB <= 0 && ftB <= 0 {
					velB, ftB = 0.06, 0.06
				}
				if loadedCharge != nil {
					cn := strings.ToLower(loadedCharge.Name)
					if strings.Contains(cn, "range script") {
						velB *= 2.0
						ftB *= 2.0
					} else if strings.Contains(cn, "precision script") {
						velB = 0
						ftB = 0
					}
				}
				combinedRangeB := (1.0+velB)*(1.0+ftB) - 1.0
				if combinedRangeB > 0 {
					missileRangeMods = append(missileRangeMods, combinedRangeB)
				}
			}
		}

		// Propulsion (Afterburner / Microwarpdrive): official bonus = speedFactor% x thrust / total ship mass
		// (resolved after the loop once final hull mass is known)
		if (mod.State == ModuleActive || mod.State == ModuleOverheated) && ma[20] > 0 && !strings.Contains(lowerName, "webifier") {
			if isMWDMod {
				hasActiveMWD = true
			}
			propulsion = append(propulsion, struct {
				speedFactor, thrust, heat float64
				isMWD                     bool
			}{ma[20], ma[567], heatMult, isMWDMod})
		}
		// Agility mods (Inertial Stabilizers / Nanofiber: attr 169 agilityMultiplier negative %)
		if ma[169] < 0 {
			inertiaMods = append(inertiaMods, math.Abs(ma[169])/100.0)
		}

		// Damage Control special check (unpenalized hull/shield/armor resist boost)
		isActiveHardener := (ma[6] > 0 || strings.Contains(lowerName, "hardener")) &&
			!strings.Contains(lowerName, "damage control") &&
			!strings.Contains(lowerName, "energized") &&
			!strings.Contains(lowerName, "coating") &&
			!strings.Contains(lowerName, "amplifier") &&
			mod.SlotKind != SlotRig
		var modShieldResBon [4]float64
		var modArmorResBon [4]float64

		if strings.Contains(lowerName, "damage control") && !dcApplied {
			dcApplied = true
			// Official Damage Control II values: Shield +15%, Armor +15%, Hull +60% (data-driven when attrs exist)
			sB := math.Abs(ma[984])
			if sB == 0 {
				sB = 15.0
			}
			aB := math.Abs(ma[985])
			if aB == 0 {
				aB = 15.0
			}
			hB := math.Abs(ma[986])
			if hB == 0 {
				hB = 60.0
			}
			for i := 0; i < 4; i++ {
				shieldRes[i] *= (1.0 - sB/100.0)
				armorRes[i] *= (1.0 - aB/100.0)
				baseShieldRes[i] *= (1.0 - sB/100.0)
				baseArmorRes[i] *= (1.0 - aB/100.0)
				structRes[i] *= (1.0 - hB/100.0)
			}
		} else {
			// Standard Shield & Armor Resistance Hardeners / Amplifiers / Rigs
			// EVE stores resist bonuses as negative percentages (e.g. -30 = +30% resist)
			addShieldRes := func(idx int, val float64) {
				if val <= 0 {
					return
				}
				shieldResistMods[idx] = append(shieldResistMods[idx], val)
				if isActiveHardener {
					if val > modShieldResBon[idx] {
						modShieldResBon[idx] = val
					}
				} else {
					passiveShieldResistMods[idx] = append(passiveShieldResistMods[idx], val)
				}
			}
			addArmorRes := func(idx int, val float64) {
				if val <= 0 {
					return
				}
				armorResistMods[idx] = append(armorResistMods[idx], val)
				if isActiveHardener {
					if val > modArmorResBon[idx] {
						modArmorResBon[idx] = val
					}
				} else {
					passiveArmorResistMods[idx] = append(passiveArmorResistMods[idx], val)
				}
			}

			sAttrs := [4]int32{984, 987, 986, 985}
			if ma[984] < 0 || ma[985] < 0 || ma[986] < 0 || ma[987] < 0 {
				// Generic resist attributes
				for i, aid := range sAttrs {
					if ma[aid] < 0 {
						addShieldRes(i, math.Abs(ma[aid])/100.0*heatMult)
					}
				}
			}
			// Explicit Shield Resist Bonus attrs: EM 984 / 455, Th 458, Ki 457, Ex 456
			if v := firstNegAbs(ma, 455, 988); v > 0 {
				addShieldRes(0, v/100.0*heatMult)
			}
			if v := firstNegAbs(ma, 458, 991); v > 0 {
				addShieldRes(1, v/100.0*heatMult)
			}
			if v := firstNegAbs(ma, 457, 990); v > 0 {
				addShieldRes(2, v/100.0*heatMult)
			}
			if v := firstNegAbs(ma, 456, 989); v > 0 {
				addShieldRes(3, v/100.0*heatMult)
			}
			// Armor Resist Bonus attrs: EM 992/450, Th 995/453, Ki 994/452, Ex 993/451
			if v := firstNegAbs(ma, 992, 450); v > 0 {
				addArmorRes(0, v/100.0*heatMult)
			}
			if v := firstNegAbs(ma, 995, 453); v > 0 {
				addArmorRes(1, v/100.0*heatMult)
			}
			if v := firstNegAbs(ma, 994, 452); v > 0 {
				addArmorRes(2, v/100.0*heatMult)
			}
			if v := firstNegAbs(ma, 993, 451); v > 0 {
				addArmorRes(3, v/100.0*heatMult)
			}
			// Multispectrum Shield Hardener / Energized Adaptive Nano Membrane fallback by name
			if strings.Contains(lowerName, "multispectrum shield hardener") {
				b := 0.25 * heatMult
				if spec.TechLevel >= 2 {
					b = 0.30 * heatMult
				}
				for i := 0; i < 4; i++ {
					if modShieldResBon[i] == 0 {
						addShieldRes(i, b)
					}
				}
			} else if strings.Contains(lowerName, "multispectrum energized membrane") || strings.Contains(lowerName, "energized adaptive nano") {
				b := 0.16
				if spec.TechLevel >= 2 {
					b = 0.20
				}
				for i := 0; i < 4; i++ {
					addArmorRes(i, b)
				}
			}
		}

		// Active Shield Booster (attr 68) & Armor Repairer (attr 84)
		// Repair Systems (-5%/lvl Armor Rep cycle time) + Ship Hull Boost/Repair traits
		if (mod.State == ModuleActive || mod.State == ModuleOverheated) && ma[68] > 0 && ma[73] > 0 {
			cycleSec := ma[73] / 1000.0
			shieldBoostHPs += (ma[68] * heatMult * hullTraits.ShieldBoostMult) / cycleSec
		}
		if (mod.State == ModuleActive || mod.State == ModuleOverheated) && ma[84] > 0 && ma[73] > 0 {
			cycleSec := (ma[73] / 1000.0) * math.Max(0.5, 1.0-0.05*repairSysLvl)
			repAmount := ma[84]
			// Ancillary Armor Repairer loaded with Nanite Repair Paste heals 3x per cycle
			if strings.Contains(lowerName, "ancillary armor repairer") && mod.ChargeTypeID > 0 {
				repAmount *= 3.0
			}
			armorRepHPs += (repAmount * heatMult * hullTraits.ArmorRepMult) / cycleSec
		}

		// Damage Amplifiers are weapon-type specific in EVE and each group has its OWN stacking penalty chain:
		//   Gyrostabilizer / Heat Sink / Magnetic Field Stabilizer -> turrets only
		//   Ballistic Control System                               -> missiles only
		//   Drone Damage Amplifier                                 -> drones only
		if mod.SlotKind == SlotLow {
			isBCS := strings.Contains(lowerName, "ballistic control")
			isDDA := strings.Contains(lowerName, "drone damage")
			if ma[64] > 1.0 {
				switch {
				case isDDA:
					droneDmgMods = append(droneDmgMods, ma[64]-1.0)
				case isBCS:
					missileDmgMods = append(missileDmgMods, ma[64]-1.0)
				default:
					turretDmgMods = append(turretDmgMods, ma[64]-1.0)
				}
			}
			if ma[213] > 1.0 {
				missileDmgMods = append(missileDmgMods, ma[213]-1.0)
			}
			if ma[204] > 0 && ma[204] < 1.0 {
				if isBCS {
					missileRofMods = append(missileRofMods, 1.0/ma[204]-1.0)
				} else {
					turretRofMods = append(turretRofMods, 1.0/ma[204]-1.0)
				}
			}
		}

		// High-slot weapons (Turrets vs Launchers)
		if mod.SlotKind == SlotHigh {
			isLauncher := strings.Contains(lowerName, "launcher") || strings.Contains(strings.ToLower(spec.GroupName), "launcher")
			isTurret := ma[64] > 0 && !isLauncher && (strings.Contains(lowerName, "blaster") || strings.Contains(lowerName, "railgun") ||
				strings.Contains(lowerName, "laser") || strings.Contains(lowerName, "beam") || strings.Contains(lowerName, "pulse") ||
				strings.Contains(lowerName, "autocannon") || strings.Contains(lowerName, "artillery") || ma[54] > 0)

			if isLauncher {
				launchersUsed++
				cycleSec := ma[51] / 1000.0 // speed / ROF ms
				if cycleSec <= 0 {
					cycleSec = 5.0
				}
				baseVolley := 85.0
				if spec.TechLevel >= 2 {
					baseVolley = 105.0
				}
				if mod.ChargeTypeID > 0 {
					if cs := itemSpecs[mod.ChargeTypeID]; cs != nil {
						cv := cs.Attributes[114] + cs.Attributes[116] + cs.Attributes[117] + cs.Attributes[118]
						if cv > 0 {
							baseVolley = cv
							dmgEM += cs.Attributes[114] / cycleSec
							dmgEx += cs.Attributes[116] / cycleSec
							dmgKi += cs.Attributes[117] / cycleSec
							dmgTh += cs.Attributes[118] / cycleSec
						}
					}
				} else {
					dmgKi += (baseVolley * 0.65) / cycleSec
					dmgTh += (baseVolley * 0.35) / cycleSec
				}
				// Base Missile Size Skill (+5%/lvl) x Warhead Upgrades (+2%/lvl) x Ship Hull Missile Damage trait
				missileSizeLvl := getItemPrimarySkillLvl(spec)
				if loadedCharge != nil && len(loadedCharge.RequiredSkills) > 0 && len(liveSkillMap) > 0 {
					missileSizeLvl = getItemPrimarySkillLvl(loadedCharge)
				}
				volley := baseVolley * (1.0 + 0.05*missileSizeLvl) * (1.0 + 0.02*warheadUpgLvl) * hullTraits.MissileDmgMult * heatMult
				alphaVolley += volley
				missileDPS += volley / cycleSec
				alphaMissile += volley
				// Missile range = charge max velocity x flight time (official Dogma attrs 37 / 281), x launcher range bonuses
				rangeKM := 28.0
				expRad := 140.0
				expVel := 100.0
				drf := 0.682
				if loadedCharge != nil {
					if loadedCharge.Attributes[37] > 0 && loadedCharge.Attributes[281] > 0 {
						rangeKM = (loadedCharge.Attributes[37] * (loadedCharge.Attributes[281] / 1000.0)) / 1000.0
					}
					if loadedCharge.Attributes[654] > 0 {
						expRad = loadedCharge.Attributes[654]
					}
					if loadedCharge.Attributes[653] > 0 {
						expVel = loadedCharge.Attributes[653]
					}
					if loadedCharge.Attributes[1353] > 0 {
						drf = loadedCharge.Attributes[1353]
					}
				} else if strings.Contains(lowerName, "rocket") {
					rangeKM, expRad, expVel, drf = 10.0, 20.0, 150.0, 0.56
				} else if strings.Contains(lowerName, "light missile") {
					rangeKM, expRad, expVel, drf = 38.0, 40.0, 170.0, 0.582
				} else if strings.Contains(lowerName, "heavy assault") {
					rangeKM, expRad, expVel, drf = 18.0, 125.0, 102.0, 0.682
				} else if strings.Contains(lowerName, "cruise") {
					rangeKM, expRad, expVel, drf = 115.0, 330.0, 68.0, 0.882
				} else if strings.Contains(lowerName, "torpedo") {
					rangeKM, expRad, expVel, drf = 30.0, 450.0, 56.0, 0.944
				}
				// Missile Bombardment (+10%/lvl flight time) & Missile Projection (+10%/lvl max velocity) x Hull trait
				rangeKM *= (1.0 + 0.10*missileBombLvl) * (1.0 + 0.10*missileProjLvl) * hullTraits.MissileRangeMult
				// Guided Missile Precision (-5%/lvl exp radius) & Target Navigation Prediction (+10%/lvl exp velocity)
				expRad *= math.Max(0.5, 1.0-0.05*guidedPrecLvl)
				expVel *= 1.0 + 0.10*tgtNavPredLvl
				wDPS := volley / cycleSec
				missileExpRadSum += expRad * wDPS
				missileExpVelSum += expVel * wDPS
				missileDRFSum += drf * wDPS
				missileAppWeight += wDPS
				if rangeKM > missileRangeKM {
					missileRangeKM = rangeKM
				}
			} else if isTurret {
				turretsUsed++
				cycleSec := ma[51] / 1000.0
				if cycleSec <= 0 {
					cycleSec = 4.0
				}
				dmgMult := ma[64]
				if dmgMult <= 0 {
					dmgMult = 2.0
				}
				baseCharge := 18.0
				if mod.ChargeTypeID > 0 {
					if cs := itemSpecs[mod.ChargeTypeID]; cs != nil {
						cv := cs.Attributes[114] + cs.Attributes[116] + cs.Attributes[117] + cs.Attributes[118]
						if cv > 0 {
							baseCharge = cv
							dmgEM += (cs.Attributes[114] * dmgMult) / cycleSec
							dmgEx += (cs.Attributes[116] * dmgMult) / cycleSec
							dmgKi += (cs.Attributes[117] * dmgMult) / cycleSec
							dmgTh += (cs.Attributes[118] * dmgMult) / cycleSec
						}
					}
				} else {
					dmgTh += (baseCharge * dmgMult * 0.55) / cycleSec
					dmgKi += (baseCharge * dmgMult * 0.45) / cycleSec
				}
				// Base Turret Size Skill (+5%/lvl) x Surgical Strike (+3%/lvl) x Ship Hull Turret Damage trait
				turretSizeLvl := getItemPrimarySkillLvl(spec)
				volley := baseCharge * dmgMult * (1.0 + 0.05*turretSizeLvl) * (1.0 + 0.03*surgStrikeLvl) * hullTraits.TurretDmgMult * heatMult
				alphaVolley += volley
				wDPS := volley / cycleSec
				turretDPS += wDPS
				alphaTurret += volley
				// Sharpshooter (+5%/lvl Optimal Range) & Trajectory Analysis (+5%/lvl Falloff Range)
				optKM := (ma[54] / 1000.0) * (1.0 + 0.05*sharpshooterLvl)
				fallKM := (ma[158] / 1000.0) * (1.0 + 0.05*trajAnalysisLvl)
				// Official CCP Turret Unified Tracking Score (rad/s * 40,000 / optimalSigRadius) x Motion Prediction (+5%/lvl)
				sigRes := ma[620]
				if sigRes <= 0 {
					switch {
					case strings.Contains(lowerName, "125mm") || strings.Contains(lowerName, "75mm") || strings.Contains(lowerName, "small") || strings.Contains(lowerName, "light") || strings.Contains(lowerName, "gatling"):
						sigRes = 40.0
					case strings.Contains(lowerName, "425mm") || strings.Contains(lowerName, "mega") || strings.Contains(lowerName, "large") || strings.Contains(lowerName, "1400mm") || strings.Contains(lowerName, "800mm") || strings.Contains(lowerName, "tachyon"):
						sigRes = 400.0
					default:
						sigRes = 125.0
					}
				}
				tracking := ma[160]
				if tracking > 0 && tracking <= 2.0 {
					// Raw rad/s in SDE -> convert to CCP unified tracking score (at 40,000m sig resolution)
					tracking = tracking * (40000.0 / sigRes)
				} else if tracking <= 0 {
					// Reasonable unified tracking fallback by turret size if SDE attr 160 is absent
					switch {
					case sigRes <= 40.0:
						tracking = 160.0
					case sigRes >= 400.0:
						tracking = 8.0
					default:
						tracking = 35.0
					}
				}
				tracking *= 1.0 + 0.05*motionPredLvl
				if loadedCharge != nil {
					if loadedCharge.Attributes[120] > 0 {
						optKM *= loadedCharge.Attributes[120]
					}
					if loadedCharge.Attributes[517] > 0 {
						fallKM *= loadedCharge.Attributes[517]
					}
					if loadedCharge.Attributes[244] > 0 {
						tracking *= loadedCharge.Attributes[244]
					}
				}
				turretTrackingSum += tracking * wDPS
				turretTrackingWeight += wDPS
				if optKM > bestOptimalKM {
					bestOptimalKM = optKM
				}
				if fallKM > bestFalloffKM {
					bestFalloffKM = fallKM
				}
				// Track cap-consuming turrets (Energy/Hybrid) with Controlled Bursts (-5%/lvl) + Hull trait
				if ma[6] > 0 && cycleSec > 0 {
					capNeedMult := math.Max(0.5, 1.0-0.05*ctrlBurstsLvl) * hullTraits.TurretCapMult
					if loadedCharge != nil && loadedCharge.Attributes[604] > 0 {
						capNeedMult *= loadedCharge.Attributes[604]
					}
					weaponCapDrain += (ma[6] * capNeedMult) / cycleSec
				}
			}
		}

		// Register fitted active non-weapon modules for the Live Sandbox EVE Module Icon Rack
		if mod.SlotKind != SlotRig && !strings.Contains(lowerName, "launcher") &&
			!strings.Contains(lowerName, "blaster") && !strings.Contains(lowerName, "railgun") &&
			!strings.Contains(lowerName, "beam laser") && !strings.Contains(lowerName, "pulse laser") &&
			!strings.Contains(lowerName, "autocannon") && !strings.Contains(lowerName, "artillery") &&
			!strings.Contains(lowerName, "disintegrator") && !strings.Contains(lowerName, "vorton") {
			cycSec := ma[73] / 1000.0
			if cycSec <= 0 {
				cycSec = ma[51] / 1000.0
			}
			if cycSec <= 0 {
				cycSec = 10.0
			}
			capNeed := ma[6]
			if loadedCharge != nil && loadedCharge.Attributes[604] > 0 {
				capNeed *= loadedCharge.Attributes[604]
			}
			switch {
			case isMWDMod:
				capNeed *= math.Max(0.5, 1.0-0.05*hsmLvl)
			case isABMod:
				capNeed *= math.Max(0.4, 1.0-0.10*fuelConsLvl)
			case isShieldBoosterMod:
				capNeed *= math.Max(0.7, 1.0-0.02*shieldCompLvl)
			case isArmorRepMod:
				cycSec *= math.Max(0.5, 1.0-0.05*repairSysLvl)
			}
			capDrain := 0.0
			if capNeed > 0 && cycSec > 0 && !isAncillaryShieldWithCharge {
				capDrain = capNeed / cycSec
			}
			hasShieldRes := modShieldResBon[0] > 0 || modShieldResBon[1] > 0 || modShieldResBon[2] > 0 || modShieldResBon[3] > 0
			hasArmorRes := modArmorResBon[0] > 0 || modArmorResBon[1] > 0 || modArmorResBon[2] > 0 || modArmorResBon[3] > 0

			cat := ""
			usesCharges := false
			maxCharges := 0
			capInject := 0.0
			sRepHPs := 0.0
			aRepHPs := 0.0
			wFactor := 0.0
			wRange := 0.0

			switch {
			case strings.Contains(lowerName, "microwarpdrive"):
				cat = "prop_mwd"
			case strings.Contains(lowerName, "afterburner"):
				cat = "prop_ab"
			case strings.Contains(lowerName, "capacitor booster"):
				cat = "cap_booster"
				usesCharges = true
				if loadedCharge != nil {
					capInject = loadedCharge.Attributes[67]
					if spec.Capacity > 0 && loadedCharge.Volume > 0 {
						maxCharges = int(math.Floor(spec.Capacity / loadedCharge.Volume))
					}
				}
				if capInject <= 0 && mod.ChargeName != "" {
					capInject = parseCapBoosterChargeGJ(mod.ChargeName)
				}
				if capInject <= 0 {
					capInject = 400
				}
				if maxCharges <= 0 {
					maxCharges = 8
				}
			case ma[68] > 0 || strings.Contains(lowerName, "shield booster"):
				cat = "shield_rep"
				if ma[68] > 0 && cycSec > 0 {
					sRepHPs = (ma[68] * heatMult * hullTraits.ShieldBoostMult) / cycSec
				}
				if strings.Contains(lowerName, "ancillary shield booster") && isAncillaryShieldWithCharge {
					usesCharges = true
					if spec.Capacity > 0 && loadedCharge != nil && loadedCharge.Volume > 0 {
						maxCharges = int(math.Floor(spec.Capacity / loadedCharge.Volume))
					}
					if maxCharges <= 0 {
						maxCharges = 9
					}
					capNeed = 0
					capDrain = 0
				}
			case ma[84] > 0 || strings.Contains(lowerName, "armor repairer"):
				cat = "armor_rep"
				if ma[84] > 0 && cycSec > 0 {
					repAmt := ma[84]
					if strings.Contains(lowerName, "ancillary armor repairer") && mod.ChargeTypeID > 0 {
						repAmt *= 3.0
					}
					aRepHPs = (repAmt * heatMult * hullTraits.ArmorRepMult) / cycSec
				}
				if strings.Contains(lowerName, "ancillary armor repairer") && mod.ChargeTypeID > 0 {
					usesCharges = true
					maxCharges = 8
				}
			case hasShieldRes || (isActiveHardener && strings.Contains(lowerName, "shield")):
				cat = "shield_hardener"
				if capNeed <= 0 {
					capNeed = 20.0
					cycSec = 10.0
					capDrain = 2.0
				}
			case hasArmorRes || (isActiveHardener && strings.Contains(lowerName, "armor")):
				cat = "armor_hardener"
				if capNeed <= 0 {
					capNeed = 20.0
					cycSec = 10.0
					capDrain = 2.0
				}
			case strings.Contains(lowerName, "webifier"):
				cat = "web"
				wf := math.Abs(ma[20]) / 100.0
				if wf <= 0 || wf >= 0.95 {
					wf = 0.55
					if spec.TechLevel >= 2 {
						wf = 0.60
					}
				}
				wFactor = wf
				wRange = ma[54] / 1000.0
				if wRange <= 0 {
					wRange = 10.0
				}
			case capNeed > 0 && ma[73] > 0:
				cat = "utility"
			}

			if cat != "" {
				liveModules = append(liveModules, LiveModuleSpec{
					ID:           fmt.Sprintf("%s-%d", mod.SlotKind, mod.SlotIndex),
					SlotKind:     string(mod.SlotKind),
					SlotIndex:    mod.SlotIndex,
					TypeID:       mod.TypeID,
					Name:         spec.Name,
					Category:     cat,
					CapDrainGJs:  math.Round(capDrain*100) / 100,
					CapNeedGJ:    math.Round(capNeed*10) / 10,
					CycleSec:     math.Round(cycSec*10) / 10,
					UsesCharges:  usesCharges,
					MaxCharges:   maxCharges,
					ChargeName:   mod.ChargeName,
					CapInjectGJ:  math.Round(capInject),
					ShieldRepHPs: math.Round(sRepHPs*10) / 10,
					ArmorRepHPs:  math.Round(aRepHPs*10) / 10,
					WebFactor:    math.Round(wFactor*100) / 100,
					WebRangeKM:   math.Round(wRange*10) / 10,
					ShieldResBon: modShieldResBon,
					ArmorResBon:  modArmorResBon,
					StartsActive: mod.State == ModuleActive || mod.State == ModuleOverheated,
				})
			}
		}
	}

	// Apply CPU / PG percentage bonuses + Pilot Implants / Boosters
	hasImplant := func(key string) bool {
		for _, imp := range fit.Implants {
			if strings.EqualFold(strings.TrimSpace(imp), key) {
				return true
			}
		}
		return false
	}
	if hasImplant("cpu_3") {
		cpuOutputMult *= 1.03
	}
	if hasImplant("pg_3") {
		pgOutputMult *= 1.03
	}
	if hasImplant("cap_5") {
		capCapacity *= 1.05
	}
	if hasImplant("blue_pill") {
		shieldBoostHPs *= 1.20
	}
	if hasImplant("exile") {
		armorRepHPs *= 1.20
	}

	totalCPU := (baseCPU + cpuFlatBonus) * (1.0 + 0.05*cpuMgmtLvl) * cpuOutputMult
	totalPG := (basePG + pgFlatBonus) * (1.0 + 0.05*pgMgmtLvl) * pgOutputMult

	// Shield / Armor hit points (official order): (base + flat extenders/plates) x rig % (stacking penalized) x skill x hull trait
	// Shield Management +5%/lvl, Hull Upgrades +5%/lvl (armor)
	shieldHP = (shieldHP + shieldFlatHP) * applyStackedMultipliers(shieldPctMods) * (1.0 + 0.05*shieldMgmtLvl) * hullTraits.ShieldHPMult
	armorHP = (armorHP + armorFlatHP) * applyStackedMultipliers(armorPctMods) * (1.0 + 0.05*hullUpgLvl) * hullTraits.ArmorHPMult

	// Propulsion: velocity multiplier = 1 + speedFactor% x (1 + 5%/lvl Acceleration Control) x thrust / final ship mass
	accelControlMult := 1.0 + 0.05*accelCtrlLvl
	var scrammedSpeedMods []float64
	for _, p := range propulsion {
		bonus := (p.speedFactor / 100.0) * accelControlMult
		if p.thrust > 0 && mass > 0 {
			bonus *= p.thrust / mass
		}
		speedMods = append(speedMods, bonus*p.heat)
		if !p.isMWD {
			scrammedSpeedMods = append(scrammedSpeedMods, bonus*p.heat)
		}
	}

	// Apply official EVE Stacking Penalty to resistances + unpenalized Ship Hull resistance traits
	for i := 0; i < 4; i++ {
		if hullTraits.ShieldResistBon > 0 {
			shieldRes[i] *= (1.0 - hullTraits.ShieldResistBon)
			baseShieldRes[i] *= (1.0 - hullTraits.ShieldResistBon)
		}
		if hullTraits.ArmorResistBon > 0 {
			armorRes[i] *= (1.0 - hullTraits.ArmorResistBon)
			baseArmorRes[i] *= (1.0 - hullTraits.ArmorResistBon)
		}
		shieldRes[i] = applyStackedResistances(shieldRes[i], shieldResistMods[i])
		armorRes[i] = applyStackedResistances(armorRes[i], armorResistMods[i])
		baseShieldRes[i] = applyStackedResistances(baseShieldRes[i], passiveShieldResistMods[i])
		baseArmorRes[i] = applyStackedResistances(baseArmorRes[i], passiveArmorResistMods[i])
	}

	// Apply official Abyssal Deadspace Weather environmental modifiers
	switch strings.ToLower(strings.TrimSpace(fit.AbyssalWeather)) {
	case "electrical":
		// -50% EM Resistance, +50% Capacitor Recharge Speed
		shieldRes[0] = clampResonance(shieldRes[0] * 1.50)
		armorRes[0] = clampResonance(armorRes[0] * 1.50)
		baseShieldRes[0] = clampResonance(baseShieldRes[0] * 1.50)
		baseArmorRes[0] = clampResonance(baseArmorRes[0] * 1.50)
		capRechargeMs *= 0.50
	case "exotic":
		// -50% Kinetic Resistance
		shieldRes[2] = clampResonance(shieldRes[2] * 1.50)
		armorRes[2] = clampResonance(armorRes[2] * 1.50)
		baseShieldRes[2] = clampResonance(baseShieldRes[2] * 1.50)
		baseArmorRes[2] = clampResonance(baseArmorRes[2] * 1.50)
	case "firestorm":
		// -50% Thermal Resistance, +50% Armor Hit Points
		shieldRes[1] = clampResonance(shieldRes[1] * 1.50)
		armorRes[1] = clampResonance(armorRes[1] * 1.50)
		baseShieldRes[1] = clampResonance(baseShieldRes[1] * 1.50)
		baseArmorRes[1] = clampResonance(baseArmorRes[1] * 1.50)
		armorHP *= 1.50
	case "gamma":
		// -50% Explosive Resistance, +50% Shield Hit Points
		shieldRes[3] = clampResonance(shieldRes[3] * 1.50)
		armorRes[3] = clampResonance(armorRes[3] * 1.50)
		baseShieldRes[3] = clampResonance(baseShieldRes[3] * 1.50)
		baseArmorRes[3] = clampResonance(baseArmorRes[3] * 1.50)
		shieldHP *= 1.50
	case "dark":
		// -50% Turret Range, +50% Maximum Velocity
		bestOptimalKM *= 0.50
		bestFalloffKM *= 0.50
		maxVelocity *= 1.50
	}

	// Apply stacking penalties per weapon-type chain + official Gunnery / Missile skill ROF bonuses + Ship Hull ROF traits
	// Gunnery (-2%/lvl) x Rapid Firing (-4%/lvl); Missile Launcher Operation (-2%/lvl) x Rapid Launch (-3%/lvl)
	turretDmgAmp := applyStackedMultipliers(turretDmgMods)
	missileDmgAmp := applyStackedMultipliers(missileDmgMods)
	turretCycleSkill := math.Max(0.2, (1.0-0.02*gunneryLvl)*(1.0-0.04*rapidFireLvl))
	missileCycleSkill := math.Max(0.2, (1.0-0.02*mloLvl)*(1.0-0.03*rapidLaunchLvl))
	turretRofAmp := (applyStackedMultipliers(turretRofMods) / turretCycleSkill) * hullTraits.TurretRofMult
	missileRofAmp := (applyStackedMultipliers(missileRofMods) / missileCycleSkill) * hullTraits.MissileRofMult
	if hasImplant("dmg_3") {
		turretDmgAmp *= 1.03
		missileDmgAmp *= 1.03
	}
	turretDPS *= turretDmgAmp * turretRofAmp
	missileDPS *= missileDmgAmp * missileRofAmp
	alphaVolley = alphaTurret*turretDmgAmp + alphaMissile*missileDmgAmp

	// Apply Stacking Penalty to speed & inertia (and compute Warp Scrambler MWD-off speed/sig)
	baseVelocity := maxVelocity * hullTraits.MaxVelocityMult
	maxVelocity = baseVelocity * applyStackedMultipliers(speedMods)
	scrammedVelocity := baseVelocity * applyStackedMultipliers(scrammedSpeedMods)
	scrammedSig := math.Max(15.0, sigRadius-mwdSigBloomM)
	if len(inertiaMods) > 0 {
		sort.Slice(inertiaMods, func(i, j int) bool { return inertiaMods[i] > inertiaMods[j] })
		for idx, v := range inertiaMods {
			inertia *= (1.0 - v*StackingPenalty(idx))
		}
	}

	// Drones calculation
	var droneDPS, droneBWUsed, droneBayUsed float64
	for _, d := range fit.Drones {
		if d.Quantity <= 0 {
			continue
		}
		sp := itemSpecs[d.TypeID]
		unitVol := 5.0
		unitBW := 5.0
		unitDPS := 16.0
		var droneEMShare, droneExShare, droneKiShare, droneThShare float64
		if sp != nil {
			if sp.LiveSellPrice > 0 {
				modulesCostISK += sp.LiveSellPrice * float64(d.Quantity)
			}
			if sp.Volume > 0 {
				unitVol = sp.Volume
			}
			if sp.Attributes[1272] > 0 {
				unitBW = sp.Attributes[1272]
			}
			dmgSum := sp.Attributes[114] + sp.Attributes[116] + sp.Attributes[117] + sp.Attributes[118]
			dmgMult := sp.Attributes[64]
			if dmgMult <= 0 {
				dmgMult = 1.0
			}
			cyc := sp.Attributes[51] / 1000.0
			if dmgSum > 0 && cyc > 0 {
				unitDPS = (dmgSum * dmgMult) / cyc
				// Official drone damage type split from the drone's own Dogma attributes
				droneEMShare = sp.Attributes[114] / dmgSum
				droneExShare = sp.Attributes[116] / dmgSum
				droneKiShare = sp.Attributes[117] / dmgSum
				droneThShare = sp.Attributes[118] / dmgSum
			} else if unitBW >= 25 {
				unitDPS = 52.0
			} else if unitBW >= 10 {
				unitDPS = 28.0
			}
		}
		droneBayUsed += unitVol * float64(d.Quantity)
		if d.Active {
			activeCount := d.Quantity
			if droneBW > 0 && unitBW > 0 {
				maxByBW := int(math.Floor((droneBW - droneBWUsed) / unitBW))
				if activeCount > maxByBW {
					activeCount = maxByBW
				}
			}
			// Official EVE Drones skill limits active drones to 1 per skill level (0..5)
			maxDronesBySkill := int(math.Floor(dronesLvl))
			if maxDronesBySkill < 0 {
				maxDronesBySkill = 0
			} else if maxDronesBySkill > 5 {
				maxDronesBySkill = 5
			}
			if activeCount > maxDronesBySkill {
				activeCount = maxDronesBySkill
			}
			if activeCount > 0 {
				droneBWUsed += unitBW * float64(activeCount)
				// Drone Interfacing (+10%/lvl) x Ship Hull Drone Damage trait x Drone Damage Amplifiers (own stacking chain)
				dTotal := unitDPS * float64(activeCount) * (1.0 + 0.10*droneIntLvl) * hullTraits.DroneDmgMult * applyStackedMultipliers(droneDmgMods)
				droneDPS += dTotal
				if droneEMShare+droneExShare+droneKiShare+droneThShare > 0 {
					dmgEM += dTotal * droneEMShare
					dmgEx += dTotal * droneExShare
					dmgKi += dTotal * droneKiShare
					dmgTh += dTotal * droneThShare
				} else {
					dmgTh += dTotal * 0.50
					dmgKi += dTotal * 0.50
				}
			}
		}
	}

	// Build Defense Layers & EHP against selected PvE faction incoming damage
	shieldLayer := buildDefenseLayer(shieldHP, shieldRes, faction.IncomingDamage)
	armorLayer := buildDefenseLayer(armorHP, armorRes, faction.IncomingDamage)
	structLayer := buildDefenseLayer(structHP, structRes, faction.IncomingDamage)

	totalRawHP := shieldLayer.RawHP + armorLayer.RawHP + structLayer.RawHP
	totalEHP := shieldLayer.EHP + armorLayer.EHP + structLayer.EHP

	// Effective Sustained Active Tank (EHP/s)
	shieldEffMult := 1.0
	if shieldLayer.RawHP > 0 {
		shieldEffMult = shieldLayer.EHP / shieldLayer.RawHP
	}
	armorEffMult := 1.0
	if armorLayer.RawHP > 0 {
		armorEffMult = armorLayer.EHP / armorLayer.RawHP
	}
	// Passive shield peak regen = 2.5 * ShieldHP / (ShieldRechargeTime x Shield Operation -5%/lvl)
	shieldRechargeSec := (attrs[479] / 1000.0) * math.Max(0.5, 1.0-0.05*shieldOpLvl)
	if shieldRechargeSec <= 0 {
		shieldRechargeSec = 625.0 * math.Max(0.5, 1.0-0.05*shieldOpLvl)
	}
	passiveShieldHPs := (2.5 * shieldHP) / shieldRechargeSec
	sustainedTankEHPs := (passiveShieldHPs+shieldBoostHPs)*shieldEffMult + armorRepHPs*armorEffMult

	// Capacitor stability calculation (EVE Peak Recharge = 2.5 * Capacity / RechargeTime, minus Capacitor Booster injection)
	capRechargeSec := capRechargeMs / 1000.0
	peakRecharge := 0.0
	if capRechargeSec > 0 {
		peakRecharge = (2.5 * capCapacity) / capRechargeSec
	}
	netCapDrain := math.Max(0, activeCapDrain-capInjectionGJs)
	capStats := computeCapacitorStats(capCapacity, capRechargeSec, peakRecharge, netCapDrain)
	capStats.PropDrainGJs = math.Round(propCapDrain*100) / 100
	capStats.RepDrainGJs = math.Round(repCapDrain*100) / 100
	capStats.WeaponDrainGJs = math.Round(weaponCapDrain*100) / 100

	// Align Time = -ln(0.25) * Inertia * (Mass / 1,000,000)
	alignSec := -math.Log(0.25) * inertia * (mass / 1_000_000.0)
	alignRating := "STANDARD"
	switch {
	case alignSec < 2.0:
		alignRating = "INSTA-WARP"
	case alignSec < 4.5:
		alignRating = "AGILE"
	case alignSec >= 10.0:
		alignRating = "HEAVY"
	}

	// Damage Mix normalization & CCP Combat Arena weapon application metrics
	totalDPS := turretDPS + missileDPS + droneDPS
	dmgMix := normalizeDamageMix(dmgEM, dmgTh, dmgKi, dmgEx)

	// Apply stacking-penalized Tracking Computer / Enhancer, Missile Guidance & Ship Hull range/tracking traits
	if bestOptimalKM > 0 {
		bestOptimalKM *= applyStackedMultipliers(turretOptMods) * hullTraits.TurretOptMult
	}
	if bestFalloffKM > 0 {
		bestFalloffKM *= applyStackedMultipliers(turretFallMods) * hullTraits.TurretFallMult
	}
	if missileRangeKM > 0 {
		missileRangeKM *= applyStackedMultipliers(missileRangeMods)
	}
	// If no turrets are fitted but missiles are fitted, expose missile range as OptimalRangeKM for summary display
	if turretsUsed == 0 && missileRangeKM > 0 {
		bestOptimalKM = missileRangeKM
	}

	turretTracking := 0.0
	if turretTrackingWeight > 0 {
		turretTracking = (turretTrackingSum / turretTrackingWeight) * applyStackedMultipliers(turretTrackMods) * hullTraits.TurretTrackMult
	}
	missileExpRadius := 0.0
	missileExpVel := 0.0
	missileDRF := 0.0
	if missileAppWeight > 0 {
		missileExpRadius = missileExpRadSum / missileAppWeight
		missileExpVel = missileExpVelSum / missileAppWeight
		missileDRF = missileDRFSum / missileAppWeight
	}
	// Official EVE Drone Control Range: 20 km base + 5 km/lvl Drone Avionics + Drone Link Augmentors
	droneRangeKM := 20.0 + 5.0*droneAvionLvl + droneRangeBonusKM

	// Official CCP Targeting & Sensors Calculation
	// Max Targeting Range: base attr 76 (m -> km) x Long Range Targeting (+5%/lvl) x stacking-penalized mods (capped at 300 km)
	baseTargetRangeKM := attrs[76] / 1000.0
	if baseTargetRangeKM <= 0 {
		baseTargetRangeKM = 45.0
	}
	maxTargetRangeKM := baseTargetRangeKM * (1.0 + 0.05*longRangeTgtLvl) * applyStackedMultipliers(targetRangeMods)
	if maxTargetRangeKM > 300.0 {
		maxTargetRangeKM = 300.0
	}

	// Max Locked Targets: min(ship attr 192 + flat mods, pilot Target Management + Advanced Target Management cap)
	shipMaxLocked := int(math.Round(attrs[192]))
	if shipMaxLocked <= 0 {
		shipMaxLocked = 6
	}
	shipMaxLocked += lockedTargetFlat
	pilotMaxLocked := 2 + int(math.Floor(tgtMgmtLvl))
	if len(liveSkillMap) > 0 {
		pilotMaxLocked += int(math.Floor(advTgtMgmtLvl))
	} else if skillLevel >= 5.0 {
		pilotMaxLocked = 10 // Target Management V + Advanced Target Management III+
	}
	maxLockedTargets := shipMaxLocked
	if pilotMaxLocked < maxLockedTargets {
		maxLockedTargets = pilotMaxLocked
	}
	if maxLockedTargets < 1 {
		maxLockedTargets = 1
	}

	// Scan Resolution: base attr 564 (mm) x Signature Analysis (+5%/lvl) x stacking-penalized mods x Exotic weather (+50%)
	baseScanResMM := attrs[564]
	if baseScanResMM <= 0 {
		baseScanResMM = 300.0
	}
	scanResMM := baseScanResMM * (1.0 + 0.05*sigAnalysisLvl) * applyStackedMultipliers(scanResMods)
	if strings.EqualFold(strings.TrimSpace(fit.AbyssalWeather), "exotic") {
		scanResMM *= 1.50
	}

	// Racial Sensor Strength (attrs 208 RADAR, 209 LADAR, 210 Magnetometric, 211 Gravimetric)
	sensorType := "RADAR"
	baseSensorStr := attrs[208]
	if attrs[209] > baseSensorStr {
		baseSensorStr = attrs[209]
		sensorType = "LADAR"
	}
	if attrs[210] > baseSensorStr {
		baseSensorStr = attrs[210]
		sensorType = "Magnetometric"
	}
	if attrs[211] > baseSensorStr {
		baseSensorStr = attrs[211]
		sensorType = "Gravimetric"
	}
	if baseSensorStr <= 0 {
		baseSensorStr = 14.0
	}
	sensorStrength := baseSensorStr * applyStackedMultipliers(sensorStrMods)

	// Applied DPS vs Distance curve (0..80 km in 5 km steps)
	rangeCurve := buildRangeCurve(turretDPS, missileDPS, droneDPS, bestOptimalKM, bestFalloffKM, missileRangeKM, droneRangeKM)

	cpuGauge := buildResourceGauge(cpuUsed, totalCPU)
	pgGauge := buildResourceGauge(pgUsed, totalPG)
	calibGauge := buildResourceGauge(calibUsed, baseCalib)

	// Beginner-friendly Readiness Diagnostics
	grade, findings := evaluateReadiness(
		cpuGauge, pgGauge, calibGauge,
		shieldLayer, armorLayer,
		sustainedTankEHPs, totalDPS, capStats,
		alignSec, faction,
	)

	hullCost := shipSpec.LiveSellPrice
	totalFitCost := RoundISK(hullCost + modulesCostISK)

	// Skill prerequisite gap evaluation (works for All 0..5, Max Alpha, or live EVE SSO skills)
	missingSkills, lockedKeys := EvaluateFitSkillGaps(fit, shipSpec, itemSpecs, gapCapLevel, liveSkills)

	return &FitSimulationResult{
		Fit:                  fit,
		Slots:                shipSpec.Slots,
		Traits:               shipSpec.Traits,
		CPU:                  cpuGauge,
		Powergrid:            pgGauge,
		Calibration:          calibGauge,
		TurretsUsed:          turretsUsed,
		LaunchersUsed:        launchersUsed,
		Shield:               shieldLayer,
		Armor:                armorLayer,
		Structure:            structLayer,
		BaseShieldResists: ResistanceProfile{
			EM:        math.Round((1.0-baseShieldRes[0])*1000) / 10,
			Thermal:   math.Round((1.0-baseShieldRes[1])*1000) / 10,
			Kinetic:   math.Round((1.0-baseShieldRes[2])*1000) / 10,
			Explosive: math.Round((1.0-baseShieldRes[3])*1000) / 10,
		},
		BaseArmorResists: ResistanceProfile{
			EM:        math.Round((1.0-baseArmorRes[0])*1000) / 10,
			Thermal:   math.Round((1.0-baseArmorRes[1])*1000) / 10,
			Kinetic:   math.Round((1.0-baseArmorRes[2])*1000) / 10,
			Explosive: math.Round((1.0-baseArmorRes[3])*1000) / 10,
		},
		LiveModules:          liveModules,
		TotalRawHP:           math.Round(totalRawHP),
		TotalEHP:             math.Round(totalEHP),
		SustainedTankEHPs:    math.Round(sustainedTankEHPs*10) / 10,
		ActiveShieldRepHPs:   math.Round(shieldBoostHPs*10) / 10,
		ActiveArmorRepHPs:    math.Round(armorRepHPs*10) / 10,
		PassiveShieldPeakHPs: math.Round(passiveShieldHPs*10) / 10,
		Capacitor:            capStats,
		Offense: OffenseStats{
			TurretDPS:         math.Round(turretDPS*10) / 10,
			MissileDPS:        math.Round(missileDPS*10) / 10,
			DroneDPS:          math.Round(droneDPS*10) / 10,
			TotalDPS:          math.Round(totalDPS*10) / 10,
			AlphaVolley:       math.Round(alphaVolley),
			OptimalRangeKM:    math.Round(bestOptimalKM*10) / 10,
			FalloffRangeKM:    math.Round(bestFalloffKM*10) / 10,
			TurretTracking:    math.Round(turretTracking*100) / 100,
			MissileRangeKM:    math.Round(missileRangeKM*10) / 10,
			MissileExpRadiusM: math.Round(missileExpRadius*10) / 10,
			MissileExpVelMS:   math.Round(missileExpVel*10) / 10,
			MissileDRF:        math.Round(missileDRF*1000) / 1000,
			DroneRangeKM:      math.Round(droneRangeKM*10) / 10,
			HasPilotWeb:       hasPilotWeb,
			PilotWebFactor:    math.Round(pilotWebFactor*100) / 100,
			PilotWebRangeKM:   math.Round(pilotWebRangeKM*10) / 10,
			DamageMix:         dmgMix,
		},
		Navigation: NavigationStats{
			MaxVelocityMS:      math.Round(maxVelocity),
			ScrammedVelocityMS: math.Round(scrammedVelocity),
			HasActiveMWD:       hasActiveMWD,
			WarpSpeedAUS:       math.Round(warpSpeed*100) / 100,
			InertiaModifier:    math.Round(inertia*1000) / 1000,
			MassKG:             mass,
			AlignTimeSeconds:   math.Round(alignSec*100) / 100,
			AlignRating:        alignRating,
			SignatureRadiusM:   math.Round(sigRadius),
			ScrammedSignatureM: math.Round(scrammedSig),
			CargoCapacityM3:    math.Round(cargoCap),
			DroneBandwidth:     droneBW,
			DroneBandwidthUsed: droneBWUsed,
			DroneBayM3:         droneBay,
			DroneBayUsedM3:     math.Round(droneBayUsed*10) / 10,
		},
		Targeting: TargetingStats{
			MaxTargetingRangeKM: math.Round(maxTargetRangeKM*10) / 10,
			MaxLockedTargets:    maxLockedTargets,
			ScanResolutionMM:    math.Round(scanResMM),
			SensorStrength:      math.Round(sensorStrength*10) / 10,
			SensorType:          sensorType,
		},
		TargetFaction:   faction,
		ReadinessGrade:  grade,
		Findings:        findings,
		MissingSkills:   missingSkills,
		LockedSlotKeys:  lockedKeys,
		RangeCurve:      rangeCurve,
		TotalFitCostISK: totalFitCost,
		HullCostISK:     RoundISK(hullCost),
		ModulesCostISK:  RoundISK(modulesCostISK),
		HubName:         hubName,
		EFTExport:       ExportEFT(fit),
		MultibuyText:    FormatMultibuy(fit),
	}
}

// EvaluateFitSkillGaps checks ship hull & every fitted module's required skills against either
// a live EVE SSO pilot skill map or a uniform preset level (3, 4, or 5).
func EvaluateFitSkillGaps(
	fit ShipFit,
	shipSpec *ItemSpecDetail,
	itemSpecs map[int32]*ItemSpecDetail,
	presetLevel int,
	liveSkills map[int32]int,
) ([]MissingSkillGap, []string) {
	levelOf := func(skillID int32) int {
		if liveSkills != nil {
			return liveSkills[skillID]
		}
		return presetLevel
	}

	gaps := make([]MissingSkillGap, 0)
	lockedSet := make(map[string]struct{})
	lockedKeys := make([]string, 0)

	if shipSpec != nil {
		for _, req := range shipSpec.RequiredSkills {
			cur := levelOf(req.SkillTypeID)
			if cur < req.Level {
				gaps = append(gaps, MissingSkillGap{
					ItemName:      shipSpec.Name,
					SlotIndex:     -1,
					SkillTypeID:   req.SkillTypeID,
					SkillName:     req.SkillName,
					RequiredLevel: req.Level,
					PilotLevel:    cur,
				})
			}
		}
	}

	for _, m := range fit.Modules {
		sp := itemSpecs[m.TypeID]
		if sp == nil {
			continue
		}
		slotKey := fmt.Sprintf("%s-%d", m.SlotKind, m.SlotIndex)
		for _, req := range sp.RequiredSkills {
			cur := levelOf(req.SkillTypeID)
			if cur < req.Level {
				gaps = append(gaps, MissingSkillGap{
					ItemName:      sp.Name,
					SlotKind:      m.SlotKind,
					SlotIndex:     m.SlotIndex,
					SkillTypeID:   req.SkillTypeID,
					SkillName:     req.SkillName,
					RequiredLevel: req.Level,
					PilotLevel:    cur,
				})
				if _, seen := lockedSet[slotKey]; !seen {
					lockedSet[slotKey] = struct{}{}
					lockedKeys = append(lockedKeys, slotKey)
				}
			}
		}
	}
	return gaps, lockedKeys
}

func firstNegAbs(attrs map[int32]float64, ids ...int32) float64 {
	for _, id := range ids {
		if v := attrs[id]; v < 0 {
			return math.Abs(v)
		}
	}
	return 0
}

func applyStackedResistances(baseResonance float64, bonuses []float64) float64 {
	if len(bonuses) == 0 {
		return clampResonance(baseResonance)
	}
	cp := append([]float64(nil), bonuses...)
	sort.Slice(cp, func(i, j int) bool { return cp[i] > cp[j] })
	res := baseResonance
	for idx, b := range cp {
		eff := b * StackingPenalty(idx)
		res *= (1.0 - eff)
	}
	return clampResonance(res)
}

func clampResonance(r float64) float64 {
	if r < 0.02 {
		return 0.02
	}
	if r > 1.0 {
		return 1.0
	}
	return r
}

func applyStackedMultipliers(bonuses []float64) float64 {
	if len(bonuses) == 0 {
		return 1.0
	}
	cp := append([]float64(nil), bonuses...)
	sort.Slice(cp, func(i, j int) bool { return cp[i] > cp[j] })
	mult := 1.0
	for idx, b := range cp {
		mult *= (1.0 + b*StackingPenalty(idx))
	}
	return mult
}

func buildDefenseLayer(rawHP float64, res [4]float64, incoming DamageProfile) DefenseLayerStats {
	pcts := ResistanceProfile{
		EM:        math.Round((1.0-res[0])*1000) / 10,
		Thermal:   math.Round((1.0-res[1])*1000) / 10,
		Kinetic:   math.Round((1.0-res[2])*1000) / 10,
		Explosive: math.Round((1.0-res[3])*1000) / 10,
	}
	weightedResonance := incoming.EM*res[0] + incoming.Thermal*res[1] + incoming.Kinetic*res[2] + incoming.Explosive*res[3]
	if weightedResonance <= 0.01 {
		weightedResonance = 0.25
	}
	ehp := rawHP / weightedResonance

	lowestType := "EM"
	lowestVal := pcts.EM
	hasHole := false
	checks := []struct {
		label string
		val   float64
		share float64
	}{
		{"EM", pcts.EM, incoming.EM},
		{"Thermal", pcts.Thermal, incoming.Thermal},
		{"Kinetic", pcts.Kinetic, incoming.Kinetic},
		{"Explosive", pcts.Explosive, incoming.Explosive},
	}
	for _, c := range checks {
		if c.val < lowestVal {
			lowestVal = c.val
			lowestType = c.label
		}
		if c.share >= 0.25 && c.val < 25.0 {
			hasHole = true
		}
	}
	return DefenseLayerStats{
		RawHP:      math.Round(rawHP),
		EHP:        math.Round(ehp),
		Resists:    pcts,
		LowestType: lowestType,
		HasHole:    hasHole,
	}
}

func computeCapacitorStats(capGJ, rechargeSec, peakRecharge, drainGJs float64) CapacitorStats {
	st := CapacitorStats{
		CapacityGJ:      math.Round(capGJ),
		RechargeSeconds: math.Round(rechargeSec*10) / 10,
		PeakRechargeGJs: math.Round(peakRecharge*10) / 10,
		ActiveDrainGJs:  math.Round(drainGJs*10) / 10,
		DeltaGJs:        math.Round((peakRecharge-drainGJs)*10) / 10,
	}
	if drainGJs <= 0.01 {
		st.Stable = true
		st.StablePercent = 100
		st.FormattedTime = "Stable 100%"
		return st
	}
	if peakRecharge >= drainGJs && peakRecharge > 0 {
		// Equilibrium cap percentage from EVE recharge parabola: R(x) = 4 * peak * sqrt(x) * (1 - sqrt(x))
		ratio := drainGJs / peakRecharge
		disc := math.Max(0, 1.0-ratio)
		sqrtX := 0.5 * (1.0 + math.Sqrt(disc))
		pct := math.Round(sqrtX*sqrtX*1000) / 10
		if pct > 99.9 {
			pct = 99.9
		}
		st.Stable = true
		st.StablePercent = pct
		st.FormattedTime = fmt.Sprintf("Stable %.0f%%", pct)
		return st
	}

	// Unstable: simulate the real EVE recharge curve dC/dt = (10*Cmax/T)*(sqrt(c)-c) - drain until empty
	secs := simulateCapTimeToEmpty(capGJ, rechargeSec, drainGJs)
	st.Stable = false
	st.TimeToEmptySec = math.Round(secs)
	mins := int(secs) / 60
	rem := int(secs) % 60
	st.FormattedTime = fmt.Sprintf("%02d:%02d", mins, rem)
	return st
}

// simulateCapTimeToEmpty integrates the official capacitor recharge formula in 0.5s steps (cap at 1 hour).
func simulateCapTimeToEmpty(capGJ, rechargeSec, drainGJs float64) float64 {
	if capGJ <= 0 {
		return 0
	}
	if rechargeSec <= 0 {
		return capGJ / math.Max(drainGJs, 0.1)
	}
	const dt = 0.5
	cur := capGJ
	for t := 0.0; t < 3600; t += dt {
		c := math.Max(0, cur/capGJ)
		recharge := (10.0 * capGJ / rechargeSec) * (math.Sqrt(c) - c)
		cur += (recharge - drainGJs) * dt
		if cur <= 0 {
			return t + dt
		}
	}
	return 3600
}

func parseCapBoosterChargeGJ(name string) float64 {
	low := strings.ToLower(name)
	for _, entry := range []struct {
		key string
		gj  float64
	}{
		{"3200", 3200},
		{"800", 800},
		{"400", 400},
		{"200", 200},
		{"150", 150},
		{"100", 100},
		{"75", 75},
		{"50", 50},
		{"25", 25},
	} {
		if strings.Contains(low, entry.key) {
			return entry.gj
		}
	}
	return 0
}

func buildResourceGauge(used, total float64) ResourceGauge {
	pct := 0.0
	if total > 0 {
		pct = (used / total) * 100.0
	}
	return ResourceGauge{
		Used:       math.Round(used*10) / 10,
		Total:      math.Round(total*10) / 10,
		Percent:    math.Round(pct*10) / 10,
		Remaining:  math.Round((total-used)*10) / 10,
		Overloaded: total > 0 && used > total+0.01,
	}
}

func normalizeDamageMix(em, th, ki, ex float64) DamageProfile {
	sum := em + th + ki + ex
	if sum <= 0 {
		return DamageProfile{EM: 25, Thermal: 25, Kinetic: 25, Explosive: 25}
	}
	return DamageProfile{
		EM:        math.Round((em / sum) * 100),
		Thermal:   math.Round((th / sum) * 100),
		Kinetic:   math.Round((ki / sum) * 100),
		Explosive: math.Round((ex / sum) * 100),
	}
}

func buildRangeCurve(turretDPS, missileDPS, droneDPS, optKM, fallKM, missileRangeKM, droneRangeKM float64) []RangeCurvePoint {
	if optKM <= 0 && turretDPS > 0 {
		optKM = 12
	}
	if fallKM <= 0 && turretDPS > 0 {
		fallKM = 8
	}
	if missileRangeKM <= 0 {
		missileRangeKM = math.Max(optKM, 28)
	}
	if droneRangeKM <= 0 {
		droneRangeKM = 45
	}
	pts := make([]RangeCurvePoint, 0, 17)
	for d := 0.0; d <= 80.0; d += 5.0 {
		appTurret := turretDPS
		if turretDPS > 0 && d > optKM {
			ratio := (d - optKM) / math.Max(fallKM, 1.0)
			appTurret = turretDPS * ccpTurretAvgDamageMult(math.Pow(0.5, ratio*ratio))
		} else if turretDPS > 0 {
			appTurret = turretDPS * ccpTurretAvgDamageMult(1.0)
		}
		appMissile := missileDPS
		if missileDPS > 0 && d > missileRangeKM {
			appMissile = 0
		}
		appDrone := droneDPS
		if droneDPS > 0 && d > droneRangeKM {
			appDrone = 0
		}
		pts = append(pts, RangeCurvePoint{
			DistanceKM: d,
			AppliedDPS: math.Round((appTurret+appMissile+appDrone)*10) / 10,
		})
	}
	return pts
}

func evaluateReadiness(
	cpu, pg, calib ResourceGauge,
	shield, armor DefenseLayerStats,
	sustainedEHPs, totalDPS float64,
	cap CapacitorStats,
	alignSec float64,
	faction PvEFactionPreset,
) (string, []ReadinessFinding) {
	findings := make([]ReadinessFinding, 0, 5)
	score := 100

	if cpu.Overloaded || pg.Overloaded || calib.Overloaded {
		score -= 45
		findings = append(findings, ReadinessFinding{
			Severity: "critical",
			Title:    "Fitting Resource Overload",
			Detail:   "CPU, Powergrid, or Calibration exceeds 100%. Swap a module to Compact or fit a Co-Processor / Reactor Control Unit.",
		})
	}
	if shield.HasHole && shield.RawHP >= armor.RawHP {
		score -= 22
		findings = append(findings, ReadinessFinding{
			Severity: "critical",
			Title:    fmt.Sprintf("Shield %s Resistance Hole vs %s", shield.LowestType, faction.ShortLabel),
			Detail:   faction.RecommendedTip,
		})
	} else if armor.HasHole && armor.RawHP > shield.RawHP {
		score -= 22
		findings = append(findings, ReadinessFinding{
			Severity: "critical",
			Title:    fmt.Sprintf("Armor %s Resistance Hole vs %s", armor.LowestType, faction.ShortLabel),
			Detail:   faction.RecommendedTip,
		})
	}
	if !cap.Stable && cap.TimeToEmptySec < 120 {
		score -= 20
		findings = append(findings, ReadinessFinding{
			Severity: "warn",
			Title:    fmt.Sprintf("Capacitor Depletes in %s", cap.FormattedTime),
			Detail:   "Add a Cap Recharger, Capacitor Flux Coil, or pulse your active repairer/propulsion module.",
		})
	}
	if sustainedEHPs < faction.BenchmarkDPS*0.45 && totalDPS > 0 {
		score -= 15
		findings = append(findings, ReadinessFinding{
			Severity: "warn",
			Title:    fmt.Sprintf("Light Tank (%.0f EHP/s vs %.0f DPS Benchmark)", sustainedEHPs, faction.BenchmarkDPS),
			Detail:   "Maintain range/transversal speed or upgrade your active tank before running higher-tier sites.",
		})
	}
	if len(findings) == 0 {
		findings = append(findings, ReadinessFinding{
			Severity: "ok",
			Title:    fmt.Sprintf("Combat Ready vs %s", faction.ShortLabel),
			Detail:   fmt.Sprintf("Resources balanced, %.0f EHP/s sustained tank, align time %.2fs.", sustainedEHPs, alignSec),
		})
	}

	grade := "S"
	switch {
	case score < 55:
		grade = "RISK"
	case score < 70:
		grade = "C"
	case score < 82:
		grade = "B"
	case score < 94:
		grade = "A"
	}
	return grade, findings
}

// hullTraitModifiers aggregates parsed CCP ship hull per-level skill bonuses and role bonuses.
type hullTraitModifiers struct {
	TurretDmgMult    float64
	TurretRofMult    float64
	TurretOptMult    float64
	TurretFallMult   float64
	TurretTrackMult  float64
	TurretCapMult    float64
	MissileDmgMult   float64
	MissileRofMult   float64
	MissileRangeMult float64
	DroneDmgMult     float64
	ShieldResistBon  float64
	ArmorResistBon   float64
	ShieldBoostMult  float64
	ArmorRepMult     float64
	ShieldHPMult     float64
	ArmorHPMult      float64
	MaxVelocityMult  float64
}

func defaultHullTraitModifiers() hullTraitModifiers {
	return hullTraitModifiers{
		TurretDmgMult:    1.0,
		TurretRofMult:    1.0,
		TurretOptMult:    1.0,
		TurretFallMult:   1.0,
		TurretTrackMult:  1.0,
		TurretCapMult:    1.0,
		MissileDmgMult:   1.0,
		MissileRofMult:   1.0,
		MissileRangeMult: 1.0,
		DroneDmgMult:     1.0,
		ShieldBoostMult:  1.0,
		ArmorRepMult:     1.0,
		ShieldHPMult:     1.0,
		ArmorHPMult:      1.0,
		MaxVelocityMult:  1.0,
	}
}

func parseTraitPercent(prefix string) (float64, bool) {
	p := strings.TrimSpace(prefix)
	if !strings.HasSuffix(p, "%") {
		return 0, false
	}
	p = strings.TrimSuffix(p, "%")
	p = strings.TrimPrefix(p, "+")
	v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
	if err != nil || v <= 0 {
		return 0, false
	}
	return v / 100.0, true
}

func parseShipHullTraitBonuses(traits *ItemTraits, skillLevel float64, liveSkills map[int32]int) hullTraitModifiers {
	m := defaultHullTraitModifiers()
	if traits == nil {
		return m
	}

	applyBonus := func(b TraitBonus, lvl float64, isRole bool) {
		if lvl <= 0 {
			return
		}
		pct, ok := parseTraitPercent(b.Prefix)
		if !ok {
			return
		}
		total := pct * lvl
		if isRole {
			if total > 6.0 {
				total = 6.0
			}
		} else {
			if total > 1.5 {
				total = 1.5
			}
		}
		t := strings.ToLower(b.Text)
		// Exclude non-combat / remote / EWAR / overheat-only trait lines to prevent false matches
		if strings.Contains(t, "remote") || strings.Contains(t, "mining") || strings.Contains(t, "ice ") ||
			strings.Contains(t, "gas ") || strings.Contains(t, "salvage") || strings.Contains(t, "probe") ||
			strings.Contains(t, "warp") || strings.Contains(t, "overheat") || strings.Contains(t, "heat damage") ||
			strings.Contains(t, "stasis") || strings.Contains(t, "ecm") || strings.Contains(t, "dampener") ||
			strings.Contains(t, "disruptor") || strings.Contains(t, "target painter") || strings.Contains(t, "nosferatu") ||
			strings.Contains(t, "neutralizer") || strings.Contains(t, "smartbomb") || strings.Contains(t, "bomb") ||
			strings.Contains(t, "command burst") {
			return
		}

		isTurretText := strings.Contains(t, "turret") || strings.Contains(t, "laser") || strings.Contains(t, "hybrid") || strings.Contains(t, "projectile") || strings.Contains(t, "disintegrator")
		isMissileText := strings.Contains(t, "missile") || strings.Contains(t, "rocket") || strings.Contains(t, "torpedo") || strings.Contains(t, "launcher")
		isDroneText := strings.Contains(t, "drone") && !strings.Contains(t, "mining")

		switch {
		case isDroneText && strings.Contains(t, "damage"):
			m.DroneDmgMult *= (1.0 + total)
		case isMissileText && strings.Contains(t, "rate of fire"):
			m.MissileRofMult /= math.Max(0.25, 1.0-math.Min(0.75, total))
		case isMissileText && strings.Contains(t, "damage"):
			m.MissileDmgMult *= (1.0 + total)
		case isMissileText && (strings.Contains(t, "velocity") || strings.Contains(t, "flight time")) && !strings.Contains(t, "explosion"):
			m.MissileRangeMult *= (1.0 + total)
		case isTurretText && strings.Contains(t, "rate of fire"):
			m.TurretRofMult /= math.Max(0.25, 1.0-math.Min(0.75, total))
		case isTurretText && (strings.Contains(t, "activation cost") || strings.Contains(t, "capacitor need")) && strings.Contains(t, "reduction"):
			m.TurretCapMult *= math.Max(0.25, 1.0-math.Min(0.75, total))
		case isTurretText && strings.Contains(t, "damage"):
			m.TurretDmgMult *= (1.0 + total)
		case isTurretText && strings.Contains(t, "optimal range"):
			m.TurretOptMult *= (1.0 + total)
		case isTurretText && strings.Contains(t, "falloff"):
			m.TurretFallMult *= (1.0 + total)
		case isTurretText && strings.Contains(t, "tracking"):
			m.TurretTrackMult *= (1.0 + total)
		case strings.Contains(t, "all shield resistance"):
			m.ShieldResistBon = 1.0 - (1.0-m.ShieldResistBon)*(1.0-math.Min(0.60, total))
		case strings.Contains(t, "all armor resistance"):
			m.ArmorResistBon = 1.0 - (1.0-m.ArmorResistBon)*(1.0-math.Min(0.60, total))
		case strings.Contains(t, "shield booster") && (strings.Contains(t, "boost amount") || strings.Contains(t, "bonus to shield booster")):
			m.ShieldBoostMult *= (1.0 + total)
		case strings.Contains(t, "armor repairer") && (strings.Contains(t, "repair amount") || strings.Contains(t, "bonus to armor repairer")):
			m.ArmorRepMult *= (1.0 + total)
		case strings.Contains(t, "shield hitpoints") || strings.Contains(t, "shield capacity"):
			m.ShieldHPMult *= (1.0 + total)
		case strings.Contains(t, "armor hitpoints"):
			m.ArmorHPMult *= (1.0 + total)
		case strings.Contains(t, "maximum velocity") && !strings.Contains(t, "missile") && !strings.Contains(t, "drone"):
			m.MaxVelocityMult *= (1.0 + total)
		}
	}

	for _, grp := range traits.SkillBonuses {
		lvl := skillLevel
		if len(liveSkills) > 0 && grp.SkillTypeID > 0 {
			lvl = float64(liveSkills[grp.SkillTypeID])
		}
		for _, b := range grp.Bonuses {
			applyBonus(b, lvl, false)
		}
	}
	for _, b := range traits.RoleBonuses {
		applyBonus(b, 1.0, true)
	}
	return m
}
