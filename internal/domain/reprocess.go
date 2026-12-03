package domain

import (
	"math"
	"sort"
	"strings"
)

// ReprocessPricingMode controls which market exit strategy determines the headline verdict.
type ReprocessPricingMode string

const (
	ReprocessModeImmediate ReprocessPricingMode = "immediate"  // Instant sell to Highest Buy Order
	ReprocessModeSellOrder ReprocessPricingMode = "sell_order" // List as Sell Order
	ReprocessModeSelfMfg   ReprocessPricingMode = "self_mfg"   // Keep reprocessed minerals for own Manufacturing (saves Buy cost)
)

// ReprocessVerdictKind classifies the recommended action for one item.
type ReprocessVerdictKind string

const (
	VerdictSellRaw           ReprocessVerdictKind = "RAW"
	VerdictReprocess         ReprocessVerdictKind = "REPROCESS"
	VerdictEqual             ReprocessVerdictKind = "EQUAL"
	VerdictInsufficientBatch ReprocessVerdictKind = "INSUFFICIENT_BATCH"
	VerdictNonReprocessable  ReprocessVerdictKind = "NON_REPROCESSABLE"
)

// ReprocessSettings holds EVE Online reprocessing skills, facility base yield, implant, and market fee rates.
type ReprocessSettings struct {
	ReprocessingSkill      int                  `json:"reprocessing_skill"`       // 0..5 (+3%/lvl for Ore/Ice)
	EfficiencySkill        int                  `json:"efficiency_skill"`         // 0..5 (+2%/lvl for Ore/Ice)
	SpecificOreSkill       int                  `json:"specific_ore_skill"`       // 0..5 (+2%/lvl for Ore/Ice)
	ScrapmetalSkill        int                  `json:"scrapmetal_skill"`         // 0..5 (+2%/lvl for Modules/Ships/Loot)
	ImplantPercent         float64              `json:"implant_percent"`          // 0, 1, 2, or 4 (%)
	FacilityBaseYieldPct   float64              `json:"facility_base_yield_pct"`  // 50 (NPC) .. 55.6+ (Upwell + Rig)
	ReprocessTaxPercent    float64              `json:"reprocess_tax_percent"`    // 0..10% (NPC: 5% - 0.75*standing)
	BrokerFeePercent       float64              `json:"broker_fee_percent"`       // e.g. 3.0%
	SalesTaxPercent        float64              `json:"sales_tax_percent"`        // e.g. 3.6%
	PricingMode            ReprocessPricingMode `json:"pricing_mode"`             // immediate | sell_order | self_mfg
	UsingSSOSkills         bool                 `json:"using_sso_skills"`
}

// DefaultReprocessSettings returns beginner-safe defaults (NPC Station 50%, 5% tax, Lv 5/5/5/3).
func DefaultReprocessSettings(userSettings *UserSettings) ReprocessSettings {
	broker := 3.0
	sales := 3.6
	if userSettings != nil {
		if userSettings.BrokerFeePercent >= 0 {
			broker = userSettings.BrokerFeePercent
		}
		if userSettings.SalesTaxPercent >= 0 {
			sales = userSettings.SalesTaxPercent
		}
	}
	return ReprocessSettings{
		ReprocessingSkill:    5,
		EfficiencySkill:      5,
		SpecificOreSkill:     4,
		ScrapmetalSkill:      3,
		ImplantPercent:       0,
		FacilityBaseYieldPct: 50.0,
		ReprocessTaxPercent:  5.0,
		BrokerFeePercent:     broker,
		SalesTaxPercent:      sales,
		PricingMode:          ReprocessModeImmediate,
	}
}

