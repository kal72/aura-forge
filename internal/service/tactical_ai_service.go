package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"aura-forge/internal/domain"

	"golang.org/x/sync/singleflight"
)

var tacticalAISingleflight singleflight.Group

// SimulateTacticalDuel runs a second-by-second 1v1, Fit-vs-Fit, or PvE boss combat timeline simulation
// with an automatic 2–46 km Optimal Engagement Sweet-Spot sweep.
func (s *CopilotService) SimulateTacticalDuel(ctx context.Context, req domain.DuelSimRequest) (*domain.DuelSimulationResult, error) {
	hasCustomEnemy := req.OpponentFit != nil || strings.TrimSpace(req.OpponentEFT) != ""

	var (
		pilotSim, enemySim *domain.FitSimulationResult
		pilotErr, enemyErr error
		wg                 sync.WaitGroup
	)

	wg.Add(1)
	go func() {
		defer wg.Done()
		pilotSim, pilotErr = s.SimulateTacticalFit(ctx, req.Fit)
	}()

	if hasCustomEnemy {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if strings.TrimSpace(req.OpponentEFT) != "" {
				enemySim, enemyErr = s.ImportTacticalEFT(ctx, req.OpponentEFT, req.Fit.SkillProfile, req.Fit.TargetPreset)
			} else if req.OpponentFit != nil {
				enemySim, enemyErr = s.SimulateTacticalFit(ctx, *req.OpponentFit)
			}
		}()
	}

	wg.Wait()
	if pilotErr != nil {
		return nil, pilotErr
	}
	if enemyErr != nil {
		return nil, fmt.Errorf("opponent fit simulation failed: %w", enemyErr)
	}

	req.IncludeSweep = true
	return domain.SimulateDuelTimelineWithEnemy(pilotSim, enemySim, req), nil
}

