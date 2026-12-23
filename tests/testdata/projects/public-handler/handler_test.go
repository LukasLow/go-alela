package main

import (
	"example.com/starter/alela"
	"net/http/httptest"
	"testing"
)

func TestPublicHandler(t *testing.T) {
	h := alela.Handler()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "https://example.test/", nil))
	if w.Code != 200 {
		t.Fatalf("home returned %d", w.Code)
	}
	for _, name := range []string{"Content-Security-Policy", "X-Frame-Options"} {
		if w.Header().Get(name) == "" {
			t.Errorf("missing %s", name)
		}
	}
	r := httptest.NewRequest("POST", "https://example.test/", nil)
	r.Header.Set("Origin", "https://other.test")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Errorf("cross-origin POST = %d, want 403", w.Code)
	}
}
