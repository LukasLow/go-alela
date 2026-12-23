package live_test

import (
	"net/http"
	"time"

	"github.com/LukasLow/go-alela/pkg/live"
)

func ExampleUpgrade() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /echo", func(w http.ResponseWriter, r *http.Request) {
		conn, err := live.Upgrade(w, r)
		if err != nil {
			return // Upgrade writes the HTTP error for a rejected request.
		}
		defer conn.Close()
		for {
			if err := conn.SetReadDeadline(time.Now().Add(time.Minute)); err != nil {
				return
			}
			kind, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if err := conn.WriteMessage(kind, data); err != nil {
				return
			}
		}
	})
}
