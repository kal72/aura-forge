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

// WaveSimRequest configures a multi-enemy PvE/Abyssal wave simulation.
type WaveSimRequest struct {
	Fit         ShipFit `json:"fit"`
	ScenarioKey string  `json:"scenario_key"`
	Priority    string  `json:"priority"` // ewar_first | smallest_first | boss_first
	RangeKM     float64 `json:"range_km"`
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
	EstRewardISK    float64             `json:"est_reward_isk"`
	FitCostISK      float64             `json:"fit_cost_isk"`
	RiskRewardNote  string              `json:"risk_reward_note"`
	KillLog         []WaveKillEntry     `json:"kill_log"`
	Points          []WaveTimelinePoint `json:"points"`
}

type liveWaveEnemy struct {
	spec           WaveEnemySpec
	label          string
	hp             float64
	alive          bool
	destroyedAtSec int
}

// SimulateWaveRoom runs a deterministic 1-second multi-enemy PvE/Abyssal wave simulation (up to 300s).
func SimulateWaveRoom(sim *FitSimulationResult, req WaveSimRequest) *WaveSimulationResult {
	sc := LookupWaveScenario(req.ScenarioKey)
	distKM := req.RangeKM
	if distKM <= 0 {
		distKM = sc.DefaultRange
	}
	priority := strings.ToLower(strings.TrimSpace(req.Priority))
	if priority != "smallest_first" && priority != "boss_first" {
		priority = "ewar_first"
	}

	// Expand enemy counts into individual ships
	enemies := make([]*liveWaveEnemy, 0, 12)
	for _, sp := range sc.Enemies {
		for i := 1; i <= sp.Count; i++ {
			lbl := sp.Name
			if sp.Count > 1 {
				lbl = fmt.Sprintf("%s #%d", sp.Name, i)
			}
			enemies = append(enemies, &liveWaveEnemy{
				spec:  sp,
				label: lbl,
				hp:    sp.EHP,
				alive: true,
			})
		}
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

	pickTarget := func() *liveWaveEnemy {
		var best *liveWaveEnemy
		for _, e := range enemies {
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

	// Pilot 3-layer HP state (using average damage profile of the wave)
	use3Layer := sim.Shield.RawHP+sim.Armor.RawHP+sim.Structure.RawHP > 0
	var avgDmg DamageProfile
	var totalDPSWeight float64
	for _, e := range enemies {
		w := math.Max(e.spec.DPS, 1)
		avgDmg.EM += e.spec.DamageProfile.EM * w
		avgDmg.Thermal += e.spec.DamageProfile.Thermal * w
		avgDmg.Kinetic += e.spec.DamageProfile.Kinetic * w
		avgDmg.Explosive += e.spec.DamageProfile.Explosive * w
		totalDPSWeight += w
	}
	if totalDPSWeight > 0 {
		avgDmg.EM /= totalDPSWeight
		avgDmg.Thermal /= totalDPSWeight
		avgDmg.Kinetic /= totalDPSWeight
		avgDmg.Explosive /= totalDPSWeight
	} else {
		avgDmg = DamageProfile{EM: 0.25, Thermal: 0.25, Kinetic: 0.25, Explosive: 0.25}
	}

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
		killLog         = make([]WaveKillEntry, 0, len(enemies))
		points          = make([]WaveTimelinePoint, 0, 110)
	)

	// Target lock switch time based on Scan Resolution (faster scan res = shorter switch)
	switchDelay := 2
	if sim.Targeting.ScanResolutionMM >= 450 {
		switchDelay = 1
	} else if sim.Targeting.ScanResolutionMM > 0 && sim.Targeting.ScanResolutionMM < 180 {
		switchDelay = 3
	}

	maxSec := 300
	var currentTarget *liveWaveEnemy
	for t := 0; t <= maxSec; t++ {
		aliveCount := 0
		anyWeb := false
		anyScram := false
		totalNeut := 0.0
		for _, e := range enemies {
			if !e.alive {
				continue
			}
			aliveCount++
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

		// Compute pilot effective speed & signature under surviving enemy EWAR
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

		// Sum incoming DPS from all surviving enemies using CCP turret hit-chance
		incomingDPS := 0.0
		for _, e := range enemies {
			if !e.alive {
				continue
			}
			eDist := math.Min(distKM, e.spec.OptimalKM) // NPCs burn toward their optimal
			if e.spec.Class == "Battleship" || e.spec.Class == "Battlecruiser" {
				eDist = distKM
			}
			ang := pilotSpeed / math.Max(eDist*1000.0, 1000.0)
			hitP := ccpTurretHitChance(eDist, e.spec.OptimalKM, e.spec.FalloffKM, e.spec.TrackingScore, ang, pilotSig)
			ramp := 1.0
			if e.spec.IsTrigRamp {
				ramp = math.Min(2.5, 1.0+float64(t)*0.02)
			}
			incomingDPS += e.spec.DPS * ccpTurretAvgDamageMult(hitP) * ramp
		}
		if incomingDPS > peakIncomingDPS {
			peakIncomingDPS = incomingDPS
		}

		pEHP := currentPilotEHP()
		if t%3 == 0 || aliveCount == 0 || isPilotDead() || t == maxSec {
			points = append(points, WaveTimelinePoint{
				Second:       t,
				PilotHPPct:   math.Round(math.Max(0, pEHP/pilotMaxEHP*100)*10) / 10,
				PilotCapPct:  math.Round(math.Max(0, pilotCap/pilotMaxCap*100)*10) / 10,
				EnemiesAlive: aliveCount,
				IncomingDPS:  math.Round(incomingDPS*10) / 10,
			})
		}

		if aliveCount == 0 {
			clearSec = t
			break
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

		// Pilot offense tick against priority target
		if currentTarget == nil || !currentTarget.alive {
			currentTarget = pickTarget()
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
					tDist = 10 // Tackler frigates close to web/scram range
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
	detail := fmt.Sprintf("Cleared %d/%d enemies in 300s (%.0f%% EHP left). Increase DPS or switch ammo for faster room clears.", len(killLog), len(enemies), remPct)
	switch {
	case clearSec > 0:
		verdict = "CLEAR"
		detail = fmt.Sprintf("Wave cleared in %ds with %.0f%% EHP remaining (peak incoming %.0f DPS).", clearSec, remPct, peakIncomingDPS)
	case ttdSec > 0:
		verdict = "DESTROYED"
		detail = fmt.Sprintf("Ship destroyed at %ds (%d/%d enemies killed, peak incoming %.0f DPS). Try 'Kill EWAR First' or upgrade tank.", ttdSec, len(killLog), len(enemies), peakIncomingDPS)
	}

	riskNote := "Configure Jita pricing to compare fit cost vs room reward."
	if sim.TotalFitCostISK > 0 && sc.EstRewardISK > 0 {
		roomsToPay := math.Ceil(sim.TotalFitCostISK / sc.EstRewardISK)
		if verdict == "CLEAR" {
			riskNote = fmt.Sprintf("Safe ISK Loop: Fit costs %.1fM ISK vs ~%.1fM ISK/room (~%.0f rooms to pay off hull + fit).", sim.TotalFitCostISK/1e6, sc.EstRewardISK/1e6, roomsToPay)
		} else {
			riskNote = fmt.Sprintf("ISK Loss Warning: Risking %.1fM ISK fit for ~%.1fM ISK reward! Do not fly this room until tank survives.", sim.TotalFitCostISK/1e6, sc.EstRewardISK/1e6)
		}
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
		TotalEnemies:    len(enemies),
		EnemiesKilled:   len(killLog),
		EstRewardISK:    sc.EstRewardISK,
		FitCostISK:      sim.TotalFitCostISK,
		RiskRewardNote:  riskNote,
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
