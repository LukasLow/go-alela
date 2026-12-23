package build

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LukasLow/go-alela/pkg/routes"
)

func TestCompressedWASM(t *testing.T) {
	if testing.Short() {
		t.Skip("cross compilation")
	}
	dir := t.TempDir()
	if err := write(filepath.Join(dir, "wasm", "demo", "main.go"), []byte("package main\nfunc main(){}")); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := assets(t.Context(), dir, out); err != nil {
		t.Fatal(err)
	}
	h, err := routes.New([]routes.Site{{ID: "demo", Hosts: []string{"*"}, Assets: os.DirFS(filepath.Join(out, "runtime"))}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, encoding := range []string{"gzip, br", "identity", "gzip;q=0"} {
		r := httptest.NewRequest(http.MethodGet, "/_alela/demo.wasm", nil)
		r.Header.Set("Accept-Encoding", encoding)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 || w.Header().Get("Content-Type") != "application/wasm" {
			t.Fatal(w.Code, w.Header())
		}
		var reader io.Reader = w.Body
		if strings.HasPrefix(encoding, "gzip,") {
			if w.Header().Get("Content-Encoding") != "gzip" {
				t.Fatal(w.Header())
			}
			gz, e := gzip.NewReader(reader)
			if e != nil {
				t.Fatal(e)
			}
			defer gz.Close()
			reader = gz
		}
		var magic [4]byte
		if _, e := io.ReadFull(reader, magic[:]); e != nil || string(magic[:]) != "\x00asm" {
			t.Fatal(encoding, magic, e)
		}
	}
}
