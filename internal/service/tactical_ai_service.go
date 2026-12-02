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

// SimulateTacticalWave runs a multi-enemy PvE / Abyssal room wave simulation for a ShipFit.
// When req.CustomNPCs is provided, it fetches each NPC's real CCP Dogma stats in parallel via ESI (cached in PostgreSQL).
func (s *CopilotService) SimulateTacticalWave(ctx context.Context, req domain.WaveSimRequest) (*domain.WaveSimulationResult, error) {
	sim, err := s.SimulateTacticalFit(ctx, req.Fit)
	if err != nil {
		return nil, err
	}
	if len(req.CustomNPCs) == 0 {
		return domain.SimulateWaveRoom(sim, req), nil
	}

	specs := make(map[int32]*domain.ItemSpecDetail, len(req.CustomNPCs))
	if specProv, ok := s.market.(domain.ItemSpecProvider); ok && specProv != nil {
		var (
			wg  sync.WaitGroup
			mu  sync.Mutex
			sem = make(chan struct{}, 6)
		)
		seen := make(map[int32]bool, len(req.CustomNPCs))
		for _, item := range req.CustomNPCs {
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
		wg.Wait()
	}

	customEnemies := make([]domain.WaveEnemySpec, 0, len(req.CustomNPCs))
	totalBounty := 0.0
	for _, item := range req.CustomNPCs {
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
		customEnemies = append(customEnemies, enemySpec)
		totalBounty += bountyPerShip * float64(cnt)
	}
	return domain.SimulateWaveRoomWithCustomEnemies(sim, req, customEnemies, totalBounty), nil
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
