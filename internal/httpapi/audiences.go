package httpapi

import (
	"net/http"

	"github.com/joinName177/beaconline-publish-control/internal/service"
)

type createAudienceRequest struct {
	Name   string   `json:"name"`
	Region string   `json:"region"`
	Tags   []string `json:"tags"`
}

func (a *API) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) createAudience(w http.ResponseWriter, r *http.Request) {
	var request createAudienceRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	audience, err := a.service.CreateAudience(r.Context(), service.CreateAudienceInput{
		Name: request.Name, Region: request.Region, Tags: request.Tags, Actor: actor(r),
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, audience)
}

func (a *API) listAudiences(w http.ResponseWriter, r *http.Request) {
	items, err := a.service.ListAudiences(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}