// SimulateTacticalWave runs a multi-enemy or chained multi-wave PvE / Abyssal simulation for a ShipFit.
// Supports:
//   - req.SiteKey: Curated built-in multi-wave EVE PvE sites (real CCP NPC TypeIDs)
//   - req.CustomWaves: User-created or saved multi-wave sites (real CCP NPC TypeIDs)
//   - req.CustomNPCs: Single-wave real CCP NPC list
//
// All NPC Dogma attributes (HP, Resists, DPS, EWAR, Bounty ISK) are loaded in parallel via ESI (cached in PostgreSQL).
func (s *CopilotService) SimulateTacticalWave(ctx context.Context, req domain.WaveSimRequest) (*domain.WaveSimulationResult, error) {
	sim, err := s.SimulateTacticalFit(ctx, req.Fit)
	if err != nil {
		return nil, err
	}

	var (
		siteName string
		waves    []domain.PVESiteWave
	)
	if len(req.CustomWaves) > 0 {
		siteName = "Custom Multi-Wave Site"
		waves = req.CustomWaves
	} else if strings.TrimSpace(req.SiteKey) != "" {
		if site, ok := domain.LookupCuratedPVESite(req.SiteKey); ok {
			siteName = site.Name
			waves = site.Waves
			if req.RangeKM <= 0 {
				req.RangeKM = site.DefaultRangeKM
			}
		}
	} else if len(req.CustomNPCs) > 0 {
		siteName = fmt.Sprintf("Custom CCP SDE Wave (%d ship types)", len(req.CustomNPCs))
		waves = []domain.PVESiteWave{{WaveNumber: 1, Label: "Wave 1", NPCs: req.CustomNPCs}}
	}

	if len(waves) == 0 {
		res := domain.SimulateWaveRoom(sim, req)
		var walletISK float64
		if settings, sErr := s.GetSettings(ctx); sErr == nil && settings != nil {
			_, availCap, _ := s.resolveProfileAndCapital(ctx, *settings)
			walletISK = availCap
		}
		domain.ApplyWaveFarmROI(res, walletISK)
		return res, nil
	}

	// Collect all unique NPC TypeIDs across all waves and fetch their CCP Dogma stats in parallel (cached in PostgreSQL esi_cache)
	specs := make(map[int32]*domain.ItemSpecDetail, 12)
	if specProv, ok := s.market.(domain.ItemSpecProvider); ok && specProv != nil {
		var (
			wg   sync.WaitGroup
			mu   sync.Mutex
			sem  = make(chan struct{}, 6)
			seen = make(map[int32]bool, 12)
		)
		for _, w := range waves {
			for _, item := range w.NPCs {
				if item.TypeID <= 0 || seen[item.TypeID] {
					continue
				}
				seen[item.TypeID] = true
				wg.Add(1)
				go func(id int32) {
					defer wg.Done()
					select {
					case sem <- struct{}{}:
						defer func() { <-sem }()
					case <-ctx.Done():
						return
					}
					if sp, sErr := specProv.GetItemSpecs(ctx, id); sErr == nil && sp != nil {
						mu.Lock()
						specs[id] = sp
						mu.Unlock()
					}
				}(item.TypeID)
			}
		}
		wg.Wait()
	}

	resolvedWaves := make([][]domain.WaveEnemySpec, 0, len(waves))
	waveLabels := make([]string, 0, len(waves))
	totalBounty := 0.0
	for wi, w := range waves {
		if len(w.NPCs) == 0 {
			continue
		}
		batch := make([]domain.WaveEnemySpec, 0, len(w.NPCs))
		for _, item := range w.NPCs {
			cnt := item.Count
			if cnt <= 0 {
				cnt = 1
			}
			if cnt > 20 {
				cnt = 20
			}
			sp := specs[item.TypeID]
			if sp == nil {
				sp = &domain.ItemSpecDetail{TypeID: item.TypeID, Name: item.Name}
			}
			enemySpec, bountyPerShip := domain.NPCSpecToWaveEnemy(sp, cnt)
			batch = append(batch, enemySpec)
			totalBounty += bountyPerShip * float64(cnt)
		}
		if len(batch) > 0 {
			resolvedWaves = append(resolvedWaves, batch)
			lbl := strings.TrimSpace(w.Label)
			if lbl == "" {
				lbl = fmt.Sprintf("Wave %d", wi+1)
			}
			waveLabels = append(waveLabels, lbl)
		}
	}
	var res *domain.WaveSimulationResult
	if len(resolvedWaves) == 0 {
		res = domain.SimulateWaveRoom(sim, req)
	} else {
		res = domain.SimulateMultiWaveSite(sim, req, siteName, waveLabels, resolvedWaves, totalBounty)
	}
	var walletISK float64
	if settings, sErr := s.GetSettings(ctx); sErr == nil && settings != nil {
		_, availCap, _ := s.resolveProfileAndCapital(ctx, *settings)
		walletISK = availCap
	}
	domain.ApplyWaveFarmROI(res, walletISK)
	return res, nil
}

// SimulateTacticalGank runs a High-Sec CONCORD gank survival check for a ShipFit.
func (s *CopilotService) SimulateTacticalGank(ctx context.Context, req domain.GankSimRequest) (*domain.GankSurvivalResult, error) {
	sim, err := s.SimulateTacticalFit(ctx, req.Fit)
	if err != nil {
		return nil, err
	}
	return domain.SimulateHighSecGank(sim, req), nil
}

