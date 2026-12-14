package http

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"aura-forge/internal/domain"
	"aura-forge/internal/service"

	"github.com/go-chi/chi/v5"
)

// HandleTacticalPage renders the standalone fullscreen Aura Tactical Studio (/tactical).
func (h *Handlers) HandleTacticalPage(w http.ResponseWriter, r *http.Request) {
	data := h.svc.GetTacticalViewData(r.Context())
	if h.renderer != nil {
		if err := h.renderer.RenderTactical(w, r, data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	h.writeJSON(w, http.StatusOK, data)
}

// HandleTacticalShips returns local SDE ship hulls filtered by hull class & search query.
func (h *Handlers) HandleTacticalShips(w http.ResponseWriter, r *http.Request) {
	hullClass := r.URL.Query().Get("class")
	q := r.URL.Query().Get("q")
	items := h.svc.SearchTacticalShips(r.Context(), hullClass, q, 40)
	h.writeJSON(w, http.StatusOK, map[string]any{"ships": items})
}

// HandleTacticalModules returns local SDE modules/rigs/drones/charges for the active wheel slot.
func (h *Handlers) HandleTacticalModules(w http.ResponseWriter, r *http.Request) {
	slot := r.URL.Query().Get("slot")
	ammoType := strings.TrimSpace(r.URL.Query().Get("ammo_type"))
	if strings.EqualFold(slot, "charge") && ammoType != "" && ammoType != "all" {
		slot = "charge:" + strings.ToLower(ammoType)
	}
	q := r.URL.Query().Get("q")
	items := h.svc.SearchTacticalModules(r.Context(), slot, q, 48)
	h.writeJSON(w, http.StatusOK, map[string]any{"modules": items})
}

// HandleTacticalSimulate runs deterministic EVE Dogma simulation for a ShipFit payload.
func (h *Handlers) HandleTacticalSimulate(w http.ResponseWriter, r *http.Request) {
	var fit domain.ShipFit
	if err := json.NewDecoder(r.Body).Decode(&fit); err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid fitting JSON payload"})
		return
	}
	res, err := h.svc.SimulateTacticalFit(r.Context(), fit)
	if err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, res)
}

// HandleTacticalImportEFT parses an EFT clipboard dump, resolves all items concurrently, and simulates.
func (h *Handlers) HandleTacticalImportEFT(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EFT          string                    `json:"eft"`
		SkillProfile domain.SkillProfilePreset `json:"skill_profile"`
		TargetPreset string                    `json:"target_preset"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.EFT) == "" {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "please paste a valid EVE EFT fitting block"})
		return
	}
	res, err := h.svc.ImportTacticalEFT(r.Context(), req.EFT, req.SkillProfile, req.TargetPreset)
	if err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, res)
}

// HandleTacticalListFittings lists saved fittings for the current user.
func (h *Handlers) HandleTacticalListFittings(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListTacticalFittings(r.Context())
	if err != nil {
		h.writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]any{"fittings": list})
}

// HandleTacticalSaveFitting saves or updates a ShipFit in PostgreSQL.
func (h *Handlers) HandleTacticalSaveFitting(w http.ResponseWriter, r *http.Request) {
	var fit domain.ShipFit
	if err := json.NewDecoder(r.Body).Decode(&fit); err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid fitting JSON payload"})
		return
	}
	rec, err := h.svc.SaveTacticalFitting(r.Context(), fit)
	if err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, rec)
}

// HandleTacticalDeleteFitting deletes a saved fitting by ID.
func (h *Handlers) HandleTacticalDeleteFitting(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid fitting id"})
		return
	}
	if err := h.svc.DeleteTacticalFitting(r.Context(), id); err != nil {
		h.writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
}

// HandleTacticalDuel runs a second-by-second 1v1 PvP/PvE boss combat timeline simulation.
func (h *Handlers) HandleTacticalDuel(w http.ResponseWriter, r *http.Request) {
	var req domain.DuelSimRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid duel simulation payload"})
		return
	}
	res, err := h.svc.SimulateTacticalDuel(r.Context(), req)
	if err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, res)
}

// HandleTacticalNPCs returns searchable EVE Online combat NPC ships from local SDE + built-in CCP NPC catalog.
func (h *Handlers) HandleTacticalNPCs(w http.ResponseWriter, r *http.Request) {
	faction := r.URL.Query().Get("faction")
	q := r.URL.Query().Get("q")
	npcs := h.svc.SearchTacticalNPCs(r.Context(), faction, q, 40)
	h.writeJSON(w, http.StatusOK, map[string]any{"npcs": npcs})
}

// HandleTacticalListPVESites returns curated built-in multi-wave PvE sites + user-saved custom sites.
func (h *Handlers) HandleTacticalListPVESites(w http.ResponseWriter, r *http.Request) {
	sites := h.svc.ListTacticalPVESites(r.Context(), 0)
	h.writeJSON(w, http.StatusOK, map[string]any{"sites": sites})
}

// HandleTacticalSavePVESite saves a user's custom multi-wave PvE site into PostgreSQL.
func (h *Handlers) HandleTacticalSavePVESite(w http.ResponseWriter, r *http.Request) {
	var rec domain.PVESiteRecord
	if err := json.NewDecoder(r.Body).Decode(&rec); err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid PvE site JSON payload"})
		return
	}
	saved, err := h.svc.SaveTacticalPVESite(r.Context(), rec)
	if err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]any{"site": saved})
}

// HandleTacticalDeletePVESite deletes a user-owned custom PvE site from PostgreSQL.
func (h *Handlers) HandleTacticalDeletePVESite(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid site id"})
		return
	}
	if err := h.svc.DeleteTacticalPVESite(r.Context(), id); err != nil {
		h.writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]any{"deleted": id})
}

// HandleTacticalWave runs a multi-enemy PvE / Abyssal wave room simulation.
func (h *Handlers) HandleTacticalWave(w http.ResponseWriter, r *http.Request) {
	var req domain.WaveSimRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid wave simulation payload"})
		return
	}
	res, err := h.svc.SimulateTacticalWave(r.Context(), req)
	if err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, res)
}

// HandleTacticalGank runs a High-Sec CONCORD gank survival simulation.
func (h *Handlers) HandleTacticalGank(w http.ResponseWriter, r *http.Request) {
	var req domain.GankSimRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid gank simulation payload"})
		return
	}
	res, err := h.svc.SimulateTacticalGank(r.Context(), req)
	if err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, res)
}

// HandleTacticalAIAudit runs Embedded Background AI (or deterministic fallback) structured audit on a ShipFit.
func (h *Handlers) HandleTacticalAIAudit(w http.ResponseWriter, r *http.Request) {
	var fit domain.ShipFit
	if err := json.NewDecoder(r.Body).Decode(&fit); err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid fitting JSON payload"})
		return
	}
	res, err := h.svc.AuditTacticalFit(r.Context(), fit)
	if err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, res)
}

// HandleTacticalDScan classifies a live EVE Online Directional Scanner paste locally (0 ESI calls).
func (h *Handlers) HandleTacticalDScan(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Raw string `json:"raw"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Raw) == "" {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "please paste a Directional Scanner dump from EVE Online"})
		return
	}
	res, err := domain.AnalyzeDScan(req.Raw)
	if err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, res)
}

