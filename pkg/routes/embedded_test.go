package routes

import (
	"bytes"
	"compress/gzip"
	"embed"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"sync"
	"testing"
	"testing/fstest"
)

//go:embed README.md
var embeddedFixture embed.FS

func TestEmbeddedStaticParity(t *testing.T) {
	ordinary, _ := fs.Sub(embeddedFixture, ".")
	cached := EmbeddedStatic(embeddedFixture, ".")
	for _, tc := range []struct{ method, key, value string }{
		{"GET", "", ""}, {"HEAD", "", ""}, {"GET", "Range", "bytes=1-7"}, {"GET", "Range", "bytes=9999999-"}, {"GET", "If-None-Match", "*"}, {"GET", "If-Match", "\"other\""},
	} {
		t.Run(tc.method+tc.key+tc.value, func(t *testing.T) {
			t.Parallel()
			record := func(files fs.FS) *httptest.ResponseRecorder {
				r := httptest.NewRequest(tc.method, "/static/README.md", nil)
				r.SetPathValue("asset", "README.md")
				if tc.key != "" {
					r.Header.Set(tc.key, tc.value)
				}
				w := httptest.NewRecorder()
				assets(files, "").ServeHTTP(w, r)
				return w
			}
			want, got := record(ordinary), record(cached)
			if got.Code != want.Code || !reflect.DeepEqual(got.Header(), want.Header()) || got.Body.String() != want.Body.String() {
				t.Fatalf("got %d %v (%d bytes), want %d %v (%d bytes)", got.Code, got.Header(), got.Body.Len(), want.Code, want.Header(), want.Body.Len())
			}
		})
	}
}

func TestEmbeddedCacheBounds(t *testing.T) {
	files := fstest.MapFS{}
	for i := range 260 {
		files[strconv.Itoa(i)+".txt"] = &fstest.MapFile{Data: []byte("file")}
	}
	files["large.txt"] = &fstest.MapFile{Data: make([]byte, 65537)}
	cached := &embeddedStatic{FS: files}
	if _, ok := cached.lookup("large.txt"); ok {
		t.Fatal("oversized file cached")
	}
	for i := range 260 {
		_, _ = cached.lookup(strconv.Itoa(i) + ".txt")
	}
	snapshot := cached.cache.Load()
	if len(snapshot.files) != 256 || snapshot.size != 256*4 {
		t.Fatalf("entries %d, bytes %d", len(snapshot.files), snapshot.size)
	}
	if _, ok := cached.lookup("0.txt"); !ok {
		t.Fatal("existing entry lost at capacity")
	}
	if _, ok := cached.lookup("absent.txt"); ok {
		t.Fatal("cached a missing file")
	}
}

func TestEmbeddedCacheRejectsHiddenPaths(t *testing.T) {
	files := fstest.MapFS{
		"dir/ok.css":       {Data: []byte("visible")},
		".env":             {Data: []byte("hidden")},
		"dir/.env":         {Data: []byte("hidden")},
		"dir/.cache/a.css": {Data: []byte("hidden")},
	}
	s := &embeddedStatic{FS: files}
	for _, name := range []string{"dir/ok.css", ".env", "dir/.env", "dir/.cache/a.css", "dir/../.env", "dir/ok.css"} {
		_, ok := s.lookup(name)
		if ok != (name == "dir/ok.css") {
			t.Fatalf("unexpected cache decision for %s", name)
		}
	}
	if snapshot := s.cache.Load(); len(snapshot.files) != 1 {
		t.Fatalf("unexpected files in cache: %d", len(snapshot.files))
	}
}

