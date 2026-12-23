package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func hostDispatcher(t testing.TB) http.Handler {
	t.Helper()
	routes := []Route{{Kind: "page", Method: "GET", Path: "/"}}
	h, err := New([]Site{
		{ID: "exact", Hosts: []string{"Example.Test.", "[::1]"}, Routes: routes},
		{ID: "default", Hosts: []string{"*"}, Routes: routes},
	}, func(site Site, _ Route) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if site.ID == "exact" {
				w.WriteHeader(http.StatusNoContent)
			} else {
				w.WriteHeader(http.StatusAccepted)
			}
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestHostDispatchWithWildcard(t *testing.T) {
	h := hostDispatcher(t)
	for code, hosts := range map[int][]string{
		204: {"example.test", "EXAMPLE.test.:00080", "[::1]", "[::1]:443"},
		202: {"localhost:0", "127.0.0.1:65535", "other.test.", strings.Repeat("x", 63)},
		421: {"*", "::1", "[::1]:", "example.test:65536", "example.test:+80", "example.test:80:90", "example..test", "-a.test", "a-.test", "a.-test", "a.b-", "é.test", strings.Repeat("x", 64)},
	} {
		for _, host := range hosts {
			if got := request(h, "GET", host, "/").Code; got != code {
				t.Errorf("host %q got %d, want %d", host, got, code)
			}
		}
	}
}

func BenchmarkHostDispatch(b *testing.B) {
	h := hostDispatcher(b)
	for _, host := range []string{"example.test", "localhost:8080", "EXAMPLE.test.:443"} {
		b.Run(host, func(b *testing.B) {
			r := httptest.NewRequest("GET", "/", nil)
			r.Host = host
			w := httptest.NewRecorder()
			b.ReportAllocs()
			for b.Loop() {
				h.ServeHTTP(w, r)
			}
		})
	}
}
