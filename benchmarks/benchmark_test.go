package benchmarks

import (
	"embed"
	"io/fs"
	"net/http/httptest"
	"testing"

	"github.com/LukasLow/go-alela/pkg/routes"
	"github.com/LukasLow/go-alela/pkg/security"
)

//go:embed ssr/go/static/*
var public embed.FS

// Measure dispatch with real static assets and a controlled response writer.
// Compiled SSR is measured by paired.py, never simulated by this benchmark.
func BenchmarkHTTP(b *testing.B) {
	raw, err := fs.Sub(public, "ssr/go/static")
	if err != nil {
		b.Fatal(err)
	}
	cached := routes.EmbeddedStatic(public, "ssr/go/static")
	for _, tc := range []struct {
		name, method, path string
		status             int
		files              fs.FS
	}{
		{"uncached", "GET", "/static/theme.css", 200, raw},
		{"static", "GET", "/static/theme.css", 200, cached},
		{"metadata", "HEAD", "/static/theme.css", 200, cached},
		{"missing", "GET", "/missing", 404, cached},
	} {
		b.Run(tc.name, func(b *testing.B) {
			h, err := routes.New([]routes.Site{{ID: "www", Hosts: []string{"example.test"}, Static: tc.files}}, nil)
			if err != nil {
				b.Fatal(err)
			}
			h = security.Wrap(h, security.Options{})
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