// AuditTacticalFit evaluates a ShipFit using Embedded Background AI (strict JSON schema + PostgreSQL cache + singleflight),
// falling back seamlessly to deterministic Dogma auditing when AI is disabled or unreachable.
func (s *CopilotService) AuditTacticalFit(ctx context.Context, fit domain.ShipFit) (*domain.TacticalAuditResult, error) {
	sim, err := s.SimulateTacticalFit(ctx, fit)
	if err != nil {
		return nil, err
	}
	fallback := domain.BuildDeterministicTacticalAudit(sim)

	if s.aiProvider == nil || !s.aiProvider.IsEnabled() {
		return fallback, nil
	}

	ctxHash := computeTacticalAuditHash(sim)
	const featureKey = "tactical_fit_audit"

	// 1. Check PostgreSQL structured JSON cache first (0 tokens on cache hit)
	if s.tacticalRepo != nil {
		if raw, hit, cErr := s.tacticalRepo.GetAICache(ctx, featureKey, ctxHash); cErr == nil && hit && len(raw) > 0 {
			var cached domain.TacticalAuditResult
			if json.Unmarshal(raw, &cached) == nil && cached.Grade != "" {
				cached.Source = "ai_cached"
				return &cached, nil
			}
		}
	}

	// 2. Deduplicate concurrent identical audit requests via singleflight
	val, sfErr, _ := tacticalAISingleflight.Do(ctxHash, func() (any, error) {
		aiCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
		defer cancel()

		prompt := buildTacticalAuditPrompt(sim)
		resp, err := s.aiProvider.ChatCompletion(aiCtx, domain.AIChatRequest{
			Temperature: 0.25,
			MaxTokens:   700,
			Messages: []domain.AIChatMessage{
				{
					Role: "system",
					Content: `You are Aura Tactical, an elite EVE Online ship-fitting and combat strategist helping a beginner pilot fly safely and profitably.
Respond ONLY with valid raw JSON (no markdown fences, no prose outside JSON) matching this exact schema:
{
  "grade": "S|A|B|C|RISK",
  "summary": "1 concise sentence summarizing survivability and combat role",
  "weaknesses": ["max 3 crisp bullet strings"],
  "recommended_swaps": [
    {
      "slot_kind": "high|mid|low|rig",
      "current_module": "exact name of current module or Open Slot",
      "suggested_module": "exact official EVE Online module name",
      "impact_badge": "short impact e.g. +24% EHP or Cap Stable",
      "reason": "1 short beginner-friendly sentence"
    }
  ],
  "playbook": {
    "pre_warp": "1 short step",
    "positioning": "1 short step with km range",
    "threat_priority": "1 short step",
    "disengage_trigger": "1 short step with % threshold"
  }
}`,
				},
				{Role: "user", Content: prompt},
			},
		})
		if err != nil || resp == nil || strings.TrimSpace(resp.Content) == "" {
			return fallback, nil
		}

		parsed, ok := parseTacticalAuditJSON(resp.Content)
		if !ok {
			return fallback, nil
		}
		parsed.Source = "ai_live"

		// Resolve official TypeIDs for suggested swaps so 1-click "Apply Swap" works directly on the Orbital Wheel
		for i := range parsed.RecommendedSwaps {
			if parsed.RecommendedSwaps[i].SuggestedModule != "" {
				if tid, rErr := s.resolveCompareQueryTypeID(aiCtx, parsed.RecommendedSwaps[i].SuggestedModule); rErr == nil && tid > 0 {
					parsed.RecommendedSwaps[i].SuggestedTypeID = tid
				}
			}
		}

		if s.tacticalRepo != nil {
			if payload, mErr := json.Marshal(parsed); mErr == nil {
				_ = s.tacticalRepo.SaveAICache(aiCtx, featureKey, ctxHash, resp.ModelUsed, payload, 6*time.Hour)
			}
		}
		return parsed, nil
	})
	if sfErr != nil {
		return fallback, nil
	}
	if res, ok := val.(*domain.TacticalAuditResult); ok && res != nil {
		return res, nil
	}
	return fallback, nil
}

func computeTacticalAuditHash(sim *domain.FitSimulationResult) string {
	parts := make([]string, 0, len(sim.Fit.Modules)+4)
	parts = append(parts,
		fmt.Sprintf("ship:%d", sim.Fit.ShipTypeID),
		"skill:"+string(sim.Fit.SkillProfile),
		"target:"+sim.TargetFaction.Key,
	)
	for _, m := range sim.Fit.Modules {
		parts = append(parts, fmt.Sprintf("%s:%d:%s", m.SlotKind, m.TypeID, m.State))
	}
	sort.Strings(parts[3:])
	sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(sum[:])
}

