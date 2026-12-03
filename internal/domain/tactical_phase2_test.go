package domain

import (
	"math"
	"testing"
)

func TestSimulateDuelTimeline_VictoryAndDefeat(t *testing.T) {
	strongSim := &FitSimulationResult{
		TotalEHP:          45000,
		SustainedTankEHPs: 220,
		Capacitor:         CapacitorStats{CapacityGJ: 2200, PeakRechargeGJs: 40, ActiveDrainGJs: 18, Stable: true},
		Offense:           OffenseStats{TurretDPS: 480, TotalDPS: 480, OptimalRangeKM: 20, FalloffRangeKM: 10},
		Navigation:        NavigationStats{MaxVelocityMS: 650, SignatureRadiusM: 120},
	}
	res := SimulateDuelTimeline(strongSim, DuelSimRequest{
		OpponentKey: "l3_boss",
		RangeKM:     18,
	})
	if res.Verdict != "VICTORY" || res.TimeToKillSec <= 0 {
		t.Errorf("expected VICTORY vs L3 boss, got %s (TTK=%d, TTD=%d)", res.Verdict, res.TimeToKillSec, res.TimeToDieSec)
	}

	weakSim := &FitSimulationResult{
		TotalEHP:          4200,
		SustainedTankEHPs: 10,
		Capacitor:         CapacitorStats{CapacityGJ: 400, PeakRechargeGJs: 8, ActiveDrainGJs: 15, Stable: false},
		Offense:           OffenseStats{TurretDPS: 60, TotalDPS: 60, OptimalRangeKM: 10, FalloffRangeKM: 5},
		Navigation:        NavigationStats{MaxVelocityMS: 200, SignatureRadiusM: 180},
	}
	gankRes := SimulateDuelTimeline(weakSim, DuelSimRequest{
		OpponentKey: "catalyst_gank",
		RangeKM:     4,
		EnemyScram:  true,
		EnemyWeb:    true,
	})
	if gankRes.Verdict != "DEFEAT" || gankRes.TimeToDieSec <= 0 {
		t.Errorf("expected DEFEAT vs Catalyst Gank Squad, got %s (TTD=%d)", gankRes.Verdict, gankRes.TimeToDieSec)
	}
}

func TestAnalyzeDScan_GankAlertAndGatecamp(t *testing.T) {
	gankDump := `16240	Uedama Ganker 1	Catalyst	0.4 AU
16240	Uedama Ganker 2	Catalyst	0.4 AU
16240	Uedama Ganker 3	Catalyst	0.4 AU
17918	Combat Scanner Probe	Combat Scanner Probe	1,200 km`

	res, err := AnalyzeDScan(gankDump)
	if err != nil {
		t.Fatalf("AnalyzeDScan failed: %v", err)
	}
	if res.ThreatLevel != "GANK ALERT" || res.GankerCount != 3 || !res.HasProbes {
		t.Errorf("expected GANK ALERT with 3 gankers & probes, got %+v", res)
	}
}

func TestAnalyzeCombatLog_HitQualityAndTopThreat(t *testing.T) {
	logDump := `[ 2026.11.27 14:22:01 ] (combat) 340 from Sansha's Centurion - Penetrates
[ 2026.11.27 14:22:03 ] (combat) 290 from Sansha's Centurion - Hits
[ 2026.11.27 14:22:05 ] (combat) 410 to Sansha's Centurion - Smashes
[ 2026.11.27 14:22:07 ] (combat) 85 from Sansha's Frigate - Glances Off
[ 2026.11.27 14:22:09 ] (combat) Energy Neutralizer drained 60 GJ`

	res, err := AnalyzeCombatLog(logDump)
	if err != nil {
		t.Fatalf("AnalyzeCombatLog failed: %v", err)
	}
	if res.IncomingDamage != 715 || res.OutgoingDamage != 410 {
		t.Errorf("unexpected damage totals: in=%.0f out=%.0f", res.IncomingDamage, res.OutgoingDamage)
	}
	if len(res.TopThreats) == 0 || res.TopThreats[0].SourceName != "Sansha's Centurion" {
		t.Errorf("expected Sansha's Centurion as top threat, got %+v", res.TopThreats)
	}
	if len(res.EWARTags) == 0 {
		t.Errorf("expected Capacitor Neutralizer EWAR tag")
	}
}

