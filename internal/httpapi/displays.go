package httpapi

import (
	"net/http"

	"github.com/joinName177/beaconline-publish-control/internal/service"
)

type registerDisplayRequest struct {
	Name       string `json:"name"`
	AudienceID string `json:"audience_id"`
}

func (a *API) registerDisplay(w http.ResponseWriter, r *http.Request) {
	var request registerDisplayRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	display, err := a.service.RegisterDisplay(r.Context(), service.RegisterDisplayInput{
		Name: request.Name, AudienceID: request.AudienceID, Actor: actor(r),
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, display)
}
