//go:build alela

package routes

import "net/http"

func Handle(w http.ResponseWriter, r *http.Request) {
	switch r.PostFormValue("step") {
	case "1":
		step(1)
	case "-1":
		step(-1)
	default:
		http.Error(w, "Invalid step", 422)
		return
	}
	if r.Header.Get("Accept") == "application/json" {
		w.WriteHeader(204)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