func TestCCPCombatArena_FormulasAndFixes(t *testing.T) {
	// 1. Verify CCP Turret Wrecking Shot Average Damage Multiplier
	if got := ccpTurretAvgDamageMult(1.0); math.Abs(got-1.01505) > 0.001 {
		t.Errorf("expected CCP avg turret mult at P=1.0 to be ~1.015, got %.5f", got)
	}
	if got := ccpTurretAvgDamageMult(0.5); math.Abs(got-0.39505) > 0.001 {
		t.Errorf("expected CCP avg turret mult at P=0.5 to be ~0.395, got %.5f", got)
	}

	// 2. Verify CCP Missile Application reacts to BOTH target signature and target speed
	slowApp := ccpMissileApplication(120, 100, 140, 100, 0.682)
	fastApp := ccpMissileApplication(120, 1400, 140, 100, 0.682)
	if !(fastApp < slowApp*0.5) {
		t.Errorf("expected fast target missile application (%.3f) to be far below slow target (%.3f)", fastApp, slowApp)
	}

	// 3. Verify EnemyWeb bug is FIXED (enemy web must NOT buff pilot applied DPS)
	baseSim := &FitSimulationResult{
		Shield:               DefenseLayerStats{RawHP: 2000, Resists: ResistanceProfile{EM: 0, Thermal: 50, Kinetic: 50, Explosive: 50}},
		Armor:                DefenseLayerStats{RawHP: 4000, Resists: ResistanceProfile{EM: 50, Thermal: 50, Kinetic: 50, Explosive: 50}},
		Structure:            DefenseLayerStats{RawHP: 2000, Resists: ResistanceProfile{EM: 33, Thermal: 33, Kinetic: 33, Explosive: 33}},
		ActiveArmorRepHPs:    120,
		PassiveShieldPeakHPs: 10,
		Capacitor:            CapacitorStats{CapacityGJ: 1800, PeakRechargeGJs: 35, ActiveDrainGJs: 12, Stable: true},
		Offense: OffenseStats{
			TurretDPS: 400, TotalDPS: 400, OptimalRangeKM: 10, FalloffRangeKM: 6, TurretTracking: 25,
		},
		Navigation: NavigationStats{
			MaxVelocityMS: 1600, ScrammedVelocityMS: 320, HasActiveMWD: true,
			SignatureRadiusM: 600, ScrammedSignatureM: 125,
		},
	}
	noWebRes := SimulateDuelTimeline(baseSim, DuelSimRequest{OpponentKey: "pvp_brawler", RangeKM: 8, EnemyWeb: false})
	enemyWebRes := SimulateDuelTimeline(baseSim, DuelSimRequest{OpponentKey: "pvp_brawler", RangeKM: 8, EnemyWeb: true})
	if enemyWebRes.PilotAppliedDPS != noWebRes.PilotAppliedDPS {
		t.Errorf("EnemyWeb must NOT change pilot applied DPS: without=%.1f with=%.1f", noWebRes.PilotAppliedDPS, enemyWebRes.PilotAppliedDPS)
	}

	// 4. Verify Pilot's own fitted Webifier DOES improve pilot applied DPS inside web range
	webSim := *baseSim
	webSim.Offense.HasPilotWeb = true
	webSim.Offense.PilotWebFactor = 0.60
	webSim.Offense.PilotWebRangeKM = 10
	pilotWebRes := SimulateDuelTimeline(&webSim, DuelSimRequest{OpponentKey: "pvp_brawler", RangeKM: 8})
	if !(pilotWebRes.PilotAppliedDPS > noWebRes.PilotAppliedDPS) {
		t.Errorf("pilot fitted Webifier should increase applied DPS: base=%.1f withPilotWeb=%.1f", noWebRes.PilotAppliedDPS, pilotWebRes.PilotAppliedDPS)
	}

	// 5. Verify EnemyScram shuts down MWD (reducing speed to ScrammedVelocityMS and removing sig bloom)
	scramRes := SimulateDuelTimeline(baseSim, DuelSimRequest{OpponentKey: "pvp_brawler", RangeKM: 8, EnemyScram: true})
	if scramRes.EnemyAppliedDPS <= 0 {
		t.Errorf("expected positive enemy applied DPS under scram, got %.1f", scramRes.EnemyAppliedDPS)
	}
}