func buildTacticalAuditPrompt(sim *domain.FitSimulationResult) string {
	var mods []string
	for _, m := range sim.Fit.Modules {
		mods = append(mods, fmt.Sprintf("[%s] %s (%s)", m.SlotKind, m.Name, m.State))
	}
	return fmt.Sprintf(
		"Ship: %s (%s) | Skill Profile: %s | Target Faction: %s (Benchmark %.0f DPS, EWAR: %s)\n"+
			"CPU: %.1f/%.0f tf (%.0f%%) | PG: %.1f/%.0f MW (%.0f%%) | Calib: %.0f/%.0f\n"+
			"Total EHP: %.0f | Sustained Tank: %.1f EHP/s | Cap: %s\n"+
			"Shield Resists (EM/Th/Ki/Ex): %.0f/%.0f/%.0f/%.0f%% | Armor Resists: %.0f/%.0f/%.0f/%.0f%%\n"+
			"Offense: %.1f DPS (Volley %.0f, Optimal %.1f km) | Velocity: %.0f m/s | Align: %.2fs\n"+
			"Fitted Modules: %s\n"+
			"Provide max 2 concrete module swaps that fit within CPU/PG limits and improve survivability or clear speed.",
		sim.Fit.ShipName, sim.Fit.HullClass, sim.Fit.SkillProfile,
		sim.TargetFaction.Name, sim.TargetFaction.BenchmarkDPS, sim.TargetFaction.EWARWarning,
		sim.CPU.Used, sim.CPU.Total, sim.CPU.Percent,
		sim.Powergrid.Used, sim.Powergrid.Total, sim.Powergrid.Percent,
		sim.Calibration.Used, sim.Calibration.Total,
		sim.TotalEHP, sim.SustainedTankEHPs, sim.Capacitor.FormattedTime,
		sim.Shield.Resists.EM, sim.Shield.Resists.Thermal, sim.Shield.Resists.Kinetic, sim.Shield.Resists.Explosive,
		sim.Armor.Resists.EM, sim.Armor.Resists.Thermal, sim.Armor.Resists.Kinetic, sim.Armor.Resists.Explosive,
		sim.Offense.TotalDPS, sim.Offense.AlphaVolley, sim.Offense.OptimalRangeKM,
		sim.Navigation.MaxVelocityMS, sim.Navigation.AlignTimeSeconds,
		strings.Join(mods, ", "),
	)
}

func parseTacticalAuditJSON(raw string) (*domain.TacticalAuditResult, bool) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)
	start := strings.Index(cleaned, "{")
	end := strings.LastIndex(cleaned, "}")
	if start >= 0 && end > start {
		cleaned = cleaned[start : end+1]
	}
	var out domain.TacticalAuditResult
	if err := json.Unmarshal([]byte(cleaned), &out); err != nil || out.Grade == "" {
		return nil, false
	}
	return &out, true
}

// AutoFitRequest configures the Aura AI Auto-Fit & Auto-Test engine.
type AutoFitRequest struct {
	SiteKey       string                    `json:"site_key"`
	BudgetISK     float64                   `json:"budget_isk"`
	SkillProfile  domain.SkillProfilePreset `json:"skill_profile"`
	TargetPreset  string                    `json:"target_preset"`
	PreferredShip string                    `json:"preferred_ship"`
}

// AutoFitResult returns the highest-scoring live-verified PvE fit and its wave simulation proof.
type AutoFitResult struct {
	FitSim           *domain.FitSimulationResult  `json:"fit_sim"`
	WaveSim          *domain.WaveSimulationResult `json:"wave_sim"`
	CandidatesTested int                          `json:"candidates_tested"`
	Source           string                       `json:"source"`
	Rationale        string                       `json:"rationale"`
}