// ReprocessInputItem represents one raw item to evaluate for Sell Raw vs Reprocess.
type ReprocessInputItem struct {
	TypeID      int32  `json:"type_id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	GroupName   string `json:"group_name"`
	Quantity    int64  `json:"quantity"`
	PortionSize int    `json:"portion_size"`
	IsBPC       bool   `json:"is_bpc"`
}

// ReprocessOutputLine represents one mineral/material produced by reprocessing.
type ReprocessOutputLine struct {
	MaterialTypeID int32   `json:"material_type_id"`
	MaterialName   string  `json:"material_name"`
	BaseQtyPerPortion int  `json:"base_qty_per_portion"`
	OutputQty      int64   `json:"output_qty"`
	UnitBuyISK     float64 `json:"unit_buy_isk"`
	UnitSellISK    float64 `json:"unit_sell_isk"`
	TotalBuyISK    float64 `json:"total_buy_isk"`
	TotalSellISK   float64 `json:"total_sell_isk"`
}

// ReprocessItemResult holds the complete Sell Raw vs Reprocess profit comparison for one item.
type ReprocessItemResult struct {
	TypeID               int32                 `json:"type_id"`
	Name                 string                `json:"name"`
	Category             string                `json:"category"`
	GroupName            string                `json:"group_name"`
	IsOre                bool                  `json:"is_ore"`
	Quantity             int64                 `json:"quantity"`
	PortionSize          int                   `json:"portion_size"`
	Batches              int64                 `json:"batches"`
	ProcessedQty         int64                 `json:"processed_qty"`
	LeftoverQty          int64                 `json:"leftover_qty"`
	EffectiveYieldPct    float64               `json:"effective_yield_pct"`
	RawUnitBuyISK        float64               `json:"raw_unit_buy_isk"`
	RawUnitSellISK       float64               `json:"raw_unit_sell_isk"`
	RawImmediateNetISK   float64               `json:"raw_immediate_net_isk"`
	RawListingNetISK     float64               `json:"raw_listing_net_isk"`
	ReprocessTaxISK      float64               `json:"reprocess_tax_isk"`
	ReprocessImmediateISK float64              `json:"reprocess_immediate_isk"`
	ReprocessListingISK  float64               `json:"reprocess_listing_isk"`
	ReprocessSelfMfgISK  float64               `json:"reprocess_self_mfg_isk"`
	ActiveRawISK         float64               `json:"active_raw_isk"`
	ActiveReprocessISK   float64               `json:"active_reprocess_isk"`
	BestISK              float64               `json:"best_isk"`
	DeltaISK             float64               `json:"delta_isk"` // positive = Reprocess wins, negative = Raw wins
	DeltaPct             float64               `json:"delta_pct"`
	Verdict              ReprocessVerdictKind  `json:"verdict"`
	VerdictNote          string                `json:"verdict_note"`
	Outputs              []ReprocessOutputLine `json:"outputs,omitempty"`
}

// ReprocessAnalysisResult summarizes a multi-item Sell Raw vs Reprocess evaluation.
type ReprocessAnalysisResult struct {
	Hub                   TradeHub              `json:"hub"`
	Settings              ReprocessSettings     `json:"settings"`
	Items                 []ReprocessItemResult `json:"items"`
	AggregatedOutputs     []ReprocessOutputLine `json:"aggregated_outputs,omitempty"`
	UnmatchedLines        []string              `json:"unmatched_lines,omitempty"`
	SkippedBPCs           int                   `json:"skipped_bpcs"`
	SDEReprocessItemCount int                   `json:"sde_reprocess_item_count"`
	TotalRawISK           float64               `json:"total_raw_isk"`
	TotalReprocessISK     float64               `json:"total_reprocess_isk"`
	TotalOptimalISK       float64               `json:"total_optimal_isk"`
	TotalGainOverRawISK   float64               `json:"total_gain_over_raw_isk"`
	ReprocessWinsCount    int                   `json:"reprocess_wins_count"`
	SellRawWinsCount      int                   `json:"sell_raw_wins_count"`
	EqualCount            int                   `json:"equal_count"`
}

// ReprocessPriceEntry provides Buy and Sell unit prices for one EVE TypeID.
type ReprocessPriceEntry struct {
	Buy  float64
	Sell float64
}

func clampSkill(v int) int {
	if v < 0 {
		return 0
	}
	if v > 5 {
		return 5
	}
	return v
}

// IsOreOrIceItem classifies whether an item uses the full Ore/Ice reprocessing formula
// (Base * Reprocessing * Efficiency * Specific * Implant) vs Scrapmetal Processing (50% * Scrapmetal).
func IsOreOrIceItem(category, groupName string) bool {
	c := strings.ToLower(strings.TrimSpace(category))
	g := strings.ToLower(strings.TrimSpace(groupName))
	if c == "asteroid" || strings.Contains(c, "asteroid") || strings.Contains(g, "ice") ||
		strings.Contains(g, "veldspar") || strings.Contains(g, "scordite") ||
		strings.Contains(g, "pyroxeres") || strings.Contains(g, "plagioclase") ||
		strings.Contains(g, "omber") || strings.Contains(g, "kernite") ||
		strings.Contains(g, "jaspet") || strings.Contains(g, "hemorphite") ||
		strings.Contains(g, "hedbergite") || strings.Contains(g, "gneiss") ||
		strings.Contains(g, "dark ochre") || strings.Contains(g, "crokite") ||
		strings.Contains(g, "bistot") || strings.Contains(g, "arkonor") ||
		strings.Contains(g, "spodumain") || strings.Contains(g, "mercoxit") ||
		strings.Contains(g, "moon") || strings.Contains(g, "ore") {
		return true
	}
	return false
}

// EffectiveReprocessYield computes the official EVE Online reprocessing yield fraction (0..1).
// For Ores & Ice: BaseYield * (1 + 0.03*R) * (1 + 0.02*E) * (1 + 0.02*S) * (1 + Implant).
// For Modules/Ships/Loot (Scrapmetal): 0.50 * (1 + 0.02*ScrapmetalSkill) — unaffected by rigs/implants.
func EffectiveReprocessYield(s ReprocessSettings, isOre bool) float64 {
	if !isOre {
		scrap := float64(clampSkill(s.ScrapmetalSkill))
		y := 0.50 * (1.0 + 0.02*scrap)
		if y > 1.0 {
			y = 1.0
		}
		return y
	}

	base := s.FacilityBaseYieldPct / 100.0
	if base <= 0 {
		base = 0.50
	}
	r := float64(clampSkill(s.ReprocessingSkill))
	e := float64(clampSkill(s.EfficiencySkill))
	sp := float64(clampSkill(s.SpecificOreSkill))
	imp := math.Max(0, s.ImplantPercent) / 100.0

	y := base * (1.0 + 0.03*r) * (1.0 + 0.02*e) * (1.0 + 0.02*sp) * (1.0 + imp)
	if y > 1.0 {
		y = 1.0
	}
	return y
}

// EvaluateReprocessItem computes Sell Raw vs Reprocess economics for a single EVE item.
func EvaluateReprocessItem(
	item ReprocessInputItem,
	baseMaterials []SDEReprocessMaterial,
	materialNames map[int32]string,
	prices map[int32]ReprocessPriceEntry,
	s ReprocessSettings,
) ReprocessItemResult {
	portion := item.PortionSize
	if portion <= 0 {
		portion = 1
	}
	isOre := IsOreOrIceItem(item.Category, item.GroupName)
	yield := EffectiveReprocessYield(s, isOre)

	rawPrice := prices[item.TypeID]
	if rawPrice.Buy <= 0 && rawPrice.Sell > 0 {
		rawPrice.Buy = rawPrice.Sell
	}
	if rawPrice.Sell <= 0 && rawPrice.Buy > 0 {
		rawPrice.Sell = rawPrice.Buy
	}

	salesTaxRate := math.Max(0, s.SalesTaxPercent) / 100.0
	brokerFeeRate := math.Max(0, s.BrokerFeePercent) / 100.0
	reproTaxRate := math.Max(0, s.ReprocessTaxPercent) / 100.0

	res := ReprocessItemResult{
		TypeID:            item.TypeID,
		Name:              item.Name,
		Category:          item.Category,
		GroupName:         item.GroupName,
		IsOre:             isOre,
		Quantity:          item.Quantity,
		PortionSize:       portion,
		EffectiveYieldPct: math.Round(yield*10000) / 100,
		RawUnitBuyISK:     RoundISK(rawPrice.Buy),
		RawUnitSellISK:    RoundISK(rawPrice.Sell),
	}

	if len(baseMaterials) == 0 {
		res.Verdict = VerdictNonReprocessable
		res.VerdictNote = "No reprocessing materials in SDE"
		res.RawImmediateNetISK = RoundISK(float64(item.Quantity) * rawPrice.Buy * (1.0 - salesTaxRate))
		res.RawListingNetISK = RoundISK(float64(item.Quantity) * rawPrice.Sell * (1.0 - salesTaxRate - brokerFeeRate))
		res.ActiveRawISK = selectActiveRaw(res, s.PricingMode)
		res.BestISK = res.ActiveRawISK
		return res
	}

	batches := item.Quantity / int64(portion)
	leftover := item.Quantity % int64(portion)
	processedQty := batches * int64(portion)

	res.Batches = batches
	res.ProcessedQty = processedQty
	res.LeftoverQty = leftover

	if batches <= 0 {
		res.Verdict = VerdictInsufficientBatch
		res.VerdictNote = "Quantity below minimum reprocessing portion size"
		res.RawImmediateNetISK = RoundISK(float64(item.Quantity) * rawPrice.Buy * (1.0 - salesTaxRate))
		res.RawListingNetISK = RoundISK(float64(item.Quantity) * rawPrice.Sell * (1.0 - salesTaxRate - brokerFeeRate))
		res.ActiveRawISK = selectActiveRaw(res, s.PricingMode)
		res.BestISK = res.ActiveRawISK
		return res
	}

	// Compare strictly on the reprocessable quantity (processedQty) so leftovers don't skew the verdict
	res.RawImmediateNetISK = RoundISK(float64(processedQty) * rawPrice.Buy * (1.0 - salesTaxRate))
	res.RawListingNetISK = RoundISK(float64(processedQty) * rawPrice.Sell * (1.0 - salesTaxRate - brokerFeeRate))

	outputs := make([]ReprocessOutputLine, 0, len(baseMaterials))
	var outBuyGross, outSellGross float64

	for _, bm := range baseMaterials {
		outQty := int64(math.Floor(float64(batches) * float64(bm.Quantity) * yield))
		if outQty <= 0 {
			continue
		}
		mp := prices[bm.MaterialTypeID]
		if mp.Buy <= 0 && mp.Sell > 0 {
			mp.Buy = mp.Sell
		}
		if mp.Sell <= 0 && mp.Buy > 0 {
			mp.Sell = mp.Buy
		}
		totBuy := RoundISK(float64(outQty) * mp.Buy)
		totSell := RoundISK(float64(outQty) * mp.Sell)
		outBuyGross += totBuy
		outSellGross += totSell

		matName := materialNames[bm.MaterialTypeID]
		if matName == "" {
			matName = "Material"
		}
		outputs = append(outputs, ReprocessOutputLine{
			MaterialTypeID:    bm.MaterialTypeID,
			MaterialName:      matName,
			BaseQtyPerPortion: bm.Quantity,
			OutputQty:         outQty,
			UnitBuyISK:        RoundISK(mp.Buy),
			UnitSellISK:       RoundISK(mp.Sell),
			TotalBuyISK:       totBuy,
			TotalSellISK:      totSell,
		})
	}
	res.Outputs = outputs

	// Reprocessing station tax applies to the gross value of produced materials
	taxBase := outSellGross
	if taxBase <= 0 {
		taxBase = outBuyGross
	}
	reproTax := RoundISK(taxBase * reproTaxRate)
	res.ReprocessTaxISK = reproTax

	res.ReprocessImmediateISK = RoundISK(outBuyGross*(1.0-salesTaxRate) - reproTax)
	res.ReprocessListingISK = RoundISK(outSellGross*(1.0-salesTaxRate-brokerFeeRate) - reproTax)
	// Self-Manufacturing mode: you consume the minerals yourself (saving Sell Order purchase cost, zero Sales Tax / Broker Fee)
	res.ReprocessSelfMfgISK = RoundISK(outSellGross - reproTax)

	res.ActiveRawISK = selectActiveRaw(res, s.PricingMode)
	res.ActiveReprocessISK = selectActiveReprocess(res, s.PricingMode)

	delta := RoundISK(res.ActiveReprocessISK - res.ActiveRawISK)
	res.DeltaISK = delta
	if res.ActiveRawISK > 0 {
		res.DeltaPct = math.Round((delta/res.ActiveRawISK)*1000) / 10
	} else if res.ActiveReprocessISK > 0 {
		res.DeltaPct = 100.0
	}

	switch {
	case res.ActiveRawISK <= 0 && res.ActiveReprocessISK <= 0:
		res.Verdict = VerdictEqual
		res.BestISK = 0
		res.VerdictNote = "No market price available"
	case math.Abs(res.DeltaPct) < 2.0 && res.ActiveRawISK > 0:
		res.Verdict = VerdictEqual
		res.BestISK = math.Max(res.ActiveRawISK, res.ActiveReprocessISK)
		res.VerdictNote = "Nearly identical (<2% difference) — selling raw is simpler"
	case delta > 0:
		res.Verdict = VerdictReprocess
		res.BestISK = res.ActiveReprocessISK
		if s.PricingMode == ReprocessModeSelfMfg {
			res.VerdictNote = "Reprocess & use minerals for Manufacturing to save ISK"
		} else {
			res.VerdictNote = "Reprocess and sell minerals for higher net ISK"
		}
	default:
		res.Verdict = VerdictSellRaw
		res.BestISK = res.ActiveRawISK
		res.VerdictNote = "Sell raw — reprocessing loses ISK at current yield"
	}

	return res
}

func selectActiveRaw(res ReprocessItemResult, mode ReprocessPricingMode) float64 {
	switch mode {
	case ReprocessModeSellOrder:
		return res.RawListingNetISK
	case ReprocessModeSelfMfg:
		if res.RawListingNetISK > 0 {
			return res.RawListingNetISK
		}
		return res.RawImmediateNetISK
	default:
		return res.RawImmediateNetISK
	}
}

func selectActiveReprocess(res ReprocessItemResult, mode ReprocessPricingMode) float64 {
	switch mode {
	case ReprocessModeSellOrder:
		return res.ReprocessListingISK
	case ReprocessModeSelfMfg:
		return res.ReprocessSelfMfgISK
	default:
		return res.ReprocessImmediateISK
	}
}

// AggregateReprocessResult rolls up totals and sums mineral outputs for all items where Reprocess wins.
func AggregateReprocessResult(hub TradeHub, s ReprocessSettings, items []ReprocessItemResult, skippedBPCs int, unmatched []string, sdeCount int) *ReprocessAnalysisResult {
	res := &ReprocessAnalysisResult{
		Hub:                   hub,
		Settings:              s,
		Items:                 items,
		UnmatchedLines:        unmatched,
		SkippedBPCs:           skippedBPCs,
		SDEReprocessItemCount: sdeCount,
	}

	matAgg := make(map[int32]*ReprocessOutputLine)
	for _, it := range items {
		res.TotalRawISK += it.ActiveRawISK
		if it.Verdict == VerdictReprocess || it.Verdict == VerdictSellRaw || it.Verdict == VerdictEqual {
			res.TotalReprocessISK += it.ActiveReprocessISK
		} else {
			res.TotalReprocessISK += it.ActiveRawISK
		}
		res.TotalOptimalISK += it.BestISK

		switch it.Verdict {
		case VerdictReprocess:
			res.ReprocessWinsCount++
			for _, o := range it.Outputs {
				if cur, ok := matAgg[o.MaterialTypeID]; ok {
					cur.OutputQty += o.OutputQty
					cur.TotalBuyISK = RoundISK(cur.TotalBuyISK + o.TotalBuyISK)
					cur.TotalSellISK = RoundISK(cur.TotalSellISK + o.TotalSellISK)
				} else {
					cp := o
					matAgg[o.MaterialTypeID] = &cp
				}
			}
		case VerdictSellRaw:
			res.SellRawWinsCount++
		case VerdictEqual:
			res.EqualCount++
		}
	}

	res.TotalRawISK = RoundISK(res.TotalRawISK)
	res.TotalReprocessISK = RoundISK(res.TotalReprocessISK)
	res.TotalOptimalISK = RoundISK(res.TotalOptimalISK)
	res.TotalGainOverRawISK = RoundISK(res.TotalOptimalISK - res.TotalRawISK)

	aggList := make([]ReprocessOutputLine, 0, len(matAgg))
	for _, v := range matAgg {
		aggList = append(aggList, *v)
	}
	sort.Slice(aggList, func(i, j int) bool {
		return aggList[i].TotalSellISK > aggList[j].TotalSellISK
	})
	res.AggregatedOutputs = aggList

	// Sort items: Reprocess winners with biggest ISK gain first, then highest active value
	sort.SliceStable(res.Items, func(i, j int) bool {
		ri := res.Items[i].Verdict == VerdictReprocess
		rj := res.Items[j].Verdict == VerdictReprocess
		if ri != rj {
			return ri
		}
		if ri && rj {
			return res.Items[i].DeltaISK > res.Items[j].DeltaISK
		}
		return res.Items[i].BestISK > res.Items[j].BestISK
	})

	return res
}
