package routes

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDirectRouteParity(t *testing.T) {
	site := Site{ID: "www", Hosts: []string{"*"}}
	want := http.NewServeMux()
	for _, tc := range []struct{ method, path string }{
		{"GET", "/{$}"}, {"GET", "/"}, {"GET", "/items"}, {"HEAD", "/items"}, {"POST", "/items"}, {"GET", "/items/{id}"}, {"GET", "/docs/"}, {"GET", "/a%2Fb"},
	} {
		site.Routes = append(site.Routes, Route{Kind: "page", Method: tc.method, Path: tc.path})
	}
	resolve := func(_ Site, rt Route) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "%s %s %s", rt.Method, r.Pattern, r.PathValue("id"))
		})
	}
	for _, rt := range site.Routes {
		want.Handle(rt.Method+" "+rt.Path, resolve(site, rt))
	}
	got, err := New([]Site{site}, resolve)
	if err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{"GET", "HEAD", "POST", "OPTIONS"} {
		for _, target := range []string{"/", "/items", "/items?q=1", "/i%74ems", "/items/abc", "/items//abc", "/docs", "/docs/", "/docs/sub", "/a%2Fb", "/a/b", "/unknown"} {
			run := func(h http.Handler) string {
				r := httptest.NewRequest(method, "http://example.test"+target, nil)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				return fmt.Sprint(w.Code, w.Header().Get("Allow"), w.Header().Get("Location"), w.Body.String())
			}
			if actual, expected := run(got), run(want); actual != expected {
				t.Errorf("%s %s: got %q want %q", method, target, actual, expected)
			}
		}
	}
}