// HandleTacticalCombatLog parses an EVE Online Gamelog combat paste deterministically (0 AI tokens).
func (h *Handlers) HandleTacticalCombatLog(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Raw string `json:"raw"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Raw) == "" {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "please paste lines from EVE Online Gamelogs/*.txt"})
		return
	}
	res, err := domain.AnalyzeCombatLog(req.Raw)
	if err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, res)
}

// HandleTacticalFlyToday downgrades Tech 2 modules into beginner-accessible Compact/Meta/T1 equivalents.
func (h *Handlers) HandleTacticalFlyToday(w http.ResponseWriter, r *http.Request) {
	var fit domain.ShipFit
	if err := json.NewDecoder(r.Body).Decode(&fit); err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid fitting JSON payload"})
		return
	}
	res, err := h.svc.AdaptFitToFlyToday(r.Context(), fit)
	if err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, res)
}

// HandleEmbeddedDailyStrip hydrates the non-blocking Dashboard Daily Action Strip via HTMX.
func (h *Handlers) HandleEmbeddedDailyStrip(w http.ResponseWriter, r *http.Request) {
	strip := h.svc.GetDashboardDailyStrip(r.Context())
	if h.renderer != nil {
		if err := h.renderer.RenderDashboardDailyStrip(w, r, strip); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	h.writeJSON(w, http.StatusOK, strip)
}

// HandleTacticalCompareFits simulates two fittings concurrently for side-by-side comparison.
func (h *Handlers) HandleTacticalCompareFits(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FitA domain.ShipFit `json:"fit_a"`
		FitB domain.ShipFit `json:"fit_b"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid compare payload"})
		return
	}
	res, err := h.svc.CompareTacticalFits(r.Context(), req.FitA, req.FitB)
	if err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, res)
}

// HandleTacticalAutoFit builds and live-tests PvE fit candidates against CPU/PG and Multi-Wave combat simulation.
func (h *Handlers) HandleTacticalAutoFit(w http.ResponseWriter, r *http.Request) {
	var req service.AutoFitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid auto-fit payload"})
		return
	}
	res, err := h.svc.AutoBuildAndTestPVEFit(r.Context(), req)
	if err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, res)
}

// HandleAllocatorAIPlan generates a diversified Embedded AI Weekly Manufacturing Plan draft via HTMX.
func (h *Handlers) HandleAllocatorAIPlan(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	budget := parseFloatForm(r, "budget_isk", 150_000_000)
	risk := strings.TrimSpace(r.FormValue("risk_profile"))
	draft, err := h.svc.BuildAIWeeklyPlan(r.Context(), budget, risk)
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}
	if h.renderer != nil {
		if rErr := h.renderer.RenderAIWeeklyPlanDraft(w, r, draft, errMsg); rErr != nil {
			http.Error(w, rErr.Error(), http.StatusInternalServerError)
		}
		return
	}
	h.writeJSON(w, http.StatusOK, draft)
}

// HandleTacticalItemInfo returns full EVE Dogma specs, required skills, traits, and live hub price for the Show Info popup.
func (h *Handlers) HandleTacticalItemInfo(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("id"))
	if q == "" {
		q = strings.TrimSpace(r.URL.Query().Get("q"))
	}
	if q == "" {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing item id or name"})
		return
	}
	res, err := h.svc.CompareItems(r.Context(), []string{q}, "")
	if err != nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, res)
}

// HandleTacticalSkills returns searchable EVE Online skills with CCP SDE Dogma rank, attributes, and modifiers.
func (h *Handlers) HandleTacticalSkills(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	group := strings.TrimSpace(r.URL.Query().Get("group"))
	skills, err := h.svc.SearchTacticalSkills(r.Context(), q, group, 200)
	if err != nil {
		h.writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]any{
		"count":  len(skills),
		"skills": skills,
	})
}