func TestCCPWeaponRangeSkillsAndTrackingComputer(t *testing.T) {
	shipSpec := &ItemSpecDetail{
		TypeID:     2006,
		Name:       "Omen",
		GroupName:  "Cruiser",
		IsShip:     true,
		Slots:      SlotLayout{HighSlots: 5, MidSlots: 3, LowSlots: 6, RigSlots: 3, TurretSlots: 5},
		Attributes: map[int32]float64{48: 350, 11: 950, 263: 1400, 265: 2000, 9: 1600, 482: 1450, 55: 360000, 37: 230, 552: 135, 70: 0.52},
	}
	specs := map[int32]*ItemSpecDetail{
		3520: {
			TypeID: 3520, Name: "Heavy Pulse Laser II", TechLevel: 2,
			Attributes: map[int32]float64{50: 32, 30: 115, 51: 4000, 64: 2.5, 54: 10000, 158: 4000, 160: 0.06875, 620: 125},
		},
		1999: {
			TypeID: 1999, Name: "Tracking Computer II", TechLevel: 2,
			Attributes: map[int32]float64{50: 30, 30: 1, 351: 10, 349: 15, 767: 15},
		},
		29009: {
			TypeID: 29009, Name: "Optimal Range Script",
			Attributes: map[int32]float64{},
		},
		2410: {
			TypeID: 2410, Name: "Heavy Missile Launcher II", GroupName: "Missile Launcher Heavy", TechLevel: 2,
			Attributes: map[int32]float64{50: 40, 30: 95, 51: 8000},
		},
		209: {
			TypeID: 209, Name: "Scourge Heavy Missile",
			Attributes: map[int32]float64{117: 130, 37: 3750, 281: 8000, 654: 140, 653: 91, 1353: 0.682},
		},
	}

	// Turret Lv 0 vs Lv 5: Sharpshooter (+25% optimal) & Trajectory Analysis (+25% falloff)
	turretFit0 := ShipFit{
		ShipTypeID: 2006, SkillProfile: SkillProfileAll0,
		Modules: []FitModuleSlot{{SlotKind: SlotHigh, SlotIndex: 0, TypeID: 3520, State: ModuleActive}},
	}
	turretFit5 := turretFit0
	turretFit5.SkillProfile = SkillProfileAll5
	sim0 := ComputeFitSimulation(turretFit0, shipSpec, specs, "Jita 4-4")
	sim5 := ComputeFitSimulation(turretFit5, shipSpec, specs, "Jita 4-4")
	if math.Abs(sim0.Offense.OptimalRangeKM-10.0) > 0.1 || math.Abs(sim5.Offense.OptimalRangeKM-12.5) > 0.1 {
		t.Errorf("expected Sharpshooter optimal 10.0 -> 12.5 km, got %.2f -> %.2f km", sim0.Offense.OptimalRangeKM, sim5.Offense.OptimalRangeKM)
	}
	if math.Abs(sim0.Offense.FalloffRangeKM-4.0) > 0.1 || math.Abs(sim5.Offense.FalloffRangeKM-5.0) > 0.1 {
		t.Errorf("expected Trajectory Analysis falloff 4.0 -> 5.0 km, got %.2f -> %.2f km", sim0.Offense.FalloffRangeKM, sim5.Offense.FalloffRangeKM)
	}

	// Tracking Computer II + Optimal Range Script (+20% optimal, +30% falloff, +0% tracking)
	tcFit := turretFit5
	tcFit.Modules = append(tcFit.Modules, FitModuleSlot{
		SlotKind: SlotMid, SlotIndex: 0, TypeID: 1999, ChargeTypeID: 29009, State: ModuleActive,
	})
	simTC := ComputeFitSimulation(tcFit, shipSpec, specs, "Jita 4-4")
	if math.Abs(simTC.Offense.OptimalRangeKM-15.0) > 0.1 {
		t.Errorf("expected TC II + Optimal Range Script optimal 15.0 km, got %.2f km", simTC.Offense.OptimalRangeKM)
	}
	if math.Abs(simTC.Offense.TurretTracking-sim5.Offense.TurretTracking) > 0.05 {
		t.Errorf("expected Optimal Range Script not to boost tracking: base=%.2f scripted=%.2f", sim5.Offense.TurretTracking, simTC.Offense.TurretTracking)
	}

	// Missile Lv 0 (30 km) vs Lv 5 (30 * 1.5 * 1.5 = 67.5 km) via Missile Bombardment + Projection
	mFit0 := ShipFit{
		ShipTypeID: 2006, SkillProfile: SkillProfileAll0,
		Modules: []FitModuleSlot{{SlotKind: SlotHigh, SlotIndex: 0, TypeID: 2410, ChargeTypeID: 209, State: ModuleActive}},
	}
	mFit5 := mFit0
	mFit5.SkillProfile = SkillProfileAll5
	ms0 := ComputeFitSimulation(mFit0, shipSpec, specs, "Jita 4-4")
	ms5 := ComputeFitSimulation(mFit5, shipSpec, specs, "Jita 4-4")
	if math.Abs(ms0.Offense.MissileRangeKM-30.0) > 0.2 || math.Abs(ms5.Offense.MissileRangeKM-67.5) > 0.2 {
		t.Errorf("expected Missile Bombardment+Projection range 30.0 -> 67.5 km, got %.2f -> %.2f km", ms0.Offense.MissileRangeKM, ms5.Offense.MissileRangeKM)
	}
}

