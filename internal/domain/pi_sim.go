package domain

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// PIPlanetSimInput defines the configuration for one simulated Planetary Industry planet.
type PIPlanetSimInput struct {
	Label         string  `json:"label"`
	PlanetType    string  `json:"planet_type"`    // Barren | Temperate | Lava | Plasma | Gas | Oceanic | Storm | Ice
	Mode          string  `json:"mode"`           // "extract" (self-extracted P0->P1/P2) | "factory" (buy direct inputs)
	ProductTypeID int32   `json:"product_type_id"`
	Factories     int     `json:"factories"`      // number of active factories producing the target product (1..24)
	EfficiencyPct float64 `json:"efficiency_pct"` // realistic uptime / extractor fill efficiency (20..100%)
	ResetDays     int     `json:"reset_days"`     // extractor reset cadence in days (1..14)
}

// PIEmpireSimOptions configures global trade hub, horizon, taxes, and hauling parameters for multi-planet PI simulation.
type PIEmpireSimOptions struct {
	Hub                   TradeHub `json:"hub"`
	DurationDays          int      `json:"duration_days"`
	POCOTaxPercent        float64  `json:"poco_tax_percent"`
	SellMode              string   `json:"sell_mode"` // "sell_order" | "instant_buy"
	BrokerFeePercent      float64  `json:"broker_fee_percent"`
	SalesTaxPercent       float64  `json:"sales_tax_percent"`
	EpithalCapacityM3     float64  `json:"epithal_capacity_m3"`
	SetupCostPerPlanetISK float64  `json:"setup_cost_per_planet_isk"`
}

// PISimInputItem aggregates one market-purchased input material required by Factory planets over the horizon.
type PISimInputItem struct {
	TypeID       int32   `json:"type_id"`
	Name         string  `json:"name"`
	Tier         PITier  `json:"tier"`
	TotalQty     int64   `json:"total_qty"`
	UnitPriceISK float64 `json:"unit_price_isk"`
	TotalCostISK float64 `json:"total_cost_isk"`
	VolumeM3     float64 `json:"volume_m3"`
}

// PIPlanetSimResult holds per-planet production, cargo fill timing, and net profit metrics.
type PIPlanetSimResult struct {
	Index               int     `json:"index"`
	Label               string  `json:"label"`
	PlanetType          string  `json:"planet_type"`
	Mode                string  `json:"mode"`
	ProductTypeID       int32   `json:"product_type_id"`
	ProductName         string  `json:"product_name"`
	Tier                PITier  `json:"tier"`
	Factories           int     `json:"factories"`
	EfficiencyPct       float64 `json:"efficiency_pct"`
	ResetDays           int     `json:"reset_days"`
	CycleMinutes        int     `json:"cycle_minutes"`
	CyclesPerDay        float64 `json:"cycles_per_day"`
	UnitsPerDay         float64 `json:"units_per_day"`
	TotalUnits          int64   `json:"total_units"`
	VolumePerDayM3      float64 `json:"volume_per_day_m3"`
	TotalVolumeM3       float64 `json:"total_volume_m3"`
	LaunchpadFillDays   float64 `json:"launchpad_fill_days"`
	UnitSellPrice       float64 `json:"unit_sell_price"`
	DailyGrossRevenue   float64 `json:"daily_gross_revenue"`
	DailyInputCost      float64 `json:"daily_input_cost"`
	DailyPOCOTax        float64 `json:"daily_poco_tax"`
	DailyMarketFees     float64 `json:"daily_market_fees"`
	DailyNetProfit      float64 `json:"daily_net_profit"`
	HorizonGrossRevenue float64 `json:"horizon_gross_revenue"`
	HorizonInputCost    float64 `json:"horizon_input_cost"`
	HorizonPOCOTax      float64 `json:"horizon_poco_tax"`
	HorizonMarketFees   float64 `json:"horizon_market_fees"`
	HorizonNetProfit    float64 `json:"horizon_net_profit"`
	MarginPct           float64 `json:"margin_pct"`
	PlanetWarning       string  `json:"planet_warning,omitempty"`
}

