//go:build alela

package routes

import "net/http"

func Handle(w http.ResponseWriter, r *http.Request) {
	if _, err := snapshot(); err != nil {
		http.Error(w, "Arbeitsbereich konnte nicht geladen werden.", http.StatusServiceUnavailable)
		return
	}
	events.ServeHTTP(w, r)
}
