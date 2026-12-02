package domain

import (
	"fmt"
	"math"
	"strings"
)

// DuelOpponentPreset defines an enemy PvP or PvE boss profile for 1v1 second-by-second timeline simulation.
type DuelOpponentPreset struct {
	Key            string        `json:"key"`
	Name           string        `json:"name"`
	Role           string        `json:"role"` // Brawler | Kiter | Ganker | PvE Boss | Abyssal
	ShipTypeID     int32         `json:"ship_type_id"`
	TotalEHP       float64       `json:"total_ehp"`
	DPS            float64       `json:"dps"`
	ActiveTankEHPs float64       `json:"active_tank_ehps"`
	OptimalKM      float64       `json:"optimal_km"`
	FalloffKM      float64       `json:"falloff_km"`
	TrackingScore  float64       `json:"tracking_score"` // CCP unified turret tracking score (rad/s at 40,000m)
	SpeedMS        float64       `json:"speed_ms"`
	SigRadiusM     float64       `json:"sig_radius_m"`
	NeutGJs        float64       `json:"neut_gjs"`
	DamageProfile  DamageProfile `json:"damage_profile"`
	Summary        string        `json:"summary"`
}

// BuiltInDuelOpponents returns curated PvE boss & PvP enemy archetypes for 1v1 simulation.
func BuiltInDuelOpponents() []DuelOpponentPreset {
	return []DuelOpponentPreset{
		{
			Key: "l3_boss", Name: "L3 Pirate Cruiser Boss", Role: "PvE Boss", ShipTypeID: 17715,
			TotalEHP: 24000, DPS: 210, ActiveTankEHPs: 45, OptimalKM: 22, FalloffKM: 12, TrackingScore: 32,
			SpeedMS: 220, SigRadiusM: 145, NeutGJs: 0,
			DamageProfile: DamageProfile{EM: 0.25, Thermal: 0.35, Kinetic: 0.25, Explosive: 0.15},
			Summary:       "Sustained Level 3 mission wave pressure with moderate active tank.",
		},
		{
			Key: "catalyst_gank", Name: "High-Sec Catalyst Gank Squad (×3)", Role: "Ganker", ShipTypeID: 16240,
			TotalEHP: 6500, DPS: 1350, ActiveTankEHPs: 0, OptimalKM: 5, FalloffKM: 4, TrackingScore: 180,
			SpeedMS: 380, SigRadiusM: 68, NeutGJs: 0,
			DamageProfile: DamageProfile{EM: 0.0, Thermal: 0.50, Kinetic: 0.50, Explosive: 0.0},
			Summary:       "Extreme close-range Void blaster burst (Thermal/Kinetic) before CONCORD arrives (~18s in 0.6).",
		},
		{
			Key: "pvp_brawler", Name: "Faction Warfare Brawler Cruiser", Role: "Brawler", ShipTypeID: 626,
			TotalEHP: 32000, DPS: 420, ActiveTankEHPs: 115, OptimalKM: 9, FalloffKM: 6, TrackingScore: 48,
			SpeedMS: 520, SigRadiusM: 130, NeutGJs: 14,
			DamageProfile: DamageProfile{EM: 0.0, Thermal: 0.45, Kinetic: 0.55, Explosive: 0.0},
			Summary:       "Close-range scram-web brawler with medium energy neutralizer pressure.",
		},
		{
			Key: "pvp_kiter", Name: "Nano Kiter Cruiser (24 km)", Role: "Kiter", ShipTypeID: 2006,
			TotalEHP: 19500, DPS: 340, ActiveTankEHPs: 30, OptimalKM: 26, FalloffKM: 10, TrackingScore: 36,
			SpeedMS: 1450, SigRadiusM: 115, NeutGJs: 0,
			DamageProfile: DamageProfile{EM: 0.35, Thermal: 0.45, Kinetic: 0.20, Explosive: 0.0},
			Summary:       "High-transversal point kiter operating at 24 km edge of Warp Disruptor.",
		},
		{
			Key: "abyssal_vedmak", Name: "Abyssal T3 Triglavian Vedmak", Role: "Abyssal", ShipTypeID: 47270,
			TotalEHP: 28000, DPS: 310, ActiveTankEHPs: 95, OptimalKM: 18, FalloffKM: 8, TrackingScore: 52,
			SpeedMS: 440, SigRadiusM: 120, NeutGJs: 18,
			DamageProfile: DamageProfile{EM: 0.0, Thermal: 0.60, Kinetic: 0.0, Explosive: 0.40},
			Summary:       "Ramping disintegrator damage (+2%/sec Thermal/Explosive) paired with energy neutralizer.",
		},
	}
}

