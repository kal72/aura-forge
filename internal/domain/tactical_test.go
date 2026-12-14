package domain

import (
	"math"
	"strings"
	"testing"
)

func TestStackingPenalty_OfficialEVEValues(t *testing.T) {
	cases := []struct {
		rank int
		want float64
	}{
		{0, 1.000},
		{1, 0.869},
		{2, 0.571},
		{3, 0.283},
	}
	for _, tc := range cases {
		got := StackingPenalty(tc.rank)
		if math.Abs(got-tc.want) > 0.002 {
			t.Errorf("StackingPenalty(%d) = %.4f, want ~%.3f", tc.rank, got, tc.want)
		}
	}
}

func TestParseAndExportEFT_RoundTrip(t *testing.T) {
	raw := `[Caracal, L2 Guristas Starter]

Ballistic Control System II
Ballistic Control System II
Damage Control II

Large Shield Extender II
Multispectrum Shield Hardener II
10MN Afterburner II

Rapid Light Missile Launcher II, Scourge Light Missile
Rapid Light Missile Launcher II, Scourge Light Missile

Medium Core Defense Field Extender I


Hobgoblin II x2
`
	parsed, err := ParseEFT(raw)
	if err != nil {
		t.Fatalf("ParseEFT failed: %v", err)
	}
	if parsed.ShipName != "Caracal" || parsed.FitName != "L2 Guristas Starter" {
		t.Fatalf("unexpected header: ship=%q fit=%q", parsed.ShipName, parsed.FitName)
	}
	if len(parsed.Low) != 3 || len(parsed.Mid) != 3 || len(parsed.High) != 2 || len(parsed.Rig) != 1 || len(parsed.Drones) != 1 {
		t.Fatalf("unexpected slot counts: low=%d mid=%d high=%d rig=%d drones=%d",
			len(parsed.Low), len(parsed.Mid), len(parsed.High), len(parsed.Rig), len(parsed.Drones))
	}
	if parsed.High[0].ChargeName != "Scourge Light Missile" {
		t.Errorf("expected charge Scourge Light Missile, got %q", parsed.High[0].ChargeName)
	}
	if parsed.Drones[0].Name != "Hobgoblin II" || parsed.Drones[0].Quantity != 2 {
		t.Errorf("unexpected drone entry: %+v", parsed.Drones[0])
	}

	fit := ShipFit{
		Name:     parsed.FitName,
		ShipName: parsed.ShipName,
		Modules: []FitModuleSlot{
			{SlotKind: SlotLow, SlotIndex: 0, Name: "Damage Control II", State: ModulePassive},
			{SlotKind: SlotHigh, SlotIndex: 0, Name: "Rapid Light Missile Launcher II", ChargeName: "Scourge Light Missile", State: ModuleActive},
		},
		Drones: []FitDroneEntry{{Name: "Hobgoblin II", Quantity: 2, Active: true}},
	}
	exported := ExportEFT(fit)
	if !strings.Contains(exported, "[Caracal, L2 Guristas Starter]") || !strings.Contains(exported, "Rapid Light Missile Launcher II, Scourge Light Missile") || !strings.Contains(exported, "Hobgoblin II x2") {
		t.Fatalf("unexpected ExportEFT output:\n%s", exported)
	}
	multibuy := FormatMultibuy(fit)
	if !strings.Contains(multibuy, "Caracal x1") || !strings.Contains(multibuy, "Hobgoblin II x2") {
		t.Fatalf("unexpected Multibuy output:\n%s", multibuy)
	}
}

