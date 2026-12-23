package routes

import (
	"embed"
	"io/fs"
	"net/http/httptest"
	"reflect"
	"testing"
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
