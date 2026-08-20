package httpapi

import (
	"net/http"
	"strconv"
)

func (a *API) dashboard(w http.ResponseWriter, r *http.Request) {
	summary, err := a.service.SystemSummary(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	limit := 10
	if value := r.URL.Query().Get("limit"); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			limit = parsed
		}
	}
	runs, err := a.service.RecentRuns(r.Context(), limit)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"summary": summary, "recent_runs": runs})
}

func (a *API) runReport(w http.ResponseWriter, r *http.Request) {
	summary, err := a.service.RunSummary(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	deliveries, err := a.service.Deliveries(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"summary": summary, "deliveries": deliveries})
}

func (a *API) audienceReport(w http.ResponseWriter, r *http.Request) {
	summary, err := a.service.AudienceSummary(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}
