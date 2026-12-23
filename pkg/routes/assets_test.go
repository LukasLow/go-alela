package routes

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"testing/fstest"
)

func TestCompressedWASM(t *testing.T) {
	raw := []byte("\x00asm\x01\x00\x00\x00")
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	h := assets(fstest.MapFS{"app.wasm.gz": {Data: compressed.Bytes()}}, "")
	for _, method := range []string{"GET", "HEAD"} {
		for _, encoding := range []string{"gzip", "identity"} {
			t.Run(method+"/"+encoding, func(t *testing.T) {
				r := httptest.NewRequest(method, "/app.wasm", nil)
				r.SetPathValue("asset", "app.wasm")
				r.Header.Set("Accept-Encoding", encoding)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				want := raw
				var contentEncoding, length string
				if encoding == "gzip" {
					want = compressed.Bytes()
					contentEncoding = "gzip"
					length = strconv.Itoa(len(want))
				}
				if method == "HEAD" {
					want = nil
				}
				if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), want) || w.Header().Get("Content-Encoding") != contentEncoding || w.Header().Get("Content-Length") != length || w.Header().Get("Vary") != "Accept-Encoding" || w.Header().Get("Content-Type") != "application/wasm" {
					t.Fatalf("response %d %v %q", w.Code, w.Header(), w.Body.Bytes())
				}
			})
		}
	}
}

type metadataOnlyFS struct{ fs.FS }

func (f metadataOnlyFS) Open(name string) (fs.File, error) {
	file, err := f.FS.Open(name)
	if err != nil {
		return nil, err
	}
	return metadataOnlyFile{file}, nil
}

type metadataOnlyFile struct{ fs.File }

func (metadataOnlyFile) Read([]byte) (int, error) { return 0, fs.ErrPermission }

func TestCompressedWASMHeadNeedsOnlyMetadata(t *testing.T) {
	h := assets(metadataOnlyFS{fstest.MapFS{"app.wasm.gz": {Data: []byte("opaque")}}}, "")
	r := httptest.NewRequest("HEAD", "/app.wasm", nil)
	r.SetPathValue("asset", "app.wasm")
	r.Header.Set("Accept-Encoding", "gzip")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK || w.Header().Get("Content-Length") != "6" || w.Body.Len() != 0 {
		t.Fatalf("response %d %v %q", w.Code, w.Header(), w.Body.Bytes())
	}
}

type assetSink struct {
	header http.Header
	io.Writer
}

func (w assetSink) Header() http.Header { return w.header }
func (w assetSink) WriteHeader(int)     {}

func BenchmarkCompressedWASM(b *testing.B) {
	// Only the encoded representation is served, so the payload can be opaque.
	h := assets(fstest.MapFS{"app.wasm.gz": {Data: make([]byte, 1<<20)}}, "")
	for _, method := range []string{"GET", "HEAD"} {
		b.Run(method, func(b *testing.B) {
			r := httptest.NewRequest(method, "/app.wasm", nil)
			r.SetPathValue("asset", "app.wasm")
			r.Header.Set("Accept-Encoding", "gzip")
			w := assetSink{make(http.Header), io.Discard}
			b.ReportAllocs()
			for b.Loop() {
				h.ServeHTTP(w, r)
			}
		})
	}
}
