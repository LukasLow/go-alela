package tests

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/LukasLow/go-alela/pkg/routes"
)

func TestRoutes(t *testing.T) {
	const base = "testdata/routes"
	entries, e := os.ReadDir(base)
	must(t, e)
	if len(entries) == 0 {
		t.Fatal("no route cases")
	}
	for _, d := range entries {
		if d.IsDir() {
			t.Run(d.Name(), func(t *testing.T) { t.Parallel(); RouterCase(t, filepath.Join(base, d.Name())) })
		}
	}
}

func TestWASMNegotiation(t *testing.T) {
	const raw = "wasm example"
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)
	_, e := writer.Write([]byte(raw))
	must(t, e)
	must(t, writer.Close())
	assets := fstest.MapFS{"demo.wasm.gz": &fstest.MapFile{Data: buf.Bytes()}}
	h, e := routes.New([]routes.Site{{ID: "www", Hosts: []string{"*"}, Assets: assets}}, nil)
	must(t, e)
	for _, tc := range []struct{ name, accept, encoding string }{
		{"gzip", "gzip", "gzip"}, {"quality", "br, gzip;q=1.0", "gzip"}, {"mixed-case", "GZip", "gzip"}, {"disabled", "gzip;q=0", ""}, {"identity", "identity", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, method := range []string{http.MethodGet, http.MethodHead} {
				r := httptest.NewRequest(method, "http://example.test/_alela/demo.wasm", nil)
				r.Header.Set("Accept-Encoding", tc.accept)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				want := []byte(raw)
				if tc.encoding == "gzip" {
					want = buf.Bytes()
				}
				if method == "HEAD" {
					want = nil
				}
				if w.Code != 200 || w.Header().Get("Content-Encoding") != tc.encoding || !bytes.Equal(w.Body.Bytes(), want) || w.Header().Get("Content-Type") != "application/wasm" {
					t.Errorf("%s %q: status %d, encoding %q (%d bytes), want %q (%d bytes)", method, tc.accept, w.Code, w.Header().Get("Content-Encoding"), w.Body.Len(), tc.encoding, len(want))
				}
			}
		})
	}
}