func BenchmarkEmbeddedStaticGET(b *testing.B) {
	for _, tc := range []struct {
		name  string
		files fs.FS
	}{
		{"plain", embeddedFixture},
		{"cached", EmbeddedStatic(embeddedFixture, ".")},
	} {
		b.Run(tc.name, func(b *testing.B) {
			h := assets(tc.files, "")
			r := httptest.NewRequest(http.MethodGet, "/static/README.md", nil)
			r.SetPathValue("asset", "README.md")
			r.Header.Set("Accept", "text/markdown")
			r.Header.Set("Accept-Encoding", "gzip, deflate")
			r.Header.Set("User-Agent", "benchmark")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != http.StatusOK || w.Body.Len() == 0 || w.Header().Get("Content-Encoding") != "" {
				b.Fatalf("expected uncompressed asset, got %d %v (%d bytes)", w.Code, w.Header(), w.Body.Len())
			}
			b.SetBytes(int64(w.Body.Len()))
			b.ReportAllocs()
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				w := &assetBenchmarkWriter{header: make(http.Header)}
				for pb.Next() {
					clear(w.header)
					h.ServeHTTP(w, r)
				}
			})
		})
	}
}

type assetBenchmarkWriter struct {
	header http.Header
}

func (w *assetBenchmarkWriter) Header() http.Header       { return w.header }
func (*assetBenchmarkWriter) WriteHeader(int)             {}
func (*assetBenchmarkWriter) Write(p []byte) (int, error) { return len(p), nil }

func TestEmbeddedStaticNegotiatesWASM(t *testing.T) {
	var compressed bytes.Buffer
	zw := gzip.NewWriter(&compressed)
	body := []byte("wasm fixture")
	if _, err := zw.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	h := assets(&embeddedStatic{FS: fstest.MapFS{
		"app.wasm":    {Data: body},
		"app.wasm.gz": {Data: compressed.Bytes()},
	}}, "")
	for _, encoding := range []string{"identity", "gzip"} {
		r := httptest.NewRequest(http.MethodGet, "/static/app.wasm", nil)
		r.SetPathValue("asset", "app.wasm")
		r.Header.Set("Accept-Encoding", encoding)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		want := body
		wantEncoding := ""
		if encoding == "gzip" {
			want = compressed.Bytes()
			wantEncoding = "gzip"
		}
		if w.Code != http.StatusOK || w.Header().Get("Vary") != "Accept-Encoding" ||
			w.Header().Get("Content-Encoding") != wantEncoding || !bytes.Equal(w.Body.Bytes(), want) {
			t.Errorf("%s: got %d %v (%d bytes)", encoding, w.Code, w.Header(), w.Body.Len())
		}
	}
}

func TestEmbeddedCacheConcurrentByteBound(t *testing.T) {
	files := fstest.MapFS{}
	names := make([]string, 96)
	body := make([]byte, 64<<10)
	for i := range names {
		names[i] = strconv.Itoa(i) + ".txt"
		files[names[i]] = &fstest.MapFile{Data: body}
	}

	cached := &embeddedStatic{FS: files}
	if _, ok := cached.lookup(names[0]); !ok {
		t.Fatal("could not warm cache")
	}
	var wg sync.WaitGroup
	for _, name := range names[1:] {
		wg.Go(func() {
			if _, ok := cached.lookup(names[0]); !ok {
				t.Error("warm entry disappeared during cache fill")
			}
			cached.lookup(name)
		})
	}
	wg.Wait()

	snapshot := cached.cache.Load()
	if len(snapshot.files) != 64 || snapshot.size != 4<<20 {
		t.Fatalf("entries %d, bytes %d", len(snapshot.files), snapshot.size)
	}
	for _, name := range names {
		r := httptest.NewRequest(http.MethodGet, "/static/"+name, nil)
		r.SetPathValue("asset", name)
		w := httptest.NewRecorder()
		assets(cached, "").ServeHTTP(w, r)
		if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), body) {
			t.Fatalf("%s: got %d (%d bytes)", name, w.Code, w.Body.Len())
		}
	}
}

func TestAssetReadsMutableFSOnEveryRequest(t *testing.T) {
	files := fstest.MapFS{}
	h := assets(files, "")
	r := httptest.NewRequest(http.MethodGet, "/static/theme.css", nil)
	r.SetPathValue("asset", "theme.css")
	for _, body := range []string{"p{color:red}", "p{color:blue}"} {
		files["theme.css"] = &fstest.MapFile{Data: []byte(body)}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusOK || w.Body.String() != body {
			t.Fatalf("got %d %q, want %q", w.Code, w.Body.String(), body)
		}
	}
}
