package httpapi

import (
	"net/http"
	"time"

	"github.com/joinName177/beaconline-publish-control/internal/model"
)

type planRequest struct {
	ContentID   string
	IncludeTags []string
	ExcludeTags []string
	Regions     []string
}

type schedulePlanRequest struct {
	planRequest
	Priority     int
	ScheduledFor time.Time
}

func (a *API) planPublication(w http.ResponseWriter, r *http.Request) {
	var request planRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	plan, err := a.service.PlanPublication(r.Context(), request.ContentID, model.TargetRule{
		IncludeTags: request.IncludeTags, ExcludeTags: request.ExcludeTags, Regions: request.Regions,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

func (a *API) schedulePlannedRuns(w http.ResponseWriter, r *http.Request) {
	var request schedulePlanRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	runs, err := a.service.SchedulePlannedRuns(r.Context(), request.ContentID, model.TargetRule{
		IncludeTags: request.IncludeTags, ExcludeTags: request.ExcludeTags, Regions: request.Regions,
	}, actor(r), request.Priority, request.ScheduledFor)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, runs)
}