// LookupDuelOpponent returns the requested opponent archetype or the default L3 Boss.
func LookupDuelOpponent(key string) DuelOpponentPreset {
	k := strings.ToLower(strings.TrimSpace(key))
	for _, op := range BuiltInDuelOpponents() {
		if op.Key == k {
			return op
		}
	}
	return BuiltInDuelOpponents()[0]
}

// DuelSimRequest specifies the parameters for a second-by-second 1v1 combat timeline simulation.
type DuelSimRequest struct {
	Fit          ShipFit  `json:"fit"`
	OpponentKey  string   `json:"opponent_key"`
	OpponentFit  *ShipFit `json:"opponent_fit,omitempty"` // Optional full enemy ShipFit for Fit-vs-Fit Duel
	OpponentEFT  string   `json:"opponent_eft,omitempty"` // Optional raw EFT block to parse as enemy Fit
	RangeKM      float64  `json:"range_km"`
	EnemyWeb     bool     `json:"enemy_web"`
	EnemyScram   bool     `json:"enemy_scram"`
	EnemyNeut    bool     `json:"enemy_neut"`
	IncludeSweep bool     `json:"include_sweep,omitempty"`
}

// RangeSweepPoint captures the 1v1 outcome at one engagement distance for the Auto Tactical Advisor.
type RangeSweepPoint struct {
	RangeKM         float64 `json:"range_km"`
	Verdict         string  `json:"verdict"` // VICTORY | STALEMATE | DEFEAT
	TimeToKillSec   int     `json:"time_to_kill_sec"`
	TimeToDieSec    int     `json:"time_to_die_sec"`
	PilotAppliedDPS float64 `json:"pilot_applied_dps"`
	EnemyAppliedDPS float64 `json:"enemy_applied_dps"`
	RemainingHPPct  float64 `json:"remaining_hp_pct"`
}

// TacticalAdvisorResult summarizes the optimal engagement sweet-spot and danger zone across 2–46 km.
type TacticalAdvisorResult struct {
	BestRangeKM    float64           `json:"best_range_km"`
	BestVerdict    string            `json:"best_verdict"`
	BestTTKSec     int               `json:"best_ttk_sec"`
	SweetSpotLabel string            `json:"sweet_spot_label"`
	DangerZone     string            `json:"danger_zone"`
	Headline       string            `json:"headline"`
	Points         []RangeSweepPoint `json:"points"`
}

// DuelTimelinePoint captures both ships' exact health & capacitor percentages at second t.
type DuelTimelinePoint struct {
	Second       int     `json:"second"`
	PilotHP      float64 `json:"pilot_hp"`
	PilotHPPct   float64 `json:"pilot_hp_pct"`
	PilotCapPct  float64 `json:"pilot_cap_pct"`
	EnemyHP      float64 `json:"enemy_hp"`
	EnemyHPPct   float64 `json:"enemy_hp_pct"`
	PilotApplied float64 `json:"pilot_applied_dps"`
	EnemyApplied float64 `json:"enemy_applied_dps"`
}

// DuelSimulationResult is the complete second-by-second combat outcome for visual timeline scrubbing.
type DuelSimulationResult struct {
	Opponent        DuelOpponentPreset     `json:"opponent"`
	IsFitVsFit      bool                   `json:"is_fit_vs_fit"`
	RangeKM         float64                `json:"range_km"`
	Verdict         string                 `json:"verdict"` // VICTORY | DEFEAT | STALEMATE
	VerdictDetail   string                 `json:"verdict_detail"`
	TimeToKillSec   int                    `json:"time_to_kill_sec"` // 0 if enemy survived
	TimeToDieSec    int                    `json:"time_to_die_sec"`  // 0 if pilot survived
	CapBurnoutSec   int                    `json:"cap_burnout_sec"`  // 0 if cap stayed alive
	PilotAppliedDPS float64                `json:"pilot_applied_dps"`
	EnemyAppliedDPS float64                `json:"enemy_applied_dps"`
	DurationSec     int                    `json:"duration_sec"`
	Points          []DuelTimelinePoint    `json:"points"`
	Advisor         *TacticalAdvisorResult `json:"advisor,omitempty"`
}

