package domain

import "testing"

func TestComputeFitSimulation_SkillLevels0To5AndHullTraits(t *testing.T) {
	ship := &ItemSpecDetail{
		TypeID:   626,
		Name:     "Vexor",
		IsShip:   true,
		Mass:     11_500_000,
		Capacity: 400,
		Slots:    SlotLayout{HighSlots: 4, MidSlots: 4, LowSlots: 5, RigSlots: 3, TurretSlots: 4},
		Attributes: map[int32]float64{
			48: 350, 11: 750, 1132: 400,
			263: 1500, 265: 1800, 9: 1600,
			479: 600000, 482: 1400, 55: 300000,
			37: 230, 70: 0.55, 552: 125,
			283: 75, 1271: 75, 76: 50000, 192: 6, 564: 260,
		},
		Traits: &ItemTraits{
			SkillBonuses: []TraitSkillGroup{
				{
					SkillTypeID: 3334,
					SkillName:   "Gallente Cruiser",
					Bonuses: []TraitBonus{
						{Prefix: "10%", Text: "bonus to Drone hitpoints and damage"},
						{Prefix: "5%", Text: "bonus to Medium Hybrid Turret damage"},
						{Prefix: "4%", Text: "bonus to all shield resistances"},
					},
				},
			},
			RoleBonuses: []TraitBonus{
				{Prefix: "25%", Text: "bonus to Armor Repairer repair amount"},
			},
		},
	}

	itemSpecs := map[int32]*ItemSpecDetail{
		2929: {
			TypeID: 2929, Name: "Heavy Neutron Blaster II", GroupName: "Hybrid Weapon", TechLevel: 2,
			Attributes: map[int32]float64{50: 35, 30: 110, 64: 3.0, 51: 3000, 54: 4500, 158: 3500, 160: 0.12, 620: 125, 6: 12, 73: 3000},
		},
		12058: {
			TypeID: 12058, Name: "10MN Afterburner II", GroupName: "Propulsion Module", TechLevel: 2,
			Attributes: map[int32]float64{50: 30, 30: 100, 20: 135, 567: 15_000_000, 6: 40, 73: 10000},
		},
		3530: {
			TypeID: 3530, Name: "Medium Armor Repairer II", GroupName: "Armor Repair Unit", TechLevel: 2,
			Attributes: map[int32]float64{50: 25, 30: 85, 84: 320, 6: 160, 73: 12000},
		},
		2185: {
			TypeID: 2185, Name: "Hammerhead II", GroupName: "Combat Drone", TechLevel: 2,
			Attributes: map[int32]float64{1272: 10, 114: 0, 116: 0, 117: 0, 118: 32, 64: 1.92, 51: 4000},
		},
	}

	baseFit := ShipFit{
		ShipTypeID: 626,
		ShipName:   "Vexor",
		Modules: []FitModuleSlot{
			{SlotKind: SlotHigh, SlotIndex: 0, TypeID: 2929, State: ModuleActive},
			{SlotKind: SlotMid, SlotIndex: 0, TypeID: 12058, State: ModuleActive},
			{SlotKind: SlotLow, SlotIndex: 0, TypeID: 3530, State: ModuleActive},
		},
		Drones: []FitDroneEntry{
			{TypeID: 2185, Name: "Hammerhead II", Quantity: 5, Active: true},
		},
	}

	run := func(p SkillProfilePreset) *FitSimulationResult {
		f := baseFit
		f.SkillProfile = p
		res := ComputeFitSimulation(f, ship, itemSpecs, "Jita IV-4")
		if res == nil {
			t.Fatalf("nil simulation result for %s", p)
		}
		return res
	}

	s0 := run(SkillProfileAll0)
	s1 := run(SkillProfileAll1)
	s3 := run(SkillProfileAll3)
	s5 := run(SkillProfileAll5)

	// 1. Drones skill limits active drones to 0 at All 0, 1 at All 1, 3 at All 3, 5 at All 5
	if s0.Offense.DroneDPS != 0 {
		t.Errorf("expected 0 drone DPS at All 0, got %.1f", s0.Offense.DroneDPS)
	}
	if !(s1.Offense.DroneDPS > 0 && s3.Offense.DroneDPS > s1.Offense.DroneDPS && s5.Offense.DroneDPS > s3.Offense.DroneDPS) {
		t.Errorf("expected drone DPS to strictly increase All1(%.1f) < All3(%.1f) < All5(%.1f)",
			s1.Offense.DroneDPS, s3.Offense.DroneDPS, s5.Offense.DroneDPS)
	}

	// 2. Turret DPS & Controlled Bursts cap drain scale properly with All 0..5 + Hull Traits
	if !(s5.Offense.TurretDPS > s3.Offense.TurretDPS && s3.Offense.TurretDPS > s0.Offense.TurretDPS) {
		t.Errorf("expected turret DPS to increase All0(%.1f) < All3(%.1f) < All5(%.1f)",
			s0.Offense.TurretDPS, s3.Offense.TurretDPS, s5.Offense.TurretDPS)
	}
	if !(s5.Capacitor.WeaponDrainGJs < s0.Capacitor.WeaponDrainGJs) {
		t.Errorf("expected Controlled Bursts to reduce turret cap drain All5(%.2f) < All0(%.2f)",
			s5.Capacitor.WeaponDrainGJs, s0.Capacitor.WeaponDrainGJs)
	}

	// 3. Propulsion skills: Acceleration Control boosts velocity, Fuel Conservation reduces AB cap drain
	if !(s5.Navigation.MaxVelocityMS > s3.Navigation.MaxVelocityMS && s3.Navigation.MaxVelocityMS > s0.Navigation.MaxVelocityMS) {
		t.Errorf("expected velocity to increase All0(%.1f) < All3(%.1f) < All5(%.1f)",
			s0.Navigation.MaxVelocityMS, s3.Navigation.MaxVelocityMS, s5.Navigation.MaxVelocityMS)
	}
	if !(s5.Capacitor.PropDrainGJs < s0.Capacitor.PropDrainGJs) {
		t.Errorf("expected Fuel Conservation to reduce AB cap drain All5(%.2f) < All0(%.2f)",
			s5.Capacitor.PropDrainGJs, s0.Capacitor.PropDrainGJs)
	}

	// 4. Tank skills + Hull Traits: Shield Operation (passive regen), Repair Systems (active armor rep), Hull shield resist trait
	if !(s5.PassiveShieldPeakHPs > s0.PassiveShieldPeakHPs) {
		t.Errorf("expected Shield Operation + Shield Mgmt to boost passive regen All5(%.1f) > All0(%.1f)",
			s5.PassiveShieldPeakHPs, s0.PassiveShieldPeakHPs)
	}
	if !(s5.ActiveArmorRepHPs > s0.ActiveArmorRepHPs) {
		t.Errorf("expected Repair Systems to boost active armor rep All5(%.1f) > All0(%.1f)",
			s5.ActiveArmorRepHPs, s0.ActiveArmorRepHPs)
	}
	if !(s5.Shield.Resists.EM > s0.Shield.Resists.EM) {
		t.Errorf("expected Hull all-shield-resistance trait to boost EM resist All5(%.1f%%) > All0(%.1f%%)",
			s5.Shield.Resists.EM, s0.Shield.Resists.EM)
	}

	// 5. CPU & PG Usage reductions: Weapon Upgrades (-25% CPU at All 5) & Advanced Weapon Upgrades (-10% PG at All 5)
	if !(s5.CPU.Used < s0.CPU.Used) {
		t.Errorf("expected Weapon Upgrades to reduce CPU used All5(%.2f) < All0(%.2f)", s5.CPU.Used, s0.CPU.Used)
	}
	if !(s5.Powergrid.Used < s0.Powergrid.Used) {
		t.Errorf("expected Advanced Weapon Upgrades to reduce PG used All5(%.2f) < All0(%.2f)", s5.Powergrid.Used, s0.Powergrid.Used)
	}
}

