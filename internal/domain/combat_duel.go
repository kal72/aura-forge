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
	Fit         ShipFit `json:"fit"`
	OpponentKey string  `json:"opponent_key"`
	RangeKM     float64 `json:"range_km"`
	EnemyWeb    bool    `json:"enemy_web"`
	EnemyScram  bool    `json:"enemy_scram"`
	EnemyNeut   bool    `json:"enemy_neut"`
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
	Opponent        DuelOpponentPreset  `json:"opponent"`
	RangeKM         float64             `json:"range_km"`
	Verdict         string              `json:"verdict"` // VICTORY | DEFEAT | STALEMATE
	VerdictDetail   string              `json:"verdict_detail"`
	TimeToKillSec   int                 `json:"time_to_kill_sec"` // 0 if enemy survived
	TimeToDieSec    int                 `json:"time_to_die_sec"`  // 0 if pilot survived
	CapBurnoutSec   int                 `json:"cap_burnout_sec"`  // 0 if cap stayed alive
	PilotAppliedDPS float64             `json:"pilot_applied_dps"`
	EnemyAppliedDPS float64             `json:"enemy_applied_dps"`
	DurationSec     int                 `json:"duration_sec"`
	Points          []DuelTimelinePoint `json:"points"`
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
// using CCP turret hit-chance/tracking, missile explosion radius/velocity/DRF, MWD scram shutdown,
// and 3-layer (Shield -> Armor -> Hull) tanking against the opponent's specific DamageProfile.
func SimulateDuelTimeline(sim *FitSimulationResult, req DuelSimRequest) *DuelSimulationResult {
	op := LookupDuelOpponent(req.OpponentKey)
	distKM := req.RangeKM
	if distKM <= 0 {
		distKM = op.OptimalKM
	}

	pilotMaxCap := math.Max(sim.Capacitor.CapacityGJ, 100)
	pilotCap := pilotMaxCap
	enemyMaxHP := math.Max(op.TotalEHP, 1000)
	enemyHP := enemyMaxHP

	// Pilot applied DPS against opponent (uses pilot's own fitted Webifier, NOT req.EnemyWeb)
	pilotApplied := computeAppliedDPSAtRange(sim.Offense, distKM, op.SpeedMS, op.SigRadiusM)

	// Pilot effective velocity & signature under Enemy Scram (MWD shutdown) and Enemy Web
	pilotSpeed := sim.Navigation.MaxVelocityMS
	pilotSig := sim.Navigation.SignatureRadiusM
	if pilotSig <= 0 {
		pilotSig = 125.0
	}
	if req.EnemyScram && sim.Navigation.HasActiveMWD {
		// Warp Scrambler shuts down Microwarpdrive completely (restoring base speed and removing MWD sig bloom)
		if sim.Navigation.ScrammedVelocityMS > 0 {
			pilotSpeed = sim.Navigation.ScrammedVelocityMS
		}
		if sim.Navigation.ScrammedSignatureM > 0 {
			pilotSig = sim.Navigation.ScrammedSignatureM
		}
	}
	if req.EnemyWeb {
		// T2 Stasis Webifier (-60% velocity)
		pilotSpeed *= 0.40
	}

	// Enemy applied DPS against pilot using official CCP turret hit-chance & wrecking-shot multiplier
	pilotAngular := pilotSpeed / math.Max(distKM*1000.0, 1000.0)
	enemyHitChance := ccpTurretHitChance(distKM, op.OptimalKM, op.FalloffKM, op.TrackingScore, pilotAngular, pilotSig)
	enemyBaseApplied := op.DPS * ccpTurretAvgDamageMult(enemyHitChance)

	// Determine whether full 3-layer raw HP stats are available (vs synthetic single-pool test fixtures)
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

	maxSec := 180
	for t := 0; t <= maxSec; t++ {
		// Triglavian Entropic Disintegrator ramp (+2%/sec up to 2.5x)
		rampMult := 1.0
		if op.Key == "abyssal_vedmak" {
			rampMult = math.Min(2.5, 1.0+float64(t)*0.02)
		}
		enemyCurDPS := enemyBaseApplied * rampMult

		pEHP := currentPilotEHP()
		// Record every 2 seconds (plus t=0 and final tick) for crisp smooth chart curves
		if t%2 == 0 || isPilotDead() || enemyHP <= 0 || t == maxSec {
			points = append(points, DuelTimelinePoint{
				Second:       t,
				PilotHP:      math.Round(pEHP),
				PilotHPPct:   math.Round(math.Max(0, pEHP/pilotMaxEHP*100)*10) / 10,
				PilotCapPct:  math.Round(math.Max(0, pilotCap/pilotMaxCap*100)*10) / 10,
				EnemyHP:      math.Round(math.Max(0, enemyHP)),
				EnemyHPPct:   math.Round(math.Max(0, enemyHP/enemyMaxHP*100)*10) / 10,
				PilotApplied: math.Round(pilotApplied*10) / 10,
				EnemyApplied: math.Round(enemyCurDPS*10) / 10,
			})
		}

		if enemyHP <= 0 {
			ttkSec = t
			break
		}
		if isPilotDead() {
			ttdSec = t
			break
		}

		// Capacitor recharge parabola: R(x) = 4 * peak * sqrt(x) * (1 - sqrt(x))
		capFrac := math.Max(0.01, math.Min(1.0, pilotCap/pilotMaxCap))
		capRegen := 4.0 * capPeak * math.Sqrt(capFrac) * (1.0 - math.Sqrt(capFrac))
		pilotCap = math.Min(pilotMaxCap, math.Max(0, pilotCap+capRegen-capDrain))

		cappedOut := pilotCap <= pilotMaxCap*0.04
		if cappedOut && capBurnoutSec == 0 && capDrain > 0 {
			capBurnoutSec = t
		}

		// Apply 1 second of combat exchange
		if use3Layer {
			// 1. Passive shield regen parabola (always active while shield > 0)
			if maxShield > 0 && shieldHP > 0 {
				sf := math.Max(0.01, math.Min(1.0, shieldHP/maxShield))
				passiveRegen := 4.0 * sim.PassiveShieldPeakHPs * math.Sqrt(sf) * (1.0 - math.Sqrt(sf))
				shieldHP = math.Min(maxShield, shieldHP+passiveRegen)
			}
			// 2. Active Shield Boosters & Armor Repairers (only heal their own layer, shut off when capped out)
			if !cappedOut {
				if sim.ActiveShieldRepHPs > 0 && maxShield > 0 {
					shieldHP = math.Min(maxShield, shieldHP+sim.ActiveShieldRepHPs)
				}
				if sim.ActiveArmorRepHPs > 0 && maxArmor > 0 && armorHP < maxArmor {
					armorHP = math.Min(maxArmor, armorHP+sim.ActiveArmorRepHPs)
				}
			}
			// 3. Incoming raw DPS cascades strictly through Shield -> Armor -> Hull
			remRawDPS := enemyCurDPS
			if shieldHP > 0 && remRawDPS > 0 {
				dmgToShield := remRawDPS * sMult
				if dmgToShield <= shieldHP {
					shieldHP -= dmgToShield
					remRawDPS = 0
				} else {
					absorbedRaw := shieldHP / sMult
					shieldHP = 0
					remRawDPS -= absorbedRaw
				}
			}
			if armorHP > 0 && remRawDPS > 0 {
				dmgToArmor := remRawDPS * aMult
				if dmgToArmor <= armorHP {
					armorHP -= dmgToArmor
					remRawDPS = 0
				} else {
					absorbedRaw := armorHP / aMult
					armorHP = 0
					remRawDPS -= absorbedRaw
				}
			}
			if remRawDPS > 0 {
				structHP = math.Max(0, structHP-remRawDPS*hMult)
			}
		} else {
			activeTank := sim.SustainedTankEHPs
			if cappedOut {
				activeTank *= 0.15
			}
			pilotLegacyHP = math.Min(pilotMaxEHP, pilotLegacyHP+activeTank-enemyCurDPS)
		}

		enemyHP = math.Min(enemyMaxHP, enemyHP+op.ActiveTankEHPs-pilotApplied)
	}

	verdict := "STALEMATE"
	detail := "Neither ship broke the other's tank within 180 seconds. Adjust engagement distance, ammo, or overheat."
	finalPilotPct := math.Max(0, currentPilotEHP()/pilotMaxEHP*100)
	switch {
	case ttkSec > 0 && (ttdSec == 0 || ttkSec < ttdSec):
		verdict = "VICTORY"
		detail = fmt.Sprintf("Target destroyed in %ds with %.0f%% EHP remaining.", ttkSec, finalPilotPct)
	case ttdSec > 0:
		verdict = "DEFEAT"
		detail = fmt.Sprintf("Your ship was destroyed at %ds (enemy left at %.0f%% HP). Increase tank or pull range.", ttdSec, math.Max(0, enemyHP/enemyMaxHP*100))
	}

	dur := maxSec
	if len(points) > 0 {
		dur = points[len(points)-1].Second
	}

	return &DuelSimulationResult{
		Opponent:        op,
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
}

func computeAppliedDPSAtRange(off OffenseStats, distKM, targetSpeedMS, targetSigM float64) float64 {
	// Apply pilot's own fitted Stasis Webifier if enemy is within web optimal range
	effTargetSpeed := targetSpeedMS
	if off.HasPilotWeb && off.PilotWebFactor > 0 {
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
