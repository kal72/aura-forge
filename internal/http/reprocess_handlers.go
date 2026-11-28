package http

import (
	"net/http"
	"strings"

	"aura-forge/internal/domain"
)

// HandleReprocessPage renders the Reprocessing & Profit Analyzer page (/reprocess).
// If ?source=hangar is provided (e.g. from Pilot Hub Inventory), it immediately analyzes the pilot's hangar.
func (h *Handlers) HandleReprocessPage(w http.ResponseWriter, r *http.Request) {
	mode := h.svc.GetModeInfo(r.Context())
	settings, _ := h.svc.GetSettings(r.Context())
	reproCfg, sdeCount := h.svc.GetReprocessDefaults(r.Context())

	var (
		initialRes *domain.ReprocessAnalysisResult
		initialErr string
	)
	if strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("source")), "hangar") {
		hubKey := strings.TrimSpace(r.URL.Query().Get("hub"))
		res, err := h.svc.AnalyzeReprocessHangar(r.Context(), hubKey, reproCfg)
		if err != nil {
			initialErr = err.Error()
		} else {
			initialRes = res
		}
	}

	if h.renderer == nil {
		h.writeJSON(w, http.StatusOK, map[string]any{
			"settings":  reproCfg,
			"sde_count": sdeCount,
			"result":    initialRes,
			"error":     initialErr,
		})
		return
	}
	_ = h.renderer.RenderReprocess(w, r, mode, *settings, reproCfg, sdeCount, initialRes, initialErr)
}

// HandleReprocessAnalyze evaluates pasted EVE items or Personal Hangar assets via HTMX.
func (h *Handlers) HandleReprocessAnalyze(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	userSettings, _ := h.svc.GetSettings(r.Context())
	source := strings.ToLower(strings.TrimSpace(r.FormValue("source")))
	rawText := strings.TrimSpace(r.FormValue("paste_text"))
	hubKey := strings.TrimSpace(r.FormValue("hub"))

	pricingMode := domain.ReprocessPricingMode(strings.TrimSpace(r.FormValue("pricing_mode")))
	switch pricingMode {
	case domain.ReprocessModeImmediate, domain.ReprocessModeSellOrder, domain.ReprocessModeSelfMfg:
	default:
		pricingMode = domain.ReprocessModeImmediate
	}

	skillMode := strings.ToLower(strings.TrimSpace(r.FormValue("skill_mode")))
	cfg := domain.ReprocessSettings{
		ReprocessingSkill:    parseIntDefault(r.FormValue("reprocessing_skill"), 5),
		EfficiencySkill:      parseIntDefault(r.FormValue("efficiency_skill"), 5),
		SpecificOreSkill:     parseIntDefault(r.FormValue("specific_ore_skill"), 4),
		ScrapmetalSkill:      parseIntDefault(r.FormValue("scrapmetal_skill"), 3),
		ImplantPercent:       parseFloatDefault(r.FormValue("implant_percent"), 0),
		FacilityBaseYieldPct: parseFloatDefault(r.FormValue("facility_base_yield_pct"), 50.0),
		ReprocessTaxPercent:  parseFloatDefault(r.FormValue("reprocess_tax_percent"), 5.0),
		BrokerFeePercent:     userSettings.BrokerFeePercent,
		SalesTaxPercent:      userSettings.SalesTaxPercent,
		PricingMode:          pricingMode,
		UsingSSOSkills:       skillMode == "sso",
	}
	if skillMode == "sso" {
		cfg = h.svc.ApplySSOReprocessSkills(r.Context(), cfg)
	}

	var (
		res *domain.ReprocessAnalysisResult
		err error
	)
	if source == "hangar" {
		res, err = h.svc.AnalyzeReprocessHangar(r.Context(), hubKey, cfg)
	} else {
		// Both "browse" (selected basket) and "clipboard" send normalized item lines in paste_text
		res, err = h.svc.AnalyzeReprocessClipboard(r.Context(), rawText, hubKey, cfg)
	}

	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}

	if h.renderer == nil {
		h.writeJSON(w, http.StatusOK, map[string]any{"result": res, "error": errMsg})
		return
	}
	_ = h.renderer.RenderReprocessResult(w, r, res, errMsg)
}

// HandleReprocessSearch returns JSON list of reprocessable items for the /reprocess Browse popup modal.
func (h *Handlers) HandleReprocessSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	cat := strings.TrimSpace(r.URL.Query().Get("category"))
	items, err := h.svc.SearchReprocessableItems(r.Context(), q, cat, 40)
	if err != nil {
		h.writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error(), "items": []any{}})
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// HandleReprocessHangarItems returns JSON list of the connected EVE SSO pilot's own reprocessable hangar items.
func (h *Handlers) HandleReprocessHangarItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListReprocessableHangarItems(r.Context())
	if err != nil {
		h.writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error(), "items": []any{}})
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