// FitToDuelOpponent converts a simulated ShipFit into a DuelOpponentPreset descriptor for UI display.
func FitToDuelOpponent(enemySim *FitSimulationResult) DuelOpponentPreset {
	name := enemySim.Fit.Name
	if strings.TrimSpace(name) == "" {
		name = enemySim.Fit.ShipName
	}
	if strings.TrimSpace(name) == "" {
		name = "Custom Enemy Fit"
	}
	dmg := DamageProfile{
		EM:        enemySim.Offense.DamageMix.EM / 100.0,
		Thermal:   enemySim.Offense.DamageMix.Thermal / 100.0,
		Kinetic:   enemySim.Offense.DamageMix.Kinetic / 100.0,
		Explosive: enemySim.Offense.DamageMix.Explosive / 100.0,
	}
	if dmg.EM+dmg.Thermal+dmg.Kinetic+dmg.Explosive <= 0.01 {
		dmg = DamageProfile{EM: 0.25, Thermal: 0.25, Kinetic: 0.25, Explosive: 0.25}
	}
	optKM := enemySim.Offense.OptimalRangeKM
	if optKM <= 0 && enemySim.Offense.MissileRangeKM > 0 {
		optKM = enemySim.Offense.MissileRangeKM
	}
	if optKM <= 0 {
		optKM = 15
	}
	return DuelOpponentPreset{
		Key:            "custom_fit",
		Name:           name,
		Role:           "Fit-vs-Fit",
		ShipTypeID:     enemySim.Fit.ShipTypeID,
		TotalEHP:       enemySim.TotalEHP,
		DPS:            enemySim.Offense.TotalDPS,
		ActiveTankEHPs: enemySim.SustainedTankEHPs,
		OptimalKM:      optKM,
		FalloffKM:      enemySim.Offense.FalloffRangeKM,
		TrackingScore:  enemySim.Offense.TurretTracking,
		SpeedMS:        enemySim.Navigation.MaxVelocityMS,
		SigRadiusM:     enemySim.Navigation.SignatureRadiusM,
		DamageProfile:  dmg,
		Summary:        fmt.Sprintf("Live Fit-vs-Fit simulation against %s (%.0f EHP, %.0f DPS).", name, enemySim.TotalEHP, enemySim.Offense.TotalDPS),
	}
}

// ccpTurretHitChance computes the official CCP EVE Online turret hit probability:
//
//	P = 0.5 ^ ( ((angular * 40000) / (trackingScore * targetSig))^2 + (max(0, dist - opt) / falloff)^2 )
func ccpTurretHitChance(distKM, optKM, fallKM, trackingScore, angularRadS, targetSigM float64) float64 {
	if trackingScore <= 0 {
		trackingScore = 35.0
	}
	if targetSigM < 15.0 {
		targetSigM = 15.0
	}
	trackTerm := (angularRadS * 40000.0) / (trackingScore * targetSigM)
	rangeTerm := 0.0
	if distKM > optKM {
		rangeTerm = (distKM - optKM) / math.Max(fallKM, 0.5)
	}
	return math.Pow(0.5, trackTerm*trackTerm+rangeTerm*rangeTerm)
}

// ccpTurretAvgDamageMult computes the exact expected CCP turret damage multiplier for hit chance P:
//   - Roll < 0.01: Wrecking Shot = 3.0x damage
//   - 0.01 <= Roll < P: Normal hit = Roll + 0.49 (mean = (P + 0.99) / 2)
func ccpTurretAvgDamageMult(p float64) float64 {
	if p <= 0 {
		return 0
	}
	if p > 1.0 {
		p = 1.0
	}
	if p <= 0.01 {
		return 3.0 * p
	}
	return 0.03 + (p-0.01)*((p+0.99)/2.0)
}

// ccpMissileApplication computes the official CCP EVE Online missile damage application factor:
//
//	App = min(1, S/E, (S/E * Ve/Vt)^drf)
func ccpMissileApplication(targetSigM, targetSpeedMS, expRadiusM, expVelMS, drf float64) float64 {
	if expRadiusM <= 0 {
		expRadiusM = 140.0
	}
	if expVelMS <= 0 {
		expVelMS = 100.0
	}
	if drf <= 0 {
		drf = 0.682
	}
	sigRatio := math.Max(targetSigM, 15.0) / expRadiusM
	app := math.Min(1.0, sigRatio)
	if targetSpeedMS > 1.0 {
		velTerm := math.Pow(sigRatio*(expVelMS/targetSpeedMS), drf)
		if velTerm < app {
			app = velTerm
		}
	}
	return math.Max(0, math.Min(1.0, app))
}