// PIEmpireSimResult aggregates multi-planet PI production, revenue, taxes, hauling schedule, and payback timing.
type PIEmpireSimResult struct {
	Options                   PIEmpireSimOptions  `json:"options"`
	Planets                   []PIPlanetSimResult `json:"planets"`
	TotalPlanets              int                 `json:"total_planets"`
	CharactersNeeded          int                 `json:"characters_needed"`
	SkillRequirementNote      string              `json:"skill_requirement_note"`
	DailyGrossRevenue         float64             `json:"daily_gross_revenue"`
	DailyTotalCost            float64             `json:"daily_total_cost"`
	DailyNetProfit            float64             `json:"daily_net_profit"`
	WeeklyNetProfit           float64             `json:"weekly_net_profit"`
	MonthlyNetProfit          float64             `json:"monthly_net_profit"`
	HorizonGrossRevenue       float64             `json:"horizon_gross_revenue"`
	HorizonInputCost          float64             `json:"horizon_input_cost"`
	HorizonPOCOTax            float64             `json:"horizon_poco_tax"`
	HorizonMarketFees         float64             `json:"horizon_market_fees"`
	HorizonNetProfit          float64             `json:"horizon_net_profit"`
	OverallMarginPct          float64             `json:"overall_margin_pct"`
	EstSetupCostISK           float64             `json:"est_setup_cost_isk"`
	PaybackDays               float64             `json:"payback_days"`
	DailyVolumeM3             float64             `json:"daily_volume_m3"`
	TotalVolumeM3             float64             `json:"total_volume_m3"`
	EpithalTripsTotal         int                 `json:"epithal_trips_total"`
	EpithalTripsPerWeek       float64             `json:"epithal_trips_per_week"`
	ShortestLaunchpadFillDays float64             `json:"shortest_launchpad_fill_days"`
	BottleneckPlanetLabel     string              `json:"bottleneck_planet_label"`
	EstWeeklyActiveMinutes    float64             `json:"est_weekly_active_minutes"`
	EffectiveActiveISKPerHour float64             `json:"effective_active_isk_per_hour"`
	InputRequirements         []PISimInputItem    `json:"input_requirements,omitempty"`
	MultibuyText              string              `json:"multibuy_text,omitempty"`
}

