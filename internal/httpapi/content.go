package httpapi

import (
	"net/http"

	"github.com/joinName177/beaconline-publish-control/internal/model"
	"github.com/joinName177/beaconline-publish-control/internal/service"
)

type createContentRequest struct {
	Title string            `json:"title"`
	Body  string            `json:"body"`
	Kind  model.ContentKind `json:"kind"`
}

func (a *API) createContent(w http.ResponseWriter, r *http.Request) {
	var request createContentRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	content, err := a.service.CreateContent(r.Context(), service.CreateContentInput{
		Title: request.Title, Body: request.Body, Kind: request.Kind, Owner: actor(r),
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, content)
}

func (a *API) listContent(w http.ResponseWriter, r *http.Request) {
	items, err := a.service.ListContent(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}