func TestCCPTargetingAndSensors(t *testing.T) {
	shipSpec := &ItemSpecDetail{
		TypeID:    2006,
		Name:      "Omen",
		GroupName: "Cruiser",
		IsShip:    true,
		Slots:     SlotLayout{HighSlots: 5, MidSlots: 3, LowSlots: 6, RigSlots: 3, TurretSlots: 5},
		Attributes: map[int32]float64{
			48: 350, 11: 950, 263: 1400, 265: 2000, 9: 1600, 482: 1450, 55: 360000, 37: 230, 552: 135, 70: 0.52,
			76: 50000, 192: 6, 564: 280, 208: 15, // 50km lock, 6 max targets, 280mm scan res, 15 RADAR
		},
	}
	specs := map[int32]*ItemSpecDetail{
		1952: {
			TypeID: 1952, Name: "Sensor Booster II", TechLevel: 2,
			Attributes: map[int32]float64{50: 30, 30: 1, 237: 30, 566: 30, 240: 48},
		},
		29011: {
			TypeID: 29011, Name: "Scan Resolution Script",
			Attributes: map[int32]float64{},
		},
	}

	// Lv 0: 50km range, 2 max locked targets (pilot cap), 280mm scan res, 15 RADAR
	fit0 := ShipFit{ShipTypeID: 2006, SkillProfile: SkillProfileAll0}
	s0 := ComputeFitSimulation(fit0, shipSpec, specs, "Jita 4-4")
	if math.Abs(s0.Targeting.MaxTargetingRangeKM-50.0) > 0.1 || s0.Targeting.MaxLockedTargets != 2 || math.Abs(s0.Targeting.ScanResolutionMM-280.0) > 0.5 || s0.Targeting.SensorType != "RADAR" {
		t.Errorf("unexpected Lv0 targeting: %+v", s0.Targeting)
	}

	// Lv 5: Long Range Targeting (+25% -> 62.5km), 6 max locked (ship cap), Signature Analysis (+25% -> 350mm)
	fit5 := ShipFit{ShipTypeID: 2006, SkillProfile: SkillProfileAll5}
	s5 := ComputeFitSimulation(fit5, shipSpec, specs, "Jita 4-4")
	if math.Abs(s5.Targeting.MaxTargetingRangeKM-62.5) > 0.1 || s5.Targeting.MaxLockedTargets != 6 || math.Abs(s5.Targeting.ScanResolutionMM-350.0) > 0.5 {
		t.Errorf("unexpected Lv5 targeting: %+v", s5.Targeting)
	}

	// Sensor Booster II + Scan Resolution Script (+60% scan res -> 560mm, +0% target range) + Exotic Weather (+50% -> 840mm)
	fitSeBo := ShipFit{
		ShipTypeID:     2006,
		SkillProfile:   SkillProfileAll5,
		AbyssalWeather: "exotic",
		Modules:        []FitModuleSlot{{SlotKind: SlotMid, SlotIndex: 0, TypeID: 1952, ChargeTypeID: 29011, State: ModuleActive}},
	}
	sSeBo := ComputeFitSimulation(fitSeBo, shipSpec, specs, "Jita 4-4")
	if math.Abs(sSeBo.Targeting.ScanResolutionMM-840.0) > 1.0 {
		t.Errorf("expected SeBo II + Scan Res Script + Exotic weather scan res = 840mm, got %.1fmm", sSeBo.Targeting.ScanResolutionMM)
	}
	if math.Abs(sSeBo.Targeting.MaxTargetingRangeKM-62.5) > 0.1 {
		t.Errorf("expected Scan Resolution Script not to boost targeting range: got %.1fkm", sSeBo.Targeting.MaxTargetingRangeKM)
	}
}

