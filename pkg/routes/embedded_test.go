package routes

import (
	"embed"
	"io/fs"
	"net/http/httptest"
	"reflect"
	"strconv"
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
	if len(cached.files) != 256 || cached.size != 256*4 {
		t.Fatalf("entries %d, bytes %d", len(cached.files), cached.size)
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
	if len(s.files) != 1 {
		t.Fatalf("unexpected files in cache: %d", len(s.files))
	}
}