func TestComputeFitSimulation_EHPAlignCapAndFactionHole(t *testing.T) {
	ship := &ItemSpecDetail{
		TypeID:   621,
		Name:     "Caracal",
		GroupName: "Cruiser",
		IsShip:   true,
		Mass:     11_550_000,
		Capacity: 400,
		LiveSellPrice: 12_500_000,
		Slots: SlotLayout{HighSlots: 5, MidSlots: 5, LowSlots: 4, RigSlots: 3, LauncherSlots: 5},
		ShieldResists: ResistanceProfile{EM: 0, Thermal: 20, Kinetic: 40, Explosive: 50},
		ArmorResists:  ResistanceProfile{EM: 50, Thermal: 45, Kinetic: 25, Explosive: 10},
		Attributes: map[int32]float64{
			48: 400, 11: 750, 1132: 400,
			263: 2200, 265: 1300, 9: 1500,
			482: 1200, 55: 250000,
			37: 235, 600: 3.0, 70: 0.52, 552: 125,
			283: 10, 1271: 10,
		},
	}

	lse := &ItemSpecDetail{
		TypeID: 3841, Name: "Large Shield Extender II", TechLevel: 2, LiveSellPrice: 1_800_000,
		Attributes: map[int32]float64{50: 40, 30: 165, 72: 1700, 554: 25},
	}
	rlml := &ItemSpecDetail{
		TypeID: 2410, Name: "Rapid Light Missile Launcher II", GroupName: "Missile Launcher Rapid Light", TechLevel: 2, LiveSellPrice: 1_200_000,
		Attributes: map[int32]float64{50: 35, 30: 25, 51: 4200},
	}

	fit := ShipFit{
		Name:         "Caracal Test",
		ShipTypeID:   621,
		ShipName:     "Caracal",
		SkillProfile: SkillProfileIntermediate,
		TargetPreset: "sansha", // Sansha deals 55% EM — should trigger Shield EM Hole warning!
		Modules: []FitModuleSlot{
			{SlotKind: SlotMid, SlotIndex: 0, TypeID: 3841, Name: lse.Name, State: ModulePassive},
			{SlotKind: SlotHigh, SlotIndex: 0, TypeID: 2410, Name: rlml.Name, State: ModuleActive},
			{SlotKind: SlotHigh, SlotIndex: 1, TypeID: 2410, Name: rlml.Name, State: ModuleActive},
		},
	}

	res := ComputeFitSimulation(fit, ship, map[int32]*ItemSpecDetail{3841: lse, 2410: rlml}, "Jita 4-4")
	if res == nil {
		t.Fatal("expected non-nil simulation result")
	}
	if !res.Shield.HasHole {
		t.Errorf("expected Shield EM resistance hole to be detected against Sansha")
	}
	if res.TotalEHP <= res.TotalRawHP {
		t.Errorf("expected TotalEHP (%.1f) > TotalRawHP (%.1f)", res.TotalEHP, res.TotalRawHP)
	}
	if res.Offense.MissileDPS <= 0 || res.LaunchersUsed != 2 {
		t.Errorf("expected positive missile DPS and 2 launchers, got dps=%.1f launchers=%d", res.Offense.MissileDPS, res.LaunchersUsed)
	}
	if res.Navigation.AlignTimeSeconds <= 0 {
		t.Errorf("expected positive align time, got %.2f", res.Navigation.AlignTimeSeconds)
	}
	if res.TotalFitCostISK != 16_700_000 {
		t.Errorf("expected TotalFitCostISK=16700000, got %.2f", res.TotalFitCostISK)
	}
}