func TestComputeFitSimulation_CPUOutputMultiplicative(t *testing.T) {
	ship := &ItemSpecDetail{
		TypeID: 621, Name: "Caracal", IsShip: true, Mass: 11_000_000,
		Slots:      SlotLayout{HighSlots: 5, MidSlots: 5, LowSlots: 4, RigSlots: 3},
		Attributes: map[int32]float64{48: 400, 11: 800, 263: 2000, 265: 1000, 9: 1000, 482: 1200, 55: 300000, 37: 250, 70: 0.5, 552: 120},
	}
	specs := map[int32]*ItemSpecDetail{
		1001: {TypeID: 1001, Name: "Co-Processor II", GroupName: "CPU Enhancer", Attributes: map[int32]float64{202: 9.0, 30: 1}},
	}
	fit := ShipFit{
		ShipTypeID:   621,
		SkillProfile: SkillProfileAll5,
		Implants:     []string{"cpu_3"},
		Modules: []FitModuleSlot{
			{SlotKind: SlotLow, SlotIndex: 0, TypeID: 1001, State: ModulePassive},
			{SlotKind: SlotLow, SlotIndex: 1, TypeID: 1001, State: ModulePassive},
		},
	}
	res := ComputeFitSimulation(fit, ship, specs, "Jita IV-4")
	// Expected: 400 * 1.25 (CPU Mgmt V) * 1.09 * 1.09 * 1.03 = 611.8715 tf
	want := 400.0 * 1.25 * 1.09 * 1.09 * 1.03
	if res.CPU.Total < want-0.2 || res.CPU.Total > want+0.2 {
		t.Errorf("expected multiplicative CPU output ~%.2f, got %.2f", want, res.CPU.Total)
	}
}