// CollectPIEmpireSimTypeIDs gathers all unique market-priced output and direct input TypeIDs for a multi-planet simulation.
func CollectPIEmpireSimTypeIDs(planets []PIPlanetSimInput) []int32 {
	seen := make(map[int32]struct{}, len(planets)*3)
	out := make([]int32, 0, len(planets)*3)
	add := func(id int32) {
		if id <= 0 {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	for _, p := range planets {
		comm, ok := piCatalogByID[p.ProductTypeID]
		if !ok || comm.Tier == PITierP0 {
			continue
		}
		add(comm.TypeID)
		for _, req := range comm.Inputs {
			if inComm, ok := piCatalogByID[req.TypeID]; ok && inComm.Tier != PITierP0 {
				add(inComm.TypeID)
			}
		}
	}
	return out
}

// SimulatePIEmpire computes realistic multi-planet PI production, net profit, hauling cadence,
// Launchpad overflow timing, setup payback, and effective active ISK/hour using live Trade Hub prices.
func SimulatePIEmpire(planets []PIPlanetSimInput, prices map[int32]JitaPrice, opts PIEmpireSimOptions) PIEmpireSimResult {
	if opts.DurationDays <= 0 {
		opts.DurationDays = 30
	}
	if opts.DurationDays > 365 {
		opts.DurationDays = 365
	}
	if opts.POCOTaxPercent < 0 {
		opts.POCOTaxPercent = 0
	}
	if opts.SellMode != "instant_buy" {
		opts.SellMode = "sell_order"
	}
	if opts.EpithalCapacityM3 <= 0 {
		opts.EpithalCapacityM3 = 63000.0 // Epithal Planetary Commodities Hold at Gallente Hauler IV
	}
	if opts.SetupCostPerPlanetISK <= 0 {
		opts.SetupCostPerPlanetISK = 12_000_000.0 // Command Center + CCU IV upgrade + Extractor/Factories/Launchpad
	}

	brokerPct := opts.BrokerFeePercent
	if opts.SellMode == "instant_buy" {
		brokerPct = 0
	}
	marketFeeRate := (brokerPct + opts.SalesTaxPercent) / 100.0

	const launchpadCapM3 = 10000.0

	res := PIEmpireSimResult{
		Options: opts,
		Planets: make([]PIPlanetSimResult, 0, len(planets)),
	}

	inputQtyByID := make(map[int32]float64)
	var weeklyResetMins float64

	for idx, p := range planets {
		comm, ok := piCatalogByID[p.ProductTypeID]
		if !ok || comm.Tier == PITierP0 {
			continue
		}

		mode := strings.ToLower(strings.TrimSpace(p.Mode))
		if mode != "factory" {
			mode = "extract"
		}
		planetType := strings.TrimSpace(p.PlanetType)
		if planetType == "" {
			planetType = "Barren"
		}
		label := strings.TrimSpace(p.Label)
		if label == "" {
			label = fmt.Sprintf("Planet %d", idx+1)
		}

		factories := p.Factories
		if factories <= 0 {
			factories = defaultPIFactories(comm.Tier, mode)
		}
		if factories > 24 {
			factories = 24
		}

		eff := p.EfficiencyPct
		if eff <= 0 {
			if mode == "factory" {
				eff = 95.0
			} else {
				eff = 85.0
			}
		}
		if eff < 10 {
			eff = 10
		}
		if eff > 100 {
			eff = 100
		}

		resetDays := p.ResetDays
		if resetDays <= 0 {
			resetDays = 3
		}
		if resetDays > 14 {
			resetDays = 14
		}

		cycleMin := comm.CycleMinutes
		if cycleMin <= 0 {
			cycleMin = 60
		}
		outQty := comm.OutputQty
		if outQty <= 0 {
			outQty = 1
		}

		cyclesPerDay := (1440.0 / float64(cycleMin)) * float64(factories) * (eff / 100.0)
		unitsPerDay := cyclesPerDay * float64(outQty)
		totalUnits := int64(math.Round(unitsPerDay * float64(opts.DurationDays)))
		horizonCycles := float64(totalUnits) / float64(outQty)

		jp := prices[comm.TypeID]
		unitSell := jp.LowestSell
		if opts.SellMode == "instant_buy" {
			if jp.HighestBuy > 0 {
				unitSell = jp.HighestBuy
			}
		} else if unitSell <= 0 && jp.HighestBuy > 0 {
			unitSell = jp.HighestBuy
		}

		horizonGross := RoundISK(unitSell * float64(totalUnits))
		pocoExport := (comm.BaseValueISK * (opts.POCOTaxPercent / 100.0)) * float64(totalUnits)

		var horizonInputCost, pocoImport float64
		if mode == "factory" && len(comm.Inputs) > 0 {
			for _, req := range comm.Inputs {
				inComm, ok := piCatalogByID[req.TypeID]
				if !ok || inComm.Tier == PITierP0 {
					continue
				}
				inQty := float64(req.Quantity) * horizonCycles
				inPrice := prices[req.TypeID].LowestSell
				if inPrice <= 0 {
					inPrice = prices[req.TypeID].HighestBuy
				}
				horizonInputCost += inPrice * inQty
				pocoImport += (inComm.BaseValueISK * 0.5 * (opts.POCOTaxPercent / 100.0)) * inQty
				inputQtyByID[req.TypeID] += inQty
			}
		}

		horizonInputCost = RoundISK(horizonInputCost)
		horizonPOCO := RoundISK(pocoExport + pocoImport)
		horizonFees := RoundISK(horizonGross * marketFeeRate)
		horizonNet := RoundISK(horizonGross - horizonInputCost - horizonPOCO - horizonFees)

		daysF := float64(opts.DurationDays)
		dailyGross := RoundISK(horizonGross / daysF)
		dailyInput := RoundISK(horizonInputCost / daysF)
		dailyPOCO := RoundISK(horizonPOCO / daysF)
		dailyFees := RoundISK(horizonFees / daysF)
		dailyNet := RoundISK(horizonNet / daysF)

		marginPct := 0.0
		if horizonGross > 0 {
			marginPct = RoundPercent((horizonNet / horizonGross) * 100.0)
		}

		volPerDay := RoundISK(PIUnitVolumeM3(comm.Tier) * unitsPerDay)
		totalVol := RoundISK(PIUnitVolumeM3(comm.Tier) * float64(totalUnits))
		fillDays := 0.0
		if volPerDay > 0 {
			fillDays = math.Round((launchpadCapM3/volPerDay)*10.0) / 10.0
		}

		warning := checkPIPlanetCompatibility(comm, planetType, mode)

		res.Planets = append(res.Planets, PIPlanetSimResult{
			Index:               len(res.Planets) + 1,
			Label:               label,
			PlanetType:          planetType,
			Mode:                mode,
			ProductTypeID:       comm.TypeID,
			ProductName:         comm.Name,
			Tier:                comm.Tier,
			Factories:           factories,
			EfficiencyPct:       eff,
			ResetDays:           resetDays,
			CycleMinutes:        cycleMin,
			CyclesPerDay:        math.Round(cyclesPerDay*10.0) / 10.0,
			UnitsPerDay:         math.Round(unitsPerDay*10.0) / 10.0,
			TotalUnits:          totalUnits,
			VolumePerDayM3:      volPerDay,
			TotalVolumeM3:       totalVol,
			LaunchpadFillDays:   fillDays,
			UnitSellPrice:       RoundISK(unitSell),
			DailyGrossRevenue:   dailyGross,
			DailyInputCost:      dailyInput,
			DailyPOCOTax:        dailyPOCO,
			DailyMarketFees:     dailyFees,
			DailyNetProfit:      dailyNet,
			HorizonGrossRevenue: horizonGross,
			HorizonInputCost:    horizonInputCost,
			HorizonPOCOTax:      horizonPOCO,
			HorizonMarketFees:   horizonFees,
			HorizonNetProfit:    horizonNet,
			MarginPct:           marginPct,
			PlanetWarning:       warning,
		})

		res.HorizonGrossRevenue = RoundISK(res.HorizonGrossRevenue + horizonGross)
		res.HorizonInputCost = RoundISK(res.HorizonInputCost + horizonInputCost)
		res.HorizonPOCOTax = RoundISK(res.HorizonPOCOTax + horizonPOCO)
		res.HorizonMarketFees = RoundISK(res.HorizonMarketFees + horizonFees)
		res.HorizonNetProfit = RoundISK(res.HorizonNetProfit + horizonNet)
		res.DailyVolumeM3 = RoundISK(res.DailyVolumeM3 + volPerDay)
		res.TotalVolumeM3 = RoundISK(res.TotalVolumeM3 + totalVol)

		if fillDays > 0 && (res.ShortestLaunchpadFillDays == 0 || fillDays < res.ShortestLaunchpadFillDays) {
			res.ShortestLaunchpadFillDays = fillDays
			res.BottleneckPlanetLabel = label
		}

		// Estimate active weekly reset/management time: ~2 min per extractor reset, ~3 min per factory restock
		if mode == "extract" {
			weeklyResetMins += (7.0 / float64(resetDays)) * 2.0
		} else {
			weeklyResetMins += (7.0 / float64(resetDays)) * 3.0
		}
	}

	res.TotalPlanets = len(res.Planets)
	if res.TotalPlanets == 0 {
		return res
	}

	daysF := float64(opts.DurationDays)
	res.DailyGrossRevenue = RoundISK(res.HorizonGrossRevenue / daysF)
	res.DailyTotalCost = RoundISK((res.HorizonInputCost + res.HorizonPOCOTax + res.HorizonMarketFees) / daysF)
	res.DailyNetProfit = RoundISK(res.HorizonNetProfit / daysF)
	res.WeeklyNetProfit = RoundISK(res.DailyNetProfit * 7.0)
	res.MonthlyNetProfit = RoundISK(res.DailyNetProfit * 30.0)

	if res.HorizonGrossRevenue > 0 {
		res.OverallMarginPct = RoundPercent((res.HorizonNetProfit / res.HorizonGrossRevenue) * 100.0)
	}

	res.CharactersNeeded = int(math.Ceil(float64(res.TotalPlanets) / 6.0))
	switch {
	case res.TotalPlanets <= 1:
		res.SkillRequirementNote = "1 Character — Interplanetary Consolidation I (1 planet)"
	case res.TotalPlanets <= 5:
		res.SkillRequirementNote = fmt.Sprintf("1 Character — Interplanetary Consolidation %s (%d/5 planets)", romanLevel(res.TotalPlanets-1), res.TotalPlanets)
	case res.TotalPlanets == 6:
		res.SkillRequirementNote = "1 Character — Interplanetary Consolidation V (max 6 planets/char)"
	default:
		res.SkillRequirementNote = fmt.Sprintf("%d Characters required (%d planets; max 6 per character)", res.CharactersNeeded, res.TotalPlanets)
	}

	res.EstSetupCostISK = RoundISK(float64(res.TotalPlanets) * opts.SetupCostPerPlanetISK)
	if res.DailyNetProfit > 0 {
		res.PaybackDays = math.Round((res.EstSetupCostISK/res.DailyNetProfit)*10.0) / 10.0
	}

	if res.TotalVolumeM3 > 0 {
		res.EpithalTripsTotal = int(math.Ceil(res.TotalVolumeM3 / opts.EpithalCapacityM3))
		weeklyVol := res.DailyVolumeM3 * 7.0
		res.EpithalTripsPerWeek = math.Round((weeklyVol/opts.EpithalCapacityM3)*10.0) / 10.0
		if res.EpithalTripsPerWeek < 0.2 {
			res.EpithalTripsPerWeek = 0.2
		}
	}

	// ~12 minutes per Epithal hauling round-trip + planet reset clicks
	weeklyHaulMins := math.Max(1.0, res.EpithalTripsPerWeek) * 12.0
	res.EstWeeklyActiveMinutes = math.Round((weeklyResetMins+weeklyHaulMins)*10.0) / 10.0
	if res.EstWeeklyActiveMinutes > 0 && res.WeeklyNetProfit > 0 {
		res.EffectiveActiveISKPerHour = RoundISK(res.WeeklyNetProfit / (res.EstWeeklyActiveMinutes / 60.0))
	}

	// Build consolidated Factory input shopping list + Multibuy text
	if len(inputQtyByID) > 0 {
		reqs := make([]PISimInputItem, 0, len(inputQtyByID))
		for id, qtyF := range inputQtyByID {
			inComm, ok := piCatalogByID[id]
			if !ok {
				continue
			}
			qty := int64(math.Ceil(qtyF))
			inPrice := prices[id].LowestSell
			if inPrice <= 0 {
				inPrice = prices[id].HighestBuy
			}
			reqs = append(reqs, PISimInputItem{
				TypeID:       id,
				Name:         inComm.Name,
				Tier:         inComm.Tier,
				TotalQty:     qty,
				UnitPriceISK: RoundISK(inPrice),
				TotalCostISK: RoundISK(inPrice * float64(qty)),
				VolumeM3:     RoundISK(PIUnitVolumeM3(inComm.Tier) * float64(qty)),
			})
		}
		sort.Slice(reqs, func(i, j int) bool {
			return reqs[i].TotalCostISK > reqs[j].TotalCostISK
		})
		res.InputRequirements = reqs
		lines := make([]string, 0, len(reqs))
		for _, r := range reqs {
			lines = append(lines, fmt.Sprintf("%s %d", r.Name, r.TotalQty))
		}
		res.MultibuyText = strings.Join(lines, "\n")
	}

	return res
}

func defaultPIFactories(tier PITier, mode string) int {
	if mode == "factory" {
		switch tier {
		case PITierP4:
			return 6
		case PITierP3:
			return 10
		case PITierP2:
			return 12
		default:
			return 8
		}
	}
	switch tier {
	case PITierP1:
		return 4
	case PITierP2:
		return 2
	default:
		return 1
	}
}

func romanLevel(n int) string {
	switch n {
	case 1:
		return "I"
	case 2:
		return "II"
	case 3:
		return "III"
	case 4:
		return "IV"
	default:
		return "V"
	}
}

func checkPIPlanetCompatibility(comm PICommodity, planetType, mode string) string {
	if mode != "extract" {
		return ""
	}
	if comm.Tier == PITierP3 || comm.Tier == PITierP4 {
		return fmt.Sprintf("%s is %s — usually better on a dedicated Factory Planet importing P1/P2.", comm.Name, comm.Tier)
	}
	// Collect all required P0 resources for this P1/P2 product and verify planetType has them all
	p0Set := make(map[int32]PICommodity)
	var walk func(c PICommodity)
	walk = func(c PICommodity) {
		if c.Tier == PITierP0 {
			p0Set[c.TypeID] = c
			return
		}
		for _, req := range c.Inputs {
			if child, ok := piCatalogByID[req.TypeID]; ok {
				walk(child)
			}
		}
	}
	walk(comm)

	var missing []string
	for _, p0 := range p0Set {
		found := false
		for _, sp := range p0.SourcePlanets {
			if strings.EqualFold(sp, planetType) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, fmt.Sprintf("%s (%s)", p0.Name, strings.Join(p0.SourcePlanets, "/")))
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Sprintf("%s planet lacks raw P0: %s", planetType, strings.Join(missing, ", "))
	}
	return ""
}
