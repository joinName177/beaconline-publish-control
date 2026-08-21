package httpapi

import (
	"net/http"

	"github.com/joinName177/beaconline-publish-control/internal/service"
)

type API struct {
	service *service.Service
	mux     *http.ServeMux
}

func New(app *service.Service) http.Handler {
	api := &API{service: app, mux: http.NewServeMux()}
	api.routes()
	return api.recover(api.mux)
}

func (a *API) routes() {
	a.mux.HandleFunc("GET /healthz", a.health)
	a.mux.HandleFunc("GET /v1/audiences", a.listAudiences)
	a.mux.HandleFunc("POST /v1/audiences", a.createAudience)
	a.mux.HandleFunc("POST /v1/displays", a.registerDisplay)
	a.mux.HandleFunc("POST /v1/content", a.createContent)
	a.mux.HandleFunc("GET /v1/content", a.listContent)
	a.mux.HandleFunc("POST /v1/runs", a.scheduleRun)
	a.mux.HandleFunc("POST /v1/runs/{id}/submit", a.submitRun)
	a.mux.HandleFunc("POST /v1/runs/{id}/approve", a.approveRun)
	a.mux.HandleFunc("POST /v1/runs/{id}/publish", a.publishRun)
	a.mux.HandleFunc("GET /v1/events", a.events)
	a.mux.HandleFunc("GET /v1/dashboard", a.dashboard)
	a.mux.HandleFunc("GET /v1/audiences/{id}/report", a.audienceReport)
	a.mux.HandleFunc("GET /v1/runs/{id}/report", a.runReport)
	a.mux.HandleFunc("POST /v1/plans", a.planPublication)
	a.mux.HandleFunc("POST /v1/plans/schedule", a.schedulePlannedRuns)
}