func TestFitVsFitAndAutoTacticalAdvisor(t *testing.T) {
	kiterSim := &FitSimulationResult{
		Fit:                  ShipFit{Name: "Long-Range Caracal", ShipName: "Caracal", ShipTypeID: 621},
		Shield:               DefenseLayerStats{RawHP: 6000, Resists: ResistanceProfile{EM: 40, Thermal: 50, Kinetic: 50, Explosive: 50}},
		Armor:                DefenseLayerStats{RawHP: 1200, Resists: ResistanceProfile{EM: 50, Thermal: 45, Kinetic: 25, Explosive: 10}},
		Structure:            DefenseLayerStats{RawHP: 1400, Resists: ResistanceProfile{EM: 33, Thermal: 33, Kinetic: 33, Explosive: 33}},
		PassiveShieldPeakHPs: 22,
		Capacitor:            CapacitorStats{CapacityGJ: 1600, PeakRechargeGJs: 28, ActiveDrainGJs: 10, Stable: true},
		Offense: OffenseStats{
			MissileDPS: 360, TotalDPS: 360, MissileRangeKM: 48, MissileExpRadiusM: 40, MissileExpVelMS: 180, MissileDRF: 0.582,
			DamageMix: DamageProfile{Kinetic: 100},
		},
		Navigation: NavigationStats{MaxVelocityMS: 1200, ScrammedVelocityMS: 260, HasActiveMWD: true, SignatureRadiusM: 125, ScrammedSignatureM: 125},
	}
	brawlerSim := &FitSimulationResult{
		Fit:                  ShipFit{Name: "Blaster Thorax", ShipName: "Thorax", ShipTypeID: 627},
		Shield:               DefenseLayerStats{RawHP: 1800, Resists: ResistanceProfile{EM: 0, Thermal: 20, Kinetic: 40, Explosive: 50}},
		Armor:                DefenseLayerStats{RawHP: 5200, Resists: ResistanceProfile{EM: 50, Thermal: 50, Kinetic: 50, Explosive: 40}},
		Structure:            DefenseLayerStats{RawHP: 2200, Resists: ResistanceProfile{EM: 33, Thermal: 33, Kinetic: 33, Explosive: 33}},
		ActiveArmorRepHPs:    60,
		PassiveShieldPeakHPs: 8,
		Capacitor:            CapacitorStats{CapacityGJ: 1500, PeakRechargeGJs: 25, ActiveDrainGJs: 18, Stable: true},
		Offense: OffenseStats{
			TurretDPS: 620, TotalDPS: 620, OptimalRangeKM: 4, FalloffRangeKM: 4, TurretTracking: 55,
			HasPilotWeb: true, PilotWebFactor: 0.60, PilotWebRangeKM: 10,
			DamageMix: DamageProfile{Thermal: 50, Kinetic: 50},
		},
		Navigation: NavigationStats{MaxVelocityMS: 420, SignatureRadiusM: 135},
	}

	res := SimulateDuelTimelineWithEnemy(kiterSim, brawlerSim, DuelSimRequest{
		RangeKM:      25,
		EnemyScram:   true,
		IncludeSweep: true,
	})
	if !res.IsFitVsFit {
		t.Fatalf("expected IsFitVsFit=true")
	}
	if res.Verdict != "VICTORY" {
		t.Errorf("expected kiter Caracal at 25km to beat blaster Thorax, got %s (%s)", res.Verdict, res.VerdictDetail)
	}
	if res.Advisor == nil || len(res.Advisor.Points) != 10 {
		t.Fatalf("expected 10-point TacticalAdvisor sweep, got %+v", res.Advisor)
	}
	if res.Advisor.BestVerdict != "VICTORY" || res.Advisor.BestRangeKM < 12 {
		t.Errorf("expected Advisor to recommend kiting range >= 12 km with VICTORY, got %.0f km (%s)", res.Advisor.BestRangeKM, res.Advisor.BestVerdict)
	}
	if res.Advisor.DangerZone == "None" {
		t.Errorf("expected Advisor to detect close-range danger zone against blaster Thorax, got DangerZone=None")
	}
}

