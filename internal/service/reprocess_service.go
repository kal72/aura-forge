package service

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"aura-forge/internal/domain"
)

// EVE Online Skill TypeIDs for Reprocessing auto-fill via EVE SSO.
const (
	skillIDReprocessing           int32 = 3385
	skillIDReprocessingEfficiency int32 = 3389
	skillIDScrapmetalProcessing   int32 = 12196
	skillIDSimpleOreProcessing    int32 = 60377
	skillIDCoherentOreProcessing  int32 = 60378
	skillIDVariegatedOreProc      int32 = 60379
	skillIDComplexOreProcessing   int32 = 60380
)

// GetReprocessDefaults returns default reprocessing settings (enriched with live EVE SSO skills if connected)
// plus the count of distinct items currently loaded in sde_reprocess_materials.
func (s *CopilotService) GetReprocessDefaults(ctx context.Context) (domain.ReprocessSettings, int) {
	userSettings, _ := s.GetSettings(ctx)
	cfg := domain.DefaultReprocessSettings(userSettings)

	sdeCount := 0
	if repRepo, ok := s.sde.(domain.SDEReprocessRepository); ok && repRepo != nil {
		if c, err := repRepo.CountReprocessMaterials(ctx); err == nil {
			sdeCount = c
		}
	}

	// Auto-populate exact character reprocessing skills if EVE SSO is connected
	if s.chars != nil && s.charSync != nil {
		if skProv, ok := s.charSync.(domain.CharacterSkillsProvider); ok {
			if tok, err := s.chars.GetPrimaryToken(ctx); err == nil && tok != nil {
				if skills, _, sErr := skProv.SyncSkills(ctx, tok); sErr == nil && len(skills) > 0 {
					cfg.ReprocessingSkill = skills[skillIDReprocessing]
					cfg.EfficiencySkill = skills[skillIDReprocessingEfficiency]
					cfg.ScrapmetalSkill = skills[skillIDScrapmetalProcessing]
					bestOre := skills[skillIDSimpleOreProcessing]
					for _, id := range []int32{skillIDCoherentOreProcessing, skillIDVariegatedOreProc, skillIDComplexOreProcessing} {
						if skills[id] > bestOre {
							bestOre = skills[id]
						}
					}
					cfg.SpecificOreSkill = bestOre
					cfg.UsingSSOSkills = true
				}
			}
		}
	}

	return cfg, sdeCount
}

