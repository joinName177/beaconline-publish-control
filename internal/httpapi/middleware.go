package httpapi

import (
	"log"
	"net/http"
	"runtime/debug"
	"time"
)

func (a *API) recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		defer func() {
			if value := recover(); value != nil {
				log.Printf("panic request=%s err=%v stack=%s", r.URL.Path, value, debug.Stack())
				writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
			}
			log.Printf("method=%s path=%s duration=%s", r.Method, r.URL.Path, time.Since(started).Round(time.Millisecond))
		}()
		next.ServeHTTP(w, r)
	})
}

func actor(r *http.Request) string {
	value := r.Header.Get("X-Actor")
	if value == "" {
		return "anonymous"
	}
	return value
}