func TestComputeFitSimulation_CapBoosterAndChargeModifiers(t *testing.T) {
	ship := &ItemSpecDetail{
		TypeID:   2006,
		Name:     "Omen",
		IsShip:   true,
		Mass:     11_000_000,
		Slots:    SlotLayout{HighSlots: 5, MidSlots: 3, LowSlots: 5, RigSlots: 3, TurretSlots: 5},
		Attributes: map[int32]float64{
			48: 350, 11: 950, 263: 1400, 265: 2000, 9: 1600,
			482: 1400, 55: 280_000, 37: 250, 70: 0.55,
		},
	}
	laser := &ItemSpecDetail{
		TypeID: 3512, Name: "Focused Medium Pulse Laser II", GroupName: "Energy Weapon", TechLevel: 2,
		Attributes: map[int32]float64{50: 30, 30: 110, 6: 12, 73: 4000, 51: 4000, 64: 2.0, 54: 12000, 158: 3000},
	}
	scorch := &ItemSpecDetail{
		TypeID: 12814, Name: "Scorch M", GroupName: "Frequency Crystal", TechLevel: 2,
		Attributes: map[int32]float64{114: 24, 118: 12, 120: 1.50, 604: 0.80},
	}
	capBooster := &ItemSpecDetail{
		TypeID: 2024, Name: "Medium Capacitor Booster II", GroupName: "Capacitor Booster", TechLevel: 2,
		Attributes: map[int32]float64{50: 25, 30: 30, 73: 10000},
	}
	capCharge := &ItemSpecDetail{
		TypeID: 11289, Name: "Navy Cap Booster 800", GroupName: "Capacitor Booster Charge",
		Attributes: map[int32]float64{67: 800},
	}

	// Without Cap Booster charge vs with Cap Booster 800 loaded
	fitNoCap := ShipFit{
		ShipTypeID:   2006,
		ShipName:     "Omen",
		SkillProfile: SkillProfileAll5,
		Modules: []FitModuleSlot{
			{SlotKind: SlotHigh, SlotIndex: 0, TypeID: 3512, Name: laser.Name, ChargeTypeID: 12814, ChargeName: scorch.Name, State: ModuleActive},
			{SlotKind: SlotHigh, SlotIndex: 1, TypeID: 3512, Name: laser.Name, ChargeTypeID: 12814, ChargeName: scorch.Name, State: ModuleActive},
			{SlotKind: SlotHigh, SlotIndex: 2, TypeID: 3512, Name: laser.Name, ChargeTypeID: 12814, ChargeName: scorch.Name, State: ModuleActive},
		},
	}
	fitWithCap := fitNoCap
	fitWithCap.Modules = append(append([]FitModuleSlot{}, fitNoCap.Modules...), FitModuleSlot{
		SlotKind: SlotMid, SlotIndex: 0, TypeID: 2024, Name: capBooster.Name, ChargeTypeID: 11289, ChargeName: capCharge.Name, State: ModuleActive,
	})

	specs := map[int32]*ItemSpecDetail{3512: laser, 12814: scorch, 2024: capBooster, 11289: capCharge}
	resNoCap := ComputeFitSimulation(fitNoCap, ship, specs, "Jita 4-4")
	resWithCap := ComputeFitSimulation(fitWithCap, ship, specs, "Jita 4-4")

	// Scorch M (1.5x) + Sharpshooter V (+25%): 12km * 1.5 * 1.25 = 22.5km
	if math.Abs(resNoCap.Offense.OptimalRangeKM-22.5) > 0.1 {
		t.Fatalf("expected OptimalRangeKM=22.5 with Scorch M + Sharpshooter V, got %.2f", resNoCap.Offense.OptimalRangeKM)
	}
	// Cap Booster 800 (80 GJ/s injection) must noticeably lower net cap drain
	if resWithCap.Capacitor.ActiveDrainGJs >= resNoCap.Capacitor.ActiveDrainGJs {
		t.Fatalf("expected Cap Booster to reduce net cap drain: without=%.1f, with=%.1f", resNoCap.Capacitor.ActiveDrainGJs, resWithCap.Capacitor.ActiveDrainGJs)
	}
}