// ListReprocessableHangarItems returns all reprocessable items currently in the connected EVE SSO pilot's hangar
// (excluding blueprints) so the user can inspect and pick them directly in the /reprocess UI.
func (s *CopilotService) ListReprocessableHangarItems(ctx context.Context) ([]domain.ReprocessInputItem, error) {
	mode := s.GetModeInfo(ctx)
	if !mode.SSOConnected || s.chars == nil || mode.CharacterID <= 0 {
		return []domain.ReprocessInputItem{}, nil
	}
	assets, err := s.chars.ListAssets(ctx, mode.CharacterID)
	if err != nil || len(assets) == 0 {
		return []domain.ReprocessInputItem{}, err
	}
	bps, _ := s.chars.ListBlueprints(ctx, mode.CharacterID)
	bpItemIDs := make(map[int64]bool, len(bps))
	for _, bp := range bps {
		if bp.ItemID > 0 {
			bpItemIDs[bp.ItemID] = true
		}
	}

	qtyByType := make(map[int32]int64)
	for _, a := range assets {
		if a.Quantity <= 0 || a.TypeID <= 0 || bpItemIDs[a.ItemID] {
			continue
		}
		qtyByType[a.TypeID] += a.Quantity
	}
	if len(qtyByType) == 0 {
		return []domain.ReprocessInputItem{}, nil
	}

	allIDs := make([]int32, 0, len(qtyByType))
	for id := range qtyByType {
		allIDs = append(allIDs, id)
	}
	repRepo, ok := s.sde.(domain.SDEReprocessRepository)
	if !ok || repRepo == nil {
		return []domain.ReprocessInputItem{}, nil
	}
	repMap, err := repRepo.GetReprocessMaterials(ctx, allIDs)
	if err != nil || len(repMap) == 0 {
		return []domain.ReprocessInputItem{}, err
	}
	metaMap, _ := repRepo.GetTypeMetaByIDs(ctx, allIDs)

	out := make([]domain.ReprocessInputItem, 0, len(repMap))
	for id := range repMap {
		m := metaMap[id]
		if strings.EqualFold(m.Category, "Blueprint") {
			continue
		}
		name := m.Name
		if name == "" {
			name = fmt.Sprintf("Type #%d", id)
		}
		portion := m.PortionSize
		if portion <= 0 {
			portion = 1
		}
		out = append(out, domain.ReprocessInputItem{
			TypeID:      id,
			Name:        name,
			Category:    m.Category,
			GroupName:   m.GroupName,
			Quantity:    qtyByType[id],
			PortionSize: portion,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Quantity != out[j].Quantity {
			return out[i].Quantity > out[j].Quantity
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// SearchReprocessableItems searches local PostgreSQL SDE items that have reprocessing recipes.
func (s *CopilotService) SearchReprocessableItems(ctx context.Context, query, category string, limit int) ([]domain.SDEType, error) {
	repRepo, ok := s.sde.(domain.SDEReprocessRepository)
	if !ok || repRepo == nil {
		return []domain.SDEType{}, nil
	}
	return repRepo.SearchReprocessableTypes(ctx, query, category, limit)
}

// ApplySSOReprocessSkills overrides the skill levels in cfg with the connected EVE SSO pilot's live skills.
func (s *CopilotService) ApplySSOReprocessSkills(ctx context.Context, cfg domain.ReprocessSettings) domain.ReprocessSettings {
	if s.chars == nil || s.charSync == nil {
		return cfg
	}
	skProv, ok := s.charSync.(domain.CharacterSkillsProvider)
	if !ok {
		return cfg
	}
	tok, err := s.chars.GetPrimaryToken(ctx)
	if err != nil || tok == nil {
		return cfg
	}
	skills, _, sErr := skProv.SyncSkills(ctx, tok)
	if sErr != nil || len(skills) == 0 {
		return cfg
	}
	cfg.ReprocessingSkill = skills[skillIDReprocessing]
	cfg.EfficiencySkill = skills[skillIDReprocessingEfficiency]
	cfg.ScrapmetalSkill = skills[skillIDScrapmetalProcessing]
	bestOre := skills[skillIDSimpleOreProcessing]
	for _, id := range []int32{skillIDCoherentOreProcessing, skillIDVariegatedOreProc, skillIDComplexOreProcessing} {
		if skills[id] > bestOre {
			bestOre = skills[id]
		}
	}
	cfg.SpecificOreSkill = bestOre
	cfg.UsingSSOSkills = true
	return cfg
}

// AnalyzeReprocessClipboard parses pasted EVE Online inventory/cargo/ore/loot text and compares
// Sell Raw vs Reprocess net profit at the chosen Trade Hub.
func (s *CopilotService) AnalyzeReprocessClipboard(
	ctx context.Context,
	rawText string,
	hubKey string,
	cfg domain.ReprocessSettings,
) (*domain.ReprocessAnalysisResult, error) {
	parsed, skipped := domain.ParseEVEClipboard(rawText)
	if len(parsed) == 0 {
		return nil, fmt.Errorf("no items detected — paste lines from your EVE Online Inventory, Cargo, Ore Hold, or Multibuy")
	}

	resolvedByID := make(map[int32]domain.SDEType, len(parsed))
	qtyByID := make(map[int32]int64, len(parsed))
	var unresolved []domain.AppraisalParsedItem

	var typeSearcher domain.SDETypeSearchRepository
	if s.sde != nil {
		if ts, ok := s.sde.(domain.SDETypeSearchRepository); ok {
			typeSearcher = ts
		}
	}

	for _, it := range parsed {
		var matched *domain.SDEType
		if typeSearcher != nil {
			if candidates, err := typeSearcher.SearchTypes(ctx, it.Name, 8); err == nil {
				for i := range candidates {
					if strings.EqualFold(candidates[i].Name, it.Name) {
						c := candidates[i]
						matched = &c
						break
					}
				}
			}
		}
		if matched != nil {
			resolvedByID[matched.TypeID] = *matched
			qtyByID[matched.TypeID] += it.Quantity
		} else {
			unresolved = append(unresolved, it)
		}
	}

	unmatched := append([]string{}, skipped...)
	if len(unresolved) > 0 && s.market != nil {
		names := make([]string, 0, len(unresolved))
		for _, u := range unresolved {
			names = append(names, u.Name)
		}
		if idMap, err := s.market.ResolveTypeIDs(ctx, names); err == nil {
			for _, u := range unresolved {
				var tid int32
				for k, v := range idMap {
					if strings.EqualFold(k, u.Name) {
						tid = v
						break
					}
				}
				if tid > 0 {
					if _, exists := resolvedByID[tid]; !exists {
						resolvedByID[tid] = domain.SDEType{
							TypeID:      tid,
							Name:        u.Name,
							PortionSize: 1,
						}
					}
					qtyByID[tid] += u.Quantity
				} else {
					unmatched = append(unmatched, u.Name)
				}
			}
		} else {
			for _, u := range unresolved {
				unmatched = append(unmatched, u.Name)
			}
		}
	} else {
		for _, u := range unresolved {
			unmatched = append(unmatched, u.Name)
		}
	}

	if len(resolvedByID) == 0 {
		return nil, fmt.Errorf("none of the pasted lines matched a known EVE Online item")
	}

	inputs := make([]domain.ReprocessInputItem, 0, len(resolvedByID))
	skippedBPCs := 0
	for id, t := range resolvedByID {
		if strings.EqualFold(t.Category, "Blueprint") || strings.HasSuffix(strings.ToLower(t.Name), " blueprint") {
			skippedBPCs++
			continue
		}
		inputs = append(inputs, domain.ReprocessInputItem{
			TypeID:      id,
			Name:        t.Name,
			Category:    t.Category,
			GroupName:   t.GroupName,
			Quantity:    qtyByID[id],
			PortionSize: t.PortionSize,
		})
	}
	if len(inputs) == 0 {
		return nil, fmt.Errorf("only blueprints were found — blueprints cannot be reprocessed")
	}

	return s.analyzeReprocessItems(ctx, inputs, hubKey, cfg, skippedBPCs, unmatched)
}

// AnalyzeReprocessHangar evaluates all reprocessable items in the connected EVE SSO pilot's Personal Hangar,
// automatically excluding BPCs and non-reprocessable items.
func (s *CopilotService) AnalyzeReprocessHangar(
	ctx context.Context,
	hubKey string,
	cfg domain.ReprocessSettings,
) (*domain.ReprocessAnalysisResult, error) {
	mode := s.GetModeInfo(ctx)
	if !mode.SSOConnected || s.chars == nil || mode.CharacterID <= 0 {
		return nil, fmt.Errorf("connect EVE SSO first to analyze your Personal Hangar inventory")
	}

	assets, err := s.chars.ListAssets(ctx, mode.CharacterID)
	if err != nil {
		return nil, fmt.Errorf("loading hangar assets: %w", err)
	}
	if len(assets) == 0 {
		return nil, fmt.Errorf("your hangar asset cache is empty — click Sync Now (Private ESI) in Pilot Hub first")
	}

	bps, _ := s.chars.ListBlueprints(ctx, mode.CharacterID)
	bpItemIDs := make(map[int64]bool, len(bps))
	for _, bp := range bps {
		if bp.ItemID > 0 {
			bpItemIDs[bp.ItemID] = true
		}
	}

	qtyByType := make(map[int32]int64)
	skippedBPCs := 0
	for _, a := range assets {
		if a.Quantity <= 0 || a.TypeID <= 0 {
			continue
		}
		if bpItemIDs[a.ItemID] {
			skippedBPCs++
			continue
		}
		qtyByType[a.TypeID] += a.Quantity
	}

	allIDs := make([]int32, 0, len(qtyByType))
	for id := range qtyByType {
		allIDs = append(allIDs, id)
	}

	// Filter to items that actually have reprocessing outputs in sde_reprocess_materials
	repRepo, ok := s.sde.(domain.SDEReprocessRepository)
	if !ok || repRepo == nil {
		return nil, fmt.Errorf("SDE reprocessing repository is not configured")
	}
	repMap, err := repRepo.GetReprocessMaterials(ctx, allIDs)
	if err != nil {
		return nil, fmt.Errorf("loading reprocessing recipes: %w", err)
	}
	if len(repMap) == 0 {
		return nil, fmt.Errorf("no reprocessable items found in your hangar (run Settings -> Import Official CCP SDE to load full typeMaterials recipes)")
	}

	metaMap, _ := repRepo.GetTypeMetaByIDs(ctx, allIDs)

	inputs := make([]domain.ReprocessInputItem, 0, len(repMap))
	for id := range repMap {
		m := metaMap[id]
		if strings.EqualFold(m.Category, "Blueprint") {
			skippedBPCs++
			continue
		}
		name := m.Name
		if name == "" {
			name = fmt.Sprintf("Type #%d", id)
		}
		inputs = append(inputs, domain.ReprocessInputItem{
			TypeID:      id,
			Name:        name,
			Category:    m.Category,
			GroupName:   m.GroupName,
			Quantity:    qtyByType[id],
			PortionSize: m.PortionSize,
		})
	}

	return s.analyzeReprocessItems(ctx, inputs, hubKey, cfg, skippedBPCs, nil)
}

func (s *CopilotService) analyzeReprocessItems(
	ctx context.Context,
	inputs []domain.ReprocessInputItem,
	hubKey string,
	cfg domain.ReprocessSettings,
	skippedBPCs int,
	unmatched []string,
) (*domain.ReprocessAnalysisResult, error) {
	userSettings, _ := s.GetSettings(ctx)
	hub := domain.LookupTradeHub("jita")
	if userSettings != nil {
		hub = userSettings.ActiveTradeHub()
		if cfg.BrokerFeePercent <= 0 && userSettings.BrokerFeePercent > 0 {
			cfg.BrokerFeePercent = userSettings.BrokerFeePercent
		}
		if cfg.SalesTaxPercent <= 0 && userSettings.SalesTaxPercent > 0 {
			cfg.SalesTaxPercent = userSettings.SalesTaxPercent
		}
	}
	if strings.TrimSpace(hubKey) != "" {
		hub = domain.LookupTradeHub(hubKey)
	}
	if cfg.FacilityBaseYieldPct <= 0 {
		cfg.FacilityBaseYieldPct = 50.0
	}
	if cfg.PricingMode == "" {
		cfg.PricingMode = domain.ReprocessModeImmediate
	}

	inputIDs := make([]int32, 0, len(inputs))
	for _, it := range inputs {
		inputIDs = append(inputIDs, it.TypeID)
	}

	repMats := make(map[int32][]domain.SDEReprocessMaterial)
	sdeCount := 0
	if repRepo, ok := s.sde.(domain.SDEReprocessRepository); ok && repRepo != nil {
		if m, err := repRepo.GetReprocessMaterials(ctx, inputIDs); err == nil {
			repMats = m
		}
		if c, err := repRepo.CountReprocessMaterials(ctx); err == nil {
			sdeCount = c
		}
		// Ensure PortionSize, Category, and GroupName are populated from local sde_types
		if metaMap, err := repRepo.GetTypeMetaByIDs(ctx, inputIDs); err == nil {
			for i := range inputs {
				if m, exists := metaMap[inputs[i].TypeID]; exists {
					if inputs[i].Name == "" {
						inputs[i].Name = m.Name
					}
					if inputs[i].Category == "" {
						inputs[i].Category = m.Category
					}
					if inputs[i].GroupName == "" {
						inputs[i].GroupName = m.GroupName
					}
					if m.PortionSize > 0 {
						inputs[i].PortionSize = m.PortionSize
					}
				}
			}
		}
	}

	// Collect all unique output material TypeIDs
	matIDSet := make(map[int32]struct{})
	for _, list := range repMats {
		for _, m := range list {
			if m.MaterialTypeID > 0 {
				matIDSet[m.MaterialTypeID] = struct{}{}
			}
		}
	}
	matIDs := make([]int32, 0, len(matIDSet))
	for id := range matIDSet {
		matIDs = append(matIDs, id)
	}

	matNames := make(map[int32]string, len(matIDs))
	if resolver, ok := s.sde.(domain.SDETypeNameResolver); ok && resolver != nil && len(matIDs) > 0 {
		if resolved, err := resolver.GetTypeNamesByIDs(ctx, matIDs); err == nil {
			matNames = resolved
		}
	}

	// Stage 1 (Fast 0ms baseline): Global EVE market prices for ALL input & output TypeIDs
	priceBook := make(map[int32]domain.ReprocessPriceEntry, len(inputIDs)+len(matIDs))
	if gp, ok := s.market.(domain.GlobalMarketPriceProvider); ok && gp != nil {
		if list, err := gp.GetGlobalMarketPrices(ctx); err == nil {
			globalAvg := make(map[int32]float64, len(list))
			for _, p := range list {
				if p.AveragePrice > 0 {
					globalAvg[p.TypeID] = p.AveragePrice
				} else if p.AdjustedPrice > 0 {
					globalAvg[p.TypeID] = p.AdjustedPrice
				}
			}
			for _, id := range inputIDs {
				if px := globalAvg[id]; px > 0 {
					priceBook[id] = domain.ReprocessPriceEntry{Buy: px, Sell: px}
				}
			}
			for _, id := range matIDs {
				if px := globalAvg[id]; px > 0 {
					priceBook[id] = domain.ReprocessPriceEntry{Buy: px, Sell: px}
				}
			}
		}
	}

	// Stage 2 (Live Trade Hub Buy/Sell refinement — capped at top 25 items + output minerals so page stays fast)
	if s.market != nil {
		type rankedID struct {
			id  int32
			val float64
		}
		ranked := make([]rankedID, 0, len(inputs))
		for _, it := range inputs {
			ranked = append(ranked, rankedID{id: it.TypeID, val: float64(it.Quantity) * priceBook[it.TypeID].Sell})
		}
		sort.Slice(ranked, func(i, j int) bool { return ranked[i].val > ranked[j].val })

		hubFetchSet := make(map[int32]struct{}, 40)
		const maxLiveInputTypes = 25
		for i := 0; i < len(ranked) && i < maxLiveInputTypes; i++ {
			hubFetchSet[ranked[i].id] = struct{}{}
		}
		for _, id := range matIDs {
			hubFetchSet[id] = struct{}{}
		}
		hubFetchIDs := make([]int32, 0, len(hubFetchSet))
		for id := range hubFetchSet {
			hubFetchIDs = append(hubFetchIDs, id)
		}
		if livePrices, err := s.fetchHubPrices(ctx, hub, hubFetchIDs); err == nil {
			for id, jp := range livePrices {
				cur := priceBook[id]
				if jp.HighestBuy > 0 {
					cur.Buy = jp.HighestBuy
				}
				if jp.LowestSell > 0 {
					cur.Sell = jp.LowestSell
				}
				priceBook[id] = cur
			}
		}
	}

	results := make([]domain.ReprocessItemResult, 0, len(inputs))
	for _, it := range inputs {
		results = append(results, domain.EvaluateReprocessItem(it, repMats[it.TypeID], matNames, priceBook, cfg))
	}

	return domain.AggregateReprocessResult(hub, cfg, results, skippedBPCs, unmatched, sdeCount), nil
}
