package routes

import (
	"github.com/LukasLow/go-alela/pkg/live"
	"net"
	"net/http"
	"strconv"
)

var counts = live.New(map[string]string{"count": "0"})

func step(delta int) {
	counts.Update("count", func(v string) string { n, _ := strconv.Atoi(v); return strconv.Itoa(n + delta) })
}
func notesURL(r *http.Request) string {
	if _, port, err := net.SplitHostPort(r.Host); err == nil {
		return "//notes.localhost:" + port + "/"
	}
	return "//notes.example/"
}