func TestCCPStandard_CapTimeToEmptyAndPropulsionAndAmpScoping(t *testing.T) {
	// 1) Unstable capacitor must follow the recharge curve: heavier drain empties strictly faster.
	slow := simulateCapTimeToEmpty(1000, 300, 12)
	fast := simulateCapTimeToEmpty(1000, 300, 30)
	if !(fast < slow) || fast <= 0 {
		t.Fatalf("expected heavier drain to empty sooner: slow=%.1fs fast=%.1fs", slow, fast)
	}

	ship := &ItemSpecDetail{
		TypeID: 1, Name: "Test Cruiser", IsShip: true, Mass: 10_000_000,
		Slots:      SlotLayout{HighSlots: 4, MidSlots: 3, LowSlots: 3, TurretSlots: 4},
		Attributes: map[int32]float64{48: 400, 11: 1000, 263: 1000, 265: 1000, 9: 1000, 482: 1000, 55: 300000, 37: 200, 70: 0.5},
	}
	ab := &ItemSpecDetail{TypeID: 10, Name: "10MN Afterburner II", Attributes: map[int32]float64{20: 135, 567: 10_000_000, 50: 1, 30: 1}}
	heatSink := &ItemSpecDetail{TypeID: 11, Name: "Heat Sink II", Attributes: map[int32]float64{64: 1.15, 204: 0.9, 50: 1, 30: 1}}
	bcs := &ItemSpecDetail{TypeID: 12, Name: "Ballistic Control System II", Attributes: map[int32]float64{213: 1.1, 204: 0.9, 50: 1, 30: 1}}
	laser := &ItemSpecDetail{TypeID: 13, Name: "Medium Pulse Laser II", GroupName: "Energy Weapon",
		Attributes: map[int32]float64{64: 2.0, 51: 4000, 54: 10000, 158: 5000, 50: 1, 30: 1}}
	specs := map[int32]*ItemSpecDetail{10: ab, 11: heatSink, 12: bcs, 13: laser}

	base := ShipFit{ShipTypeID: 1, ShipName: "Test Cruiser", SkillProfile: SkillProfileAll0, Modules: []FitModuleSlot{
		{SlotKind: SlotHigh, SlotIndex: 0, TypeID: 13, Name: laser.Name, State: ModuleActive},
	}}
	withBCS := base
	withBCS.Modules = append(append([]FitModuleSlot{}, base.Modules...), FitModuleSlot{SlotKind: SlotLow, SlotIndex: 0, TypeID: 12, Name: bcs.Name, State: ModuleActive})
	withHS := base
	withHS.Modules = append(append([]FitModuleSlot{}, base.Modules...), FitModuleSlot{SlotKind: SlotLow, SlotIndex: 0, TypeID: 11, Name: heatSink.Name, State: ModuleActive})

	r0 := ComputeFitSimulation(base, ship, specs, "Jita")
	rB := ComputeFitSimulation(withBCS, ship, specs, "Jita")
	rH := ComputeFitSimulation(withHS, ship, specs, "Jita")

	// 2) Ballistic Control System must NOT boost turrets; Heat Sink MUST.
	if rB.Offense.TurretDPS != r0.Offense.TurretDPS {
		t.Fatalf("BCS must not affect turret DPS: base=%.2f bcs=%.2f", r0.Offense.TurretDPS, rB.Offense.TurretDPS)
	}
	if rH.Offense.TurretDPS <= r0.Offense.TurretDPS {
		t.Fatalf("Heat Sink must boost turret DPS: base=%.2f hs=%.2f", r0.Offense.TurretDPS, rH.Offense.TurretDPS)
	}

	// 3) Afterburner bonus scales with thrust/mass: 135% x (10MN / 10,000,000kg) = +135%.
	fAB := base
	fAB.Modules = append(append([]FitModuleSlot{}, base.Modules...), FitModuleSlot{SlotKind: SlotMid, SlotIndex: 0, TypeID: 10, Name: ab.Name, State: ModuleActive})
	rA := ComputeFitSimulation(fAB, ship, specs, "Jita")
	want := 200.0 * (1.0 + 1.35)
	if math.Abs(rA.Navigation.MaxVelocityMS-want) > 2 {
		t.Fatalf("expected AB velocity ~%.0f m/s, got %.0f", want, rA.Navigation.MaxVelocityMS)
	}
}

func TestApplyWaveFarmROI(t *testing.T) {
	res := &WaveSimulationResult{
		Verdict:      "CLEAR",
		ClearTimeSec: 270, // + 90s overhead = 360s (10 sites/hr)
		EstRewardISK: 2_500_000,
		FitCostISK:   40_000_000,
	}
	// Wallet is 100M ISK => fit is 40% of wallet => must trigger anti-bankruptcy warning (>30%)
	ApplyWaveFarmROI(res, 100_000_000)

	if math.Abs(res.EstISKPerHour-25_000_000) > 1000 {
		t.Fatalf("expected EstISKPerHour=25M, got %.0f", res.EstISKPerHour)
	}
	if res.PaybackClears != 16 {
		t.Fatalf("expected PaybackClears=16, got %d", res.PaybackClears)
	}
	if math.Abs(res.PaybackHours-1.6) > 0.05 {
		t.Fatalf("expected PaybackHours=1.6, got %.2f", res.PaybackHours)
	}
	if math.Abs(res.WalletSharePct-40.0) > 0.1 {
		t.Fatalf("expected WalletSharePct=40.0, got %.1f", res.WalletSharePct)
	}
	if res.WalletRiskWarning == "" {
		t.Fatalf("expected WalletRiskWarning when fit exceeds 30%% of wallet")
	}
}
