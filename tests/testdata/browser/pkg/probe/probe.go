package probe

import (
	"github.com/LukasLow/go-alela/pkg/live"
	"net/http"
	"os"
	"sync/atomic"
)

var streams, saves atomic.Int32

func Events(w http.ResponseWriter, r *http.Request) {
	streams.Add(1)
	defer streams.Add(-1)
	live.New(map[string]string{"state": "connected"}).ServeHTTP(w, r)
}
func Save(w http.ResponseWriter, r *http.Request) {
	if r.PostFormValue("name") != "élan & go" || r.PostFormValue("action") != "save" {
		http.Error(w, "form mismatch", 400)
		return
	}
	saves.Add(1)
	w.WriteHeader(204)
}
func Result(w http.ResponseWriter, r *http.Request) {
	msg := r.PostFormValue("message")
	if msg == "ok" && (streams.Load() != 0 || saves.Load() != 3) {
		http.Error(w, "waiting for cleanup", 409)
		return
	}
	if err := os.WriteFile("browser-result", []byte(msg), 0600); err != nil {
		http.Error(w, err.Error(), 500)
	}
}
