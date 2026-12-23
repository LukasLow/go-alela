package benchmarks

import (
	"net/http/httptest"
	"os"
	"testing"
	"testing/fstest"

	"github.com/LukasLow/go-alela/pkg/routes"
	"github.com/LukasLow/go-alela/pkg/security"
)

// Measure dispatch with real static assets and a controlled response writer.
// Compiled SSR is measured by paired.py, never simulated by this benchmark.
func BenchmarkHTTP(b *testing.B) {
	css, err := os.ReadFile("ssr/go/static/theme.css")
	if err != nil {
		b.Fatal(err)
	}
	h, err := routes.New([]routes.Site{{ID: "www", Hosts: []string{"example.test"}, Static: fstest.MapFS{"theme.css": &fstest.MapFile{Data: css}}}}, nil)
	if err != nil {
		b.Fatal(err)
	}
	h = security.Wrap(h, security.Options{})
	for _, tc := range []struct {
		name, method, path string
		status             int
	}{
		{"static", "GET", "/static/theme.css", 200},
		{"metadata", "HEAD", "/static/theme.css", 200},
		{"missing", "GET", "/missing", 404},
	} {
		b.Run(tc.name, func(b *testing.B) {
			r := httptest.NewRequest(tc.method, "http://example.test"+tc.path, nil)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status || w.Header().Get("Content-Security-Policy") == "" {
				b.Fatalf("status %d, headers %v", w.Code, w.Header())
			}
			b.SetBytes(int64(w.Body.Len()))
			b.ReportAllocs()
			for b.Loop() {
				h.ServeHTTP(httptest.NewRecorder(), r)
			}
		})
	}
}