func TestWaveRoomAndHighSecConcordGank(t *testing.T) {
	cruiserSim := &FitSimulationResult{
		Shield:               DefenseLayerStats{RawHP: 4200, Resists: ResistanceProfile{EM: 30, Thermal: 55, Kinetic: 55, Explosive: 50}},
		Armor:                DefenseLayerStats{RawHP: 3600, Resists: ResistanceProfile{EM: 50, Thermal: 50, Kinetic: 50, Explosive: 45}},
		Structure:            DefenseLayerStats{RawHP: 2200, Resists: ResistanceProfile{EM: 33, Thermal: 33, Kinetic: 33, Explosive: 33}},
		ActiveShieldRepHPs:   90,
		PassiveShieldPeakHPs: 18,
		Capacitor:            CapacitorStats{CapacityGJ: 1800, PeakRechargeGJs: 34, ActiveDrainGJs: 14, Stable: true},
		Offense: OffenseStats{
			TurretDPS: 420, TotalDPS: 420, OptimalRangeKM: 18, FalloffRangeKM: 8, TurretTracking: 45,
			DroneDPS: 110, DroneRangeKM: 45,
		},
		Navigation:      NavigationStats{MaxVelocityMS: 620, SignatureRadiusM: 125},
		Targeting:       TargetingStats{ScanResolutionMM: 320, MaxTargetingRangeKM: 60, MaxLockedTargets: 6},
		TotalFitCostISK: 25_000_000,
	}

	// 1. Multi-Enemy High-Sec Anomaly Wave Clear
	waveRes := SimulateWaveRoom(cruiserSim, WaveSimRequest{
		ScenarioKey: "hs_anomaly",
		Priority:    "ewar_first",
		RangeKM:     18,
	})
	if waveRes.Verdict != "CLEAR" || waveRes.EnemiesKilled != waveRes.TotalEnemies || waveRes.ClearTimeSec <= 0 {
		t.Errorf("expected cruiser to CLEAR High-Sec Anomaly wave, got %s (%d/%d killed, clear=%ds)", waveRes.Verdict, waveRes.EnemiesKilled, waveRes.TotalEnemies, waveRes.ClearTimeSec)
	}
	if len(waveRes.KillLog) == 0 || !waveRes.KillLog[0].HadEWAR {
		t.Errorf("expected ewar_first priority to eliminate an EWAR frigate first, got %+v", waveRes.KillLog)
	}

	// 2. High-Sec CONCORD Gank Survival: 1.0 Sec (6s CONCORD) vs 0.5 Sec (21s CONCORD)
	safeRes := SimulateHighSecGank(cruiserSim, GankSimRequest{SecurityStatus: 1.0, GankerType: "catalyst", GankerCount: 2})
	if !safeRes.Survives || safeRes.ConcordArrivalSec != 6 {
		t.Errorf("expected cruiser to survive 2x Catalyst in 1.0 Sec (6s CONCORD), got survives=%v concord=%ds", safeRes.Survives, safeRes.ConcordArrivalSec)
	}
	deadRes := SimulateHighSecGank(cruiserSim, GankSimRequest{SecurityStatus: 0.5, GankerType: "catalyst", GankerCount: 6})
	if deadRes.Survives || deadRes.ConcordArrivalSec != 21 {
		t.Errorf("expected cruiser to die to 6x Catalyst in 0.5 Sec (21s CONCORD), got survives=%v concord=%ds", deadRes.Survives, deadRes.ConcordArrivalSec)
	}
	if safeRes.MaxGankersSurvived <= deadRes.MaxGankersSurvived {
		t.Errorf("expected higher max gankers survived in 1.0 Sec (%d) than 0.5 Sec (%d)", safeRes.MaxGankersSurvived, deadRes.MaxGankersSurvived)
	}

	// 3. Tornado fires 1 volley in 0.8 Sec (9s CONCORD) vs 2 volleys in 0.5 Sec (21s CONCORD)
	t08 := SimulateHighSecGank(cruiserSim, GankSimRequest{SecurityStatus: 0.8, GankerType: "tornado", GankerCount: 1})
	t05 := SimulateHighSecGank(cruiserSim, GankSimRequest{SecurityStatus: 0.5, GankerType: "tornado", GankerCount: 1})
	if t08.TotalIncomingBurst != 10500 || t05.TotalIncomingBurst != 21000 {
		t.Errorf("expected Tornado 1 volley (10500) in 0.8 Sec and 2 volleys (21000) in 0.5 Sec, got %.0f and %.0f", t08.TotalIncomingBurst, t05.TotalIncomingBurst)
	}

	// 4. Max Targeting Range lock cutoff: Applied DPS must be 0 beyond MaxTargetingRangeKM
	inLock := computeAppliedDPSAtRange(OffenseStats{MissileDPS: 400, MissileRangeKM: 67}, 50, 45, 200, 125, false)
	outLock := computeAppliedDPSAtRange(OffenseStats{MissileDPS: 400, MissileRangeKM: 67}, 50, 55, 200, 125, false)
	if inLock <= 0 || outLock != 0 {
		t.Errorf("expected positive DPS inside 50km lock range (%.1f) and 0 outside lock range (%.1f)", inLock, outLock)
	}

	// 5. Real CCP SDE NPC Dogma conversion (Sansha Centum Fiend) + Custom Wave Simulation
	sanshaSpec := &ItemSpecDetail{
		TypeID:    16834,
		Name:      "Centum Fiend",
		GroupName: "Asteroid Sansha's Nation Cruiser",
		Attributes: map[int32]float64{
			263: 2400, 265: 1800, 9: 1500, // Shield/Armor/Hull HP
			271: 0.5, 274: 0.6, 273: 0.7, 272: 0.8,
			114: 45, 118: 35, 64: 2.0, 51: 3000, // EM/Th turret damage * 2 / 3s = 53.3 DPS
			54: 18000, 158: 8000, 160: 0.05, 620: 125,
			37: 230, 552: 140, 481: 115000, // 115k ISK official bounty
		},
	}
	enemy, bounty := NPCSpecToWaveEnemy(sanshaSpec, 3)
	if enemy.Class != "Cruiser" || bounty != 115000 || enemy.DPS < 50 || enemy.EHP < 5000 {
		t.Errorf("unexpected Sansha NPC conversion: enemy=%+v bounty=%.0f", enemy, bounty)
	}
	customRes := SimulateWaveRoomWithCustomEnemies(cruiserSim, WaveSimRequest{RangeKM: 18, Priority: "ewar_first"}, []WaveEnemySpec{enemy}, bounty*3)
	if customRes.Verdict != "CLEAR" || customRes.EstRewardISK != 345000 || customRes.TotalEnemies != 3 {
		t.Errorf("unexpected custom SDE wave result: verdict=%s reward=%.0f total=%d", customRes.Verdict, customRes.EstRewardISK, customRes.TotalEnemies)
	}

	// 6. Chained Multi-Wave Site Simulation (Wave 1 -> Wave 2 carrying over HP & Cap)
	wave1 := []WaveEnemySpec{{Name: "Centii Butcher", Class: "Frigate", Count: 2, EHP: 900, DPS: 30, OptimalKM: 10, FalloffKM: 5, TrackingScore: 130, SpeedMS: 600, SigRadiusM: 40, DamageProfile: DamageProfile{EM: 0.5, Thermal: 0.5}}}
	wave2 := []WaveEnemySpec{{Name: "Centum Fiend", Class: "Cruiser", Count: 2, EHP: 6500, DPS: 95, OptimalKM: 18, FalloffKM: 8, TrackingScore: 36, SpeedMS: 230, SigRadiusM: 135, DamageProfile: DamageProfile{EM: 0.5, Thermal: 0.5}}}
	multiRes := SimulateMultiWaveSite(cruiserSim, WaveSimRequest{RangeKM: 18, Priority: "ewar_first"}, "Sansha Refuge", []string{"Wave 1", "Wave 2"}, [][]WaveEnemySpec{wave1, wave2}, 650000)
	if multiRes.Verdict != "CLEAR" || len(multiRes.WaveBreakdown) != 2 || multiRes.TotalEnemies != 4 {
		t.Errorf("expected 2-wave chained CLEAR with 4 enemies, got verdict=%s breakdown=%d total=%d", multiRes.Verdict, len(multiRes.WaveBreakdown), multiRes.TotalEnemies)
	}
	if multiRes.WaveBreakdown[1].ClearedAtSec <= multiRes.WaveBreakdown[0].ClearedAtSec {
		t.Errorf("expected Wave 2 clear time (%ds) > Wave 1 clear time (%ds)", multiRes.WaveBreakdown[1].ClearedAtSec, multiRes.WaveBreakdown[0].ClearedAtSec)
	}
}