// AutoBuildAndTestPVEFit builds candidate PvE fittings (from Starter Doctrines, Saved Fits,
// Fly-Today Meta downgrades, and an optional live Aura AI EFT candidate), tests every candidate
// concurrently against the CPU/PG Fitting Simulator and Multi-Wave Combat Simulator, and returns
// the winning verified build.
func (s *CopilotService) AutoBuildAndTestPVEFit(ctx context.Context, req AutoFitRequest) (*AutoFitResult, error) {
	siteKey := strings.TrimSpace(req.SiteKey)
	if siteKey == "" {
		siteKey = "hs_anomaly"
	}
	budget := req.BudgetISK
	if budget <= 0 {
		budget = 50_000_000
	}
	skillProfile := req.SkillProfile
	if skillProfile == "" {
		skillProfile = domain.SkillProfileIntermediate
	}

	type candidate struct {
		source string
		fit    domain.ShipFit
	}

	candidates := make([]candidate, 0, 16)
	seenNames := make(map[string]bool)
	addCand := func(src string, f domain.ShipFit) {
		if f.ShipTypeID <= 0 && strings.TrimSpace(f.ShipName) == "" {
			return
		}
		if strings.EqualFold(f.Tag, "Hauling") {
			return
		}
		f.SkillProfile = skillProfile
		if req.TargetPreset != "" {
			f.TargetPreset = req.TargetPreset
		}
		key := strings.ToLower(strings.TrimSpace(f.Name)) + "|" + src
		if seenNames[key] {
			return
		}
		seenNames[key] = true
		candidates = append(candidates, candidate{source: src, fit: f})
	}

	// 1. Starter Doctrines (combat/PvE hulls)
	for _, pr := range BuiltInTacticalPresets() {
		addCand("doctrine", pr.Fit)
	}

	// 2. User's Saved Fittings (up to 6 most recent non-hauling fits)
	if saved, err := s.ListTacticalFittings(ctx); err == nil {
		added := 0
		for _, sf := range saved {
			if added >= 6 {
				break
			}
			addCand("saved_fit", sf.Fit)
			added++
		}
	}

	// 3. Optional Aura AI custom EFT candidate (bounded 18s timeout so UI stays snappy)
	if s.aiProvider != nil && s.aiProvider.IsEnabled() {
		aiCtx, cancel := context.WithTimeout(ctx, 18*time.Second)
		siteDesc := siteKey
		if site, ok := domain.LookupCuratedPVESite(siteKey); ok {
			siteDesc = fmt.Sprintf("%s (%s, Category: %s)", site.Name, site.Faction, site.Category)
		}
		shipHint := ""
		if strings.TrimSpace(req.PreferredShip) != "" {
			shipHint = fmt.Sprintf(" Preferred ship: %s.", strings.TrimSpace(req.PreferredShip))
		}
		resp, err := s.aiProvider.ChatCompletion(aiCtx, domain.AIChatRequest{
			Temperature: 0.2,
			MaxTokens:   500,
			Messages: []domain.AIChatMessage{
				{
					Role:    "system",
					Content: "You are an expert EVE Online ship fitter. Output ONLY a valid EFT fitting block (starting with [Ship Name, Fit Name]) with real official EVE module and drone names, no markdown fences, no commentary.",
				},
				{
					Role: "user",
					Content: fmt.Sprintf("Build a beginner-safe, cap-stable PvE fit for site: %s. Max total budget: %.0f ISK. Skill profile: %s.%s Keep CPU and Powergrid under 100%%.",
						siteDesc, budget, string(skillProfile), shipHint),
				},
			},
		})
		cancel()
		if err == nil && resp != nil && strings.TrimSpace(resp.Content) != "" {
			rawEFT := strings.TrimSpace(resp.Content)
			rawEFT = strings.TrimPrefix(rawEFT, "```")
			rawEFT = strings.TrimSuffix(rawEFT, "```")
			if parsed, pErr := s.ImportTacticalEFT(ctx, strings.TrimSpace(rawEFT), skillProfile, req.TargetPreset); pErr == nil && parsed != nil {
				addCand("ai_generated", parsed.Fit)
			}
		}
	}

	if len(candidates) == 0 {
		return nil, fmt.Errorf("no candidate fits available to test")
	}

	// 4. Evaluate all candidates concurrently (bounded semaphore = 4)
	type evalResult struct {
		source  string
		fitSim  *domain.FitSimulationResult
		waveSim *domain.WaveSimulationResult
		score   float64
	}

	results := make([]evalResult, 0, len(candidates)+4)
	var (
		wg  sync.WaitGroup
		mu  sync.Mutex
		sem = make(chan struct{}, 4)
	)

	evaluate := func(cand candidate) {
		defer wg.Done()
		sem <- struct{}{}
		defer func() { <-sem }()

		fitSim, err := s.SimulateTacticalFit(ctx, cand.fit)
		if err != nil || fitSim == nil {
			return
		}

		// If overloaded or over-budget, also try a Fly-Today Meta/T1 downgrade automatically
		testFit := cand.fit
		testSim := fitSim
		overloaded := fitSim.CPU.Overloaded || fitSim.Powergrid.Overloaded || fitSim.Calibration.Overloaded
		if overloaded || (fitSim.TotalFitCostISK > budget && budget > 0) {
			if adapted, aErr := s.AdaptFitToFlyToday(ctx, cand.fit); aErr == nil && adapted != nil && adapted.Simulation != nil {
				ad := adapted.Simulation
				adOver := ad.CPU.Overloaded || ad.Powergrid.Overloaded || ad.Calibration.Overloaded
				if !adOver && (overloaded || ad.TotalFitCostISK < fitSim.TotalFitCostISK) {
					testFit = ad.Fit
					testSim = ad
					cand.source = cand.source + "+fly_today"
				}
			}
		}

		waveSim, wErr := s.SimulateTacticalWave(ctx, domain.WaveSimRequest{
			Fit:         testFit,
			SiteKey:     siteKey,
			ScenarioKey: siteKey,
			Priority:    "ewar_first",
		})
		if wErr != nil || waveSim == nil {
			return
		}

		// Score candidate: prioritize CLEAR > No Overload > Within Budget > Grade > Survival & Farm Speed
		score := 0.0
		if strings.EqualFold(waveSim.Verdict, "CLEAR") {
			score += 10000
		}
		if !testSim.CPU.Overloaded && !testSim.Powergrid.Overloaded && !testSim.Calibration.Overloaded {
			score += 5000
		}
		if testSim.TotalFitCostISK > 0 && testSim.TotalFitCostISK <= budget {
			score += 3000
		} else if testSim.TotalFitCostISK > budget {
			overRatio := (testSim.TotalFitCostISK - budget) / budget
			score -= overRatio * 1500
		}
		if strings.TrimSpace(req.PreferredShip) != "" &&
			strings.Contains(strings.ToLower(testSim.Fit.ShipName), strings.ToLower(strings.TrimSpace(req.PreferredShip))) {
			score += 1200
		}
		switch testSim.ReadinessGrade {
		case "S":
			score += 500
		case "A":
			score += 350
		case "B":
			score += 200
		case "C":
			score += 50
		}
		score += waveSim.RemainingHPPct * 3.0
		if waveSim.EstISKPerHour > 0 {
			score += waveSim.EstISKPerHour / 1_000_000.0 * 4.0
		}
		if waveSim.ClearTimeSec > 0 {
			score += 600.0 / (float64(waveSim.ClearTimeSec) + 30.0) * 100.0
		}
		if testSim.Capacitor.Stable {
			score += 150
		}

		mu.Lock()
		results = append(results, evalResult{
			source:  cand.source,
			fitSim:  testSim,
			waveSim: waveSim,
			score:   score,
		})
		mu.Unlock()
	}

	for _, c := range candidates {
		wg.Add(1)
		go evaluate(c)
	}
	wg.Wait()

	if len(results) == 0 {
		return nil, fmt.Errorf("failed to simulate any candidate fit for site %s", siteKey)
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})
	best := results[0]

	sourceLabel := "Doctrine Verified"
	if strings.HasPrefix(best.source, "ai_generated") {
		sourceLabel = "Aura AI Verified"
	} else if strings.HasPrefix(best.source, "saved_fit") {
		sourceLabel = "Saved Fit Verified"
	}
	if strings.Contains(best.source, "fly_today") {
		sourceLabel += " (Meta Downgraded)"
	}

	budgetNote := "within your ISK budget"
	if best.fitSim.TotalFitCostISK > budget {
		budgetNote = fmt.Sprintf("slightly above your %.0fM ISK target (cheapest viable hull that clears safely)", budget/1_000_000.0)
	}
	overloadNote := "Zero CPU/Powergrid overload"
	if best.fitSim.CPU.Overloaded || best.fitSim.Powergrid.Overloaded {
		overloadNote = "Minor fitting overload detected — consider raising CPU/PG skills"
	}
	rationale := fmt.Sprintf(
		"%s (%s) ranked #1 out of %d live-tested fits: %s, %s, verdict %s in %ds with %.0f%% remaining HP.",
		best.fitSim.Fit.Name,
		best.fitSim.Fit.ShipName,
		len(results),
		overloadNote,
		budgetNote,
		best.waveSim.Verdict,
		best.waveSim.ClearTimeSec,
		best.waveSim.RemainingHPPct,
	)

	return &AutoFitResult{
		FitSim:           best.fitSim,
		WaveSim:          best.waveSim,
		CandidatesTested: len(results),
		Source:           sourceLabel,
		Rationale:        rationale,
	}, nil
}
