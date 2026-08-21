package httpapi

import "net/http"

func (a *API) events(w http.ResponseWriter, r *http.Request) {
	items, err := a.service.Events(r.Context(), r.URL.Query().Get("entity_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}
