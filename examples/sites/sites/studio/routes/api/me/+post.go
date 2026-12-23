//go:build alela

package routes

import (
	"github.com/LukasLow/go-alela/pkg/session"
	"net/http"
	"strconv"
)

func Handle(w http.ResponseWriter, r *http.Request) {
	s, ok := session.From(r)
	if !ok {
		http.Error(w, "Unavailable", 500)
		return
	}
	n, _ := strconv.Atoi(s.Get("visits"))
	s.Set("visits", strconv.Itoa(n+1))
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"visits":` + s.Get("visits") + `}`))
}
