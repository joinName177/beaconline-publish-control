package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/joinName177/beaconline-publish-control/internal/model"
	"github.com/joinName177/beaconline-publish-control/internal/service"
)

type scheduleRunRequest struct {
	ContentID    string
	AudienceID   string
	Priority     int
	ScheduledFor time.Time
}

type revisionRequest struct {
	Revision int64
}

func (a *API) scheduleRun(w http.ResponseWriter, r *http.Request) {
	var request scheduleRunRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	run, err := a.service.ScheduleRun(r.Context(), service.ScheduleRunInput{
		ContentID: request.ContentID, AudienceID: request.AudienceID, Priority: request.Priority,
		ScheduledFor: request.ScheduledFor, RequestedBy: actor(r),
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, run)
}

func (a *API) submitRun(w http.ResponseWriter, r *http.Request) {
	a.mutateRun(w, r, a.service.SubmitRun)
}
func (a *API) approveRun(w http.ResponseWriter, r *http.Request) {
	a.mutateRun(w, r, a.service.ApproveRun)
}

func (a *API) publishRun(w http.ResponseWriter, r *http.Request) {
	var request revisionRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	run, deliveries, err := a.service.PublishRun(r.Context(), r.PathValue("id"), request.Revision, actor(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"run": run, "deliveries": deliveries})
}

func (a *API) mutateRun(w http.ResponseWriter, r *http.Request, operation func(context.Context, string, int64, string) (model.PublicationRun, error)) {
	var request revisionRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	run, err := operation(r.Context(), r.PathValue("id"), request.Revision, actor(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, run)
}
