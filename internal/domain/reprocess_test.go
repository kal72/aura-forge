package domain

import (
	"math"
	"testing"
)

func TestEffectiveReprocessYield_OreVsScrapmetal(t *testing.T) {
	s := ReprocessSettings{
		ReprocessingSkill:    5,
		EfficiencySkill:      5,
		SpecificOreSkill:     5,
		ScrapmetalSkill:      5,
		ImplantPercent:       4.0,
		FacilityBaseYieldPct: 50.0,
	}

	// Ore: 0.50 * 1.15 * 1.10 * 1.10 * 1.04 = 0.72358 (72.36%)
	oreYield := EffectiveReprocessYield(s, true)
	expectedOre := 0.50 * 1.15 * 1.10 * 1.10 * 1.04
	if math.Abs(oreYield-expectedOre) > 1e-6 {
		t.Fatalf("expected ore yield %.6f, got %.6f", expectedOre, oreYield)
	}

	// Scrapmetal: 0.50 * (1 + 0.02*5) = 0.55 (unaffected by rigs/implants/Reprocessing skill)
	scrapYield := EffectiveReprocessYield(s, false)
	if math.Abs(scrapYield-0.55) > 1e-6 {
		t.Fatalf("expected scrapmetal yield 0.55, got %.6f", scrapYield)
	}
}

func TestEvaluateReprocessItem_BatchFlooringLeftoverAndVerdicts(t *testing.T) {
	s := ReprocessSettings{
		ReprocessingSkill:    5,
		EfficiencySkill:      5,
		SpecificOreSkill:     4,
		ScrapmetalSkill:      3,
		FacilityBaseYieldPct: 50.0,
		ReprocessTaxPercent:  5.0,
		BrokerFeePercent:     3.0,
		SalesTaxPercent:      3.6,
		PricingMode:          ReprocessModeImmediate,
	}

	// 10,050 Veldspar (portion 100 -> 100 batches, 50 leftover)
	// Base: 400 Tritanium per 100 Veldspar
	item := ReprocessInputItem{
		TypeID:      1230,
		Name:        "Veldspar",
		Category:    "Asteroid",
		GroupName:   "Veldspar",
		Quantity:    10050,
		PortionSize: 100,
	}
	mats := []SDEReprocessMaterial{{TypeID: 1230, MaterialTypeID: 34, Quantity: 400}}
	names := map[int32]string{34: "Tritanium"}

	// Case 1: Tritanium priced high -> REPROCESS wins
	pricesHighMin := map[int32]ReprocessPriceEntry{
		1230: {Buy: 10.0, Sell: 12.0},
		34:   {Buy: 6.0, Sell: 6.5},
	}
	res := EvaluateReprocessItem(item, mats, names, pricesHighMin, s)
	if res.Batches != 100 || res.LeftoverQty != 50 || res.ProcessedQty != 10000 {
		t.Fatalf("unexpected batch split: batches=%d leftover=%d processed=%d", res.Batches, res.LeftoverQty, res.ProcessedQty)
	}
	if res.Verdict != VerdictReprocess {
		t.Fatalf("expected VerdictReprocess, got %s (raw=%.2f, repro=%.2f)", res.Verdict, res.ActiveRawISK, res.ActiveReprocessISK)
	}
	if len(res.Outputs) != 1 || res.Outputs[0].OutputQty <= 0 {
		t.Fatalf("expected 1 mineral output, got %+v", res.Outputs)
	}

	// Case 2: Raw Veldspar priced very high -> RAW wins
	pricesHighRaw := map[int32]ReprocessPriceEntry{
		1230: {Buy: 40.0, Sell: 45.0},
		34:   {Buy: 4.0, Sell: 4.5},
	}
	resRaw := EvaluateReprocessItem(item, mats, names, pricesHighRaw, s)
	if resRaw.Verdict != VerdictSellRaw {
		t.Fatalf("expected VerdictSellRaw, got %s", resRaw.Verdict)
	}

	// Case 3: Self-Manufacturing mode saves Sell Order cost (no Sales Tax / Broker Fee on minerals)
	sMfg := s
	sMfg.PricingMode = ReprocessModeSelfMfg
	resMfg := EvaluateReprocessItem(item, mats, names, pricesHighMin, sMfg)
	if resMfg.ReprocessSelfMfgISK <= resMfg.ReprocessListingISK {
		t.Fatalf("expected SelfMfg value (%.2f) > Listing value (%.2f)", resMfg.ReprocessSelfMfgISK, resMfg.ReprocessListingISK)
	}

	// Case 4: Insufficient quantity (< portion_size)
	smallItem := item
	smallItem.Quantity = 50
	resSmall := EvaluateReprocessItem(smallItem, mats, names, pricesHighMin, s)
	if resSmall.Verdict != VerdictInsufficientBatch {
		t.Fatalf("expected VerdictInsufficientBatch, got %s", resSmall.Verdict)
	}
}