func TestComputeFitSimulation_PilotLivePerSkillID(t *testing.T) {
	ship := &ItemSpecDetail{
		TypeID: 626, Name: "Vexor", IsShip: true, Mass: 11_000_000,
		Slots: SlotLayout{HighSlots: 4, MidSlots: 4, LowSlots: 5, RigSlots: 3},
		Attributes: map[int32]float64{
			48: 400, 11: 800, 263: 1000, 265: 1000, 9: 1000,
			482: 1000, 55: 300000, 37: 200, 70: 0.5, 552: 120,
			283: 75, 1271: 75, 76: 50000, 192: 6, 564: 250,
		},
	}
	specs := map[int32]*ItemSpecDetail{
		2185: {
			TypeID: 2185, Name: "Hammerhead II", GroupName: "Combat Drone",
			Attributes: map[int32]float64{1272: 10, 118: 32, 64: 1.92, 51: 4000},
		},
	}
	fit := ShipFit{
		ShipTypeID:   626,
		SkillProfile: SkillProfilePilotLive,
		Drones:       []FitDroneEntry{{TypeID: 2185, Name: "Hammerhead II", Quantity: 5, Active: true}},
	}
	// Pilot has CPU Management V (3426), Shield Management V (3419), Drones II (3436), Mechanics untrained (0)
	liveSkills := map[int32]int{
		3426: 5, // CPU Management V -> 400 * 1.25 = 500 tf
		3419: 5, // Shield Management V -> 1000 * 1.25 = 1250 raw HP
		3436: 2, // Drones II -> max 2 active drones (20 Mbit/s)
	}
	res := ComputeFitSimulationWithSkills(fit, ship, specs, "Jita IV-4", liveSkills)
	if res.CPU.Total != 500 {
		t.Errorf("expected exact CPU Management V = 500 tf, got %.2f", res.CPU.Total)
	}
	if res.Shield.RawHP != 1250 {
		t.Errorf("expected exact Shield Management V = 1250 HP, got %.2f", res.Shield.RawHP)
	}
	if res.Structure.RawHP != 1000 {
		t.Errorf("expected untrained Mechanics 0 = 1000 Structure HP, got %.2f", res.Structure.RawHP)
	}
	if res.Navigation.DroneBandwidthUsed != 20 {
		t.Errorf("expected Drones II to cap active drones at 2 (20 Mbit/s), got %.0f", res.Navigation.DroneBandwidthUsed)
	}
}