func layerDamageTakenMult(layer DefenseLayerStats, incoming DamageProfile) float64 {
	emR := 1.0 - layer.Resists.EM/100.0
	thR := 1.0 - layer.Resists.Thermal/100.0
	kiR := 1.0 - layer.Resists.Kinetic/100.0
	exR := 1.0 - layer.Resists.Explosive/100.0
	mult := incoming.EM*emR + incoming.Thermal*thR + incoming.Kinetic*kiR + incoming.Explosive*exR
	if mult < 0.05 {
		mult = 0.05
	}
	return mult
}

// SimulateDuelTimeline runs a deterministic 1-second-resolution combat simulation (up to 180s)
// against a built-in opponent archetype.
func SimulateDuelTimeline(sim *FitSimulationResult, req DuelSimRequest) *DuelSimulationResult {
	return SimulateDuelTimelineWithEnemy(sim, nil, req)
}

// SimulateDuelTimelineWithEnemy runs a deterministic 1-second-resolution combat simulation (up to 180s).
// When enemySim is non-nil, both ships run full symmetric CCP Turret/Missile/Drone application,
// 3-layer Shield -> Armor -> Hull tanking, and capacitor dynamics (Fit-vs-Fit mode).
func SimulateDuelTimelineWithEnemy(sim *FitSimulationResult, enemySim *FitSimulationResult, req DuelSimRequest) *DuelSimulationResult {
	isFitVsFit := enemySim != nil
	var op DuelOpponentPreset
	if isFitVsFit {
		op = FitToDuelOpponent(enemySim)
	} else {
		op = LookupDuelOpponent(req.OpponentKey)
	}
	distKM := req.RangeKM
	if distKM <= 0 {
		distKM = op.OptimalKM
	}

	pilotMaxCap := math.Max(sim.Capacitor.CapacityGJ, 100)
	pilotCap := pilotMaxCap

	// Pilot applied DPS against opponent (respects Max Targeting Range + pilot's own fitted Webifier)
	pilotApplied := computeAppliedDPSAtRange(sim.Offense, sim.Targeting.MaxTargetingRangeKM, distKM, op.SpeedMS, op.SigRadiusM, false)

	// Pilot effective velocity & signature under Enemy Scram (MWD shutdown) and Enemy Web
	pilotSpeed := sim.Navigation.MaxVelocityMS
	pilotSig := sim.Navigation.SignatureRadiusM
	if pilotSig <= 0 {
		pilotSig = 125.0
	}
	if req.EnemyScram && sim.Navigation.HasActiveMWD {
		if sim.Navigation.ScrammedVelocityMS > 0 {
			pilotSpeed = sim.Navigation.ScrammedVelocityMS
		}
		if sim.Navigation.ScrammedSignatureM > 0 {
			pilotSig = sim.Navigation.ScrammedSignatureM
		}
	}
	if req.EnemyWeb {
		pilotSpeed *= 0.40
	}

	// Enemy applied DPS against pilot
	var enemyBaseApplied float64
	if isFitVsFit {
		// Symmetric CCP application: skip enemy fitted web if req.EnemyWeb already applied -60% speed (avoid double-web)
		enemyBaseApplied = computeAppliedDPSAtRange(enemySim.Offense, enemySim.Targeting.MaxTargetingRangeKM, distKM, pilotSpeed, pilotSig, req.EnemyWeb)
	} else {
		pilotAngular := pilotSpeed / math.Max(distKM*1000.0, 1000.0)
		enemyHitChance := ccpTurretHitChance(distKM, op.OptimalKM, op.FalloffKM, op.TrackingScore, pilotAngular, pilotSig)
		enemyBaseApplied = op.DPS * ccpTurretAvgDamageMult(enemyHitChance)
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
		sMult = layerDamageTakenMult(sim.Shield, op.DamageProfile)
		aMult = layerDamageTakenMult(sim.Armor, op.DamageProfile)
		hMult = layerDamageTakenMult(sim.Structure, op.DamageProfile)
		pilotMaxEHP = maxShield/sMult + maxArmor/aMult + maxStruct/hMult
		if pilotMaxEHP < 1000 {
			pilotMaxEHP = 1000
		}
	} else {
		pilotMaxEHP = math.Max(sim.TotalEHP, 1000)
		pilotLegacyHP = pilotMaxEHP
	}

	// Enemy HP state (3-layer symmetric when Fit-vs-Fit, single EHP pool for archetypes)
	enemyUse3Layer := isFitVsFit && (enemySim.Shield.RawHP+enemySim.Armor.RawHP+enemySim.Structure.RawHP > 0)
	var (
		eMaxShield, eShieldHP float64
		eMaxArmor, eArmorHP   float64
		eMaxStruct, eStructHP float64
		eSMult, eAMult, eHMult float64
		enemyMaxEHP           float64
		enemyLegacyHP         float64
		enemyMaxCap, enemyCap float64
	)
	if enemyUse3Layer {
		pilotDmg := DamageProfile{
			EM:        sim.Offense.DamageMix.EM / 100.0,
			Thermal:   sim.Offense.DamageMix.Thermal / 100.0,
			Kinetic:   sim.Offense.DamageMix.Kinetic / 100.0,
			Explosive: sim.Offense.DamageMix.Explosive / 100.0,
		}
		if pilotDmg.EM+pilotDmg.Thermal+pilotDmg.Kinetic+pilotDmg.Explosive <= 0.01 {
			pilotDmg = DamageProfile{EM: 0.25, Thermal: 0.25, Kinetic: 0.25, Explosive: 0.25}
		}
		eMaxShield, eShieldHP = enemySim.Shield.RawHP, enemySim.Shield.RawHP
		eMaxArmor, eArmorHP = enemySim.Armor.RawHP, enemySim.Armor.RawHP
		eMaxStruct, eStructHP = enemySim.Structure.RawHP, enemySim.Structure.RawHP
		eSMult = layerDamageTakenMult(enemySim.Shield, pilotDmg)
		eAMult = layerDamageTakenMult(enemySim.Armor, pilotDmg)
		eHMult = layerDamageTakenMult(enemySim.Structure, pilotDmg)
		enemyMaxEHP = eMaxShield/eSMult + eMaxArmor/eAMult + eMaxStruct/eHMult
		if enemyMaxEHP < 1000 {
			enemyMaxEHP = 1000
		}
		enemyMaxCap = math.Max(enemySim.Capacitor.CapacityGJ, 100)
		enemyCap = enemyMaxCap
	} else {
		enemyMaxEHP = math.Max(op.TotalEHP, 1000)
		enemyLegacyHP = enemyMaxEHP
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
	currentEnemyEHP := func() float64 {
		if !enemyUse3Layer {
			return math.Max(0, enemyLegacyHP)
		}
		return math.Max(0, eShieldHP/eSMult+eArmorHP/eAMult+eStructHP/eHMult)
	}
	isEnemyDead := func() bool {
		if !enemyUse3Layer {
			return enemyLegacyHP <= 0
		}
		return eStructHP <= 0
	}

	// Capacitor dynamics per second
	capDrain := sim.Capacitor.ActiveDrainGJs
	if req.EnemyNeut {
		neut := op.NeutGJs
		if neut <= 0 {
			neut = 16.0
		}
		capDrain += neut
	}
	capPeak := sim.Capacitor.PeakRechargeGJs

	var (
		ttkSec        int
		ttdSec        int
		capBurnoutSec int
		points        = make([]DuelTimelinePoint, 0, 95)
	)

	apply3LayerTick := func(
		incomingDPS float64,
		cappedOut bool,
		maxS, maxA float64,
		passivePeak, activeS, activeA float64,
		sM, aM, hM float64,
		sHP, aHP, hHP *float64,
	) {
		if maxS > 0 && *sHP > 0 {
			sf := math.Max(0.01, math.Min(1.0, *sHP/maxS))
			passiveRegen := 4.0 * passivePeak * math.Sqrt(sf) * (1.0 - math.Sqrt(sf))
			*sHP = math.Min(maxS, *sHP+passiveRegen)
		}
		if !cappedOut {
			if activeS > 0 && maxS > 0 {
				*sHP = math.Min(maxS, *sHP+activeS)
			}
			if activeA > 0 && maxA > 0 && *aHP < maxA {
				*aHP = math.Min(maxA, *aHP+activeA)
			}
		}
		remRaw := incomingDPS
		if *sHP > 0 && remRaw > 0 {
			dmg := remRaw * sM
			if dmg <= *sHP {
				*sHP -= dmg
				remRaw = 0
			} else {
				remRaw -= *sHP / sM
				*sHP = 0
			}
		}
		if *aHP > 0 && remRaw > 0 {
			dmg := remRaw * aM
			if dmg <= *aHP {
				*aHP -= dmg
				remRaw = 0
			} else {
				remRaw -= *aHP / aM
				*aHP = 0
			}
		}
		if remRaw > 0 {
			*hHP = math.Max(0, *hHP-remRaw*hM)
		}
	}

	maxSec := 180
	for t := 0; t <= maxSec; t++ {
		rampMult := 1.0
		if !isFitVsFit && op.Key == "abyssal_vedmak" {
			rampMult = math.Min(2.5, 1.0+float64(t)*0.02)
		}
		enemyCurDPS := enemyBaseApplied * rampMult

		pEHP := currentPilotEHP()
		eEHP := currentEnemyEHP()
		if t%2 == 0 || isPilotDead() || isEnemyDead() || t == maxSec {
			points = append(points, DuelTimelinePoint{
				Second:       t,
				PilotHP:      math.Round(pEHP),
				PilotHPPct:   math.Round(math.Max(0, pEHP/pilotMaxEHP*100)*10) / 10,
				PilotCapPct:  math.Round(math.Max(0, pilotCap/pilotMaxCap*100)*10) / 10,
				EnemyHP:      math.Round(eEHP),
				EnemyHPPct:   math.Round(math.Max(0, eEHP/enemyMaxEHP*100)*10) / 10,
				PilotApplied: math.Round(pilotApplied*10) / 10,
				EnemyApplied: math.Round(enemyCurDPS*10) / 10,
			})
		}

		if isEnemyDead() {
			ttkSec = t
			break
		}
		if isPilotDead() {
			ttdSec = t
			break
		}

		// Pilot capacitor tick
		capFrac := math.Max(0.01, math.Min(1.0, pilotCap/pilotMaxCap))
		capRegen := 4.0 * capPeak * math.Sqrt(capFrac) * (1.0 - math.Sqrt(capFrac))
		pilotCap = math.Min(pilotMaxCap, math.Max(0, pilotCap+capRegen-capDrain))
		cappedOut := pilotCap <= pilotMaxCap*0.04
		if cappedOut && capBurnoutSec == 0 && capDrain > 0 {
			capBurnoutSec = t
		}

		// Pilot HP tick
		if use3Layer {
			apply3LayerTick(enemyCurDPS, cappedOut, maxShield, maxArmor, sim.PassiveShieldPeakHPs, sim.ActiveShieldRepHPs, sim.ActiveArmorRepHPs, sMult, aMult, hMult, &shieldHP, &armorHP, &structHP)
		} else {
			activeTank := sim.SustainedTankEHPs
			if cappedOut {
				activeTank *= 0.15
			}
			pilotLegacyHP = math.Min(pilotMaxEHP, pilotLegacyHP+activeTank-enemyCurDPS)
		}

		// Enemy HP tick
		if enemyUse3Layer {
			eCapFrac := math.Max(0.01, math.Min(1.0, enemyCap/enemyMaxCap))
			eCapRegen := 4.0 * enemySim.Capacitor.PeakRechargeGJs * math.Sqrt(eCapFrac) * (1.0 - math.Sqrt(eCapFrac))
			enemyCap = math.Min(enemyMaxCap, math.Max(0, enemyCap+eCapRegen-enemySim.Capacitor.ActiveDrainGJs))
			eCappedOut := enemyCap <= enemyMaxCap*0.04
			apply3LayerTick(pilotApplied, eCappedOut, eMaxShield, eMaxArmor, enemySim.PassiveShieldPeakHPs, enemySim.ActiveShieldRepHPs, enemySim.ActiveArmorRepHPs, eSMult, eAMult, eHMult, &eShieldHP, &eArmorHP, &eStructHP)
		} else {
			enemyLegacyHP = math.Min(enemyMaxEHP, enemyLegacyHP+op.ActiveTankEHPs-pilotApplied)
		}
	}

	verdict := "STALEMATE"
	detail := "Neither ship broke the other's tank within 180 seconds. Adjust engagement distance, ammo, or overheat."
	finalPilotPct := math.Max(0, currentPilotEHP()/pilotMaxEHP*100)
	finalEnemyPct := math.Max(0, currentEnemyEHP()/enemyMaxEHP*100)
	switch {
	case ttkSec > 0 && (ttdSec == 0 || ttkSec < ttdSec):
		verdict = "VICTORY"
		detail = fmt.Sprintf("Target destroyed in %ds with %.0f%% EHP remaining.", ttkSec, finalPilotPct)
	case ttdSec > 0:
		verdict = "DEFEAT"
		detail = fmt.Sprintf("Your ship was destroyed at %ds (enemy left at %.0f%% HP). Increase tank or pull range.", ttdSec, finalEnemyPct)
	}

	dur := maxSec
	if len(points) > 0 {
		dur = points[len(points)-1].Second
	}

	res := &DuelSimulationResult{
		Opponent:        op,
		IsFitVsFit:      isFitVsFit,
		RangeKM:         distKM,
		Verdict:         verdict,
		VerdictDetail:   detail,
		TimeToKillSec:   ttkSec,
		TimeToDieSec:    ttdSec,
		CapBurnoutSec:   capBurnoutSec,
		PilotAppliedDPS: math.Round(pilotApplied*10) / 10,
		EnemyAppliedDPS: math.Round(enemyBaseApplied*10) / 10,
		DurationSec:     dur,
		Points:          points,
	}

	if req.IncludeSweep {
		res.Advisor = ComputeTacticalSweep(sim, enemySim, req)
	}
	return res
}

// ComputeTacticalSweep evaluates 10 engagement distances (2..46 km) to identify the optimal
// sweet-spot range band and danger zone for the Auto Tactical Advisor.
func ComputeTacticalSweep(pilotSim, enemySim *FitSimulationResult, baseReq DuelSimRequest) *TacticalAdvisorResult {
	ranges := []float64{2, 5, 8, 12, 16, 20, 25, 30, 38, 46}
	pts := make([]RangeSweepPoint, 0, len(ranges))

	var (
		bestPt      RangeSweepPoint
		hasBest     bool
		winRanges   []float64
		loseRanges  []float64
	)

	for _, r := range ranges {
		subReq := baseReq
		subReq.RangeKM = r
		subReq.IncludeSweep = false
		sub := SimulateDuelTimelineWithEnemy(pilotSim, enemySim, subReq)
		remPct := 0.0
		if len(sub.Points) > 0 {
			remPct = sub.Points[len(sub.Points)-1].PilotHPPct
		}
		pt := RangeSweepPoint{
			RangeKM:         r,
			Verdict:         sub.Verdict,
			TimeToKillSec:   sub.TimeToKillSec,
			TimeToDieSec:    sub.TimeToDieSec,
			PilotAppliedDPS: sub.PilotAppliedDPS,
			EnemyAppliedDPS: sub.EnemyAppliedDPS,
			RemainingHPPct:  remPct,
		}
		pts = append(pts, pt)

		if pt.Verdict == "VICTORY" {
			winRanges = append(winRanges, r)
		} else if pt.Verdict == "DEFEAT" {
			loseRanges = append(loseRanges, r)
		}

		// Rank best engagement range: VICTORY (highest remaining HP%, then fastest TTK) > STALEMATE (highest HP%) > DEFEAT (longest TTD)
		isBetter := false
		if !hasBest {
			isBetter = true
		} else {
			rank := func(v string) int {
				switch v {
				case "VICTORY":
					return 3
				case "STALEMATE":
					return 2
				default:
					return 1
				}
			}
			rNew, rOld := rank(pt.Verdict), rank(bestPt.Verdict)
			switch {
			case rNew > rOld:
				isBetter = true
			case rNew == rOld && pt.Verdict == "VICTORY":
				isBetter = pt.RemainingHPPct > bestPt.RemainingHPPct+1.0 || (math.Abs(pt.RemainingHPPct-bestPt.RemainingHPPct) <= 1.0 && pt.TimeToKillSec < bestPt.TimeToKillSec)
			case rNew == rOld && pt.Verdict == "STALEMATE":
				isBetter = pt.RemainingHPPct > bestPt.RemainingHPPct
			case rNew == rOld && pt.Verdict == "DEFEAT":
				isBetter = pt.TimeToDieSec > bestPt.TimeToDieSec
			}
		}
		if isBetter {
			bestPt = pt
			hasBest = true
		}
	}

	formatBand := func(vals []float64) string {
		if len(vals) == 0 {
			return "None"
		}
		if len(vals) == 1 {
			return fmt.Sprintf("%.0f km", vals[0])
		}
		return fmt.Sprintf("%.0f–%.0f km", vals[0], vals[len(vals)-1])
	}

	sweetLabel := formatBand(winRanges)
	dangerLabel := formatBand(loseRanges)

	var headline string
	switch bestPt.Verdict {
	case "VICTORY":
		if len(loseRanges) > 0 {
			headline = fmt.Sprintf("Optimal orbit: %.0f km (VICTORY in %ds, %.0f%% EHP left). Stay in %s and avoid danger zone %s.", bestPt.RangeKM, bestPt.TimeToKillSec, bestPt.RemainingHPPct, sweetLabel, dangerLabel)
		} else {
			headline = fmt.Sprintf("Dominant matchup across all ranges! Best performance at %.0f km (VICTORY in %ds, %.0f%% EHP left).", bestPt.RangeKM, bestPt.TimeToKillSec, bestPt.RemainingHPPct)
		}
	case "STALEMATE":
		headline = fmt.Sprintf("Best survival at %.0f km (STALEMATE, %.0f%% EHP left). Switch to higher-DPS ammo or overheat weapons to break enemy tank.", bestPt.RangeKM, bestPt.RemainingHPPct)
	default:
		headline = fmt.Sprintf("Unfavorable 1v1 at all tested ranges (longest survival %ds at %.0f km). Upgrade tank, pull longer range, or disengage.", bestPt.TimeToDieSec, bestPt.RangeKM)
	}

	return &TacticalAdvisorResult{
		BestRangeKM:    bestPt.RangeKM,
		BestVerdict:    bestPt.Verdict,
		BestTTKSec:     bestPt.TimeToKillSec,
		SweetSpotLabel: sweetLabel,
		DangerZone:     dangerLabel,
		Headline:       headline,
		Points:         pts,
	}
}

func computeAppliedDPSAtRange(off OffenseStats, maxTargetRangeKM, distKM, targetSpeedMS, targetSigM float64, skipWeb bool) float64 {
	// Official EVE Lock Range cutoff: cannot lock or fire weapons/drones beyond Max Targeting Range
	if maxTargetRangeKM > 0 && distKM > maxTargetRangeKM {
		return 0
	}

	// Apply fitted Stasis Webifier if target is within web optimal range (unless already applied via checkbox)
	effTargetSpeed := targetSpeedMS
	if !skipWeb && off.HasPilotWeb && off.PilotWebFactor > 0 {
		webRange := off.PilotWebRangeKM
		if webRange <= 0 {
			webRange = 10.0
		}
		if distKM <= webRange {
			effTargetSpeed *= (1.0 - off.PilotWebFactor)
		}
	}

	// 1. Turrets: official CCP hit-chance + wrecking shot average multiplier
	tDPS := 0.0
	if off.TurretDPS > 0 {
		opt := math.Max(off.OptimalRangeKM, 1.0)
		fall := math.Max(off.FalloffRangeKM, 0.5)
		ang := effTargetSpeed / math.Max(distKM*1000.0, 1000.0)
		hitChance := ccpTurretHitChance(distKM, opt, fall, off.TurretTracking, ang, targetSigM)
		tDPS = off.TurretDPS * ccpTurretAvgDamageMult(hitChance)
	}

	// 2. Missiles: actual flight range + official CCP explosion radius/velocity/DRF application
	mDPS := 0.0
	if off.MissileDPS > 0 {
		mRange := off.MissileRangeKM
		if mRange <= 0 {
			mRange = math.Max(off.OptimalRangeKM, 28.0)
		}
		if distKM <= mRange {
			mDPS = off.MissileDPS * ccpMissileApplication(targetSigM, effTargetSpeed, off.MissileExpRadiusM, off.MissileExpVelMS, off.MissileDRF)
		}
	}

	// 3. Drones: official Drone Control Range + close-orbit drone tracking against fast targets
	dDPS := 0.0
	if off.DroneDPS > 0 {
		dRange := off.DroneRangeKM
		if dRange <= 0 {
			dRange = 45.0
		}
		if distKM <= dRange {
			droneAng := effTargetSpeed / 1500.0
			droneHit := ccpTurretHitChance(1.5, 2.5, 2.5, 85.0, droneAng, targetSigM)
			dDPS = off.DroneDPS * ccpTurretAvgDamageMult(droneHit)
		}
	}

	return tDPS + mDPS + dDPS
}
