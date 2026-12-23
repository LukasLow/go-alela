package completeness

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInventory(t *testing.T) {
	c, e := Parse([]byte(`{"hosts":["actual.example"],"canonical_url":"https://actual.example","name":"A","public":{"/":{"title":"<title>"},"/post/1":{"title":"One"}},"manifest":true,"json_ld":true,"health":true,"change_password":"/profile","security_contact":"mailto:test@example.org","security_expires":"2030-01-01T00:00:00Z"}`))
	if e != nil {
		t.Fatal(e)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "custom") })
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) { w.Write(Document(w, r, []byte("<head></head>"), 6)) })
	explicit := http.NewServeMux()
	explicit.HandleFunc("GET /healthz", func(http.ResponseWriter, *http.Request) {})
	h := c.Wrap(mux, explicit)
	for p, expected := range map[string]string{"/robots.txt": "Sitemap: https://actual.example/sitemap.xml", "/sitemap.xml": "<loc>https://actual.example/post/1</loc>", "/llms.txt": "[One]", "/manifest.webmanifest": "standalone", "/healthz": "custom", "/.well-known/security.txt": "mailto:test@example.org", "/": "&lt;title&gt;", "/draft": "<head></head>"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "https://untrusted.invalid"+p, nil))
		body := w.Body.String()
		if !strings.Contains(body, expected) || strings.Contains(body, "untrusted") || strings.Contains(body, "/draft") || strings.Contains(body, "<title>") {
			t.Errorf("%s: %s", p, body)
		}
		if p == "/draft" && w.Header().Get("X-Robots-Tag") != "noindex" {
			t.Fatal(w.Header())
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/.well-known/change-password", nil))
	if w.Header().Get("Location") != "/profile" {
		t.Fatal(w.Header())
	}
}
func TestInvalidConfig(t *testing.T) {
	for _, s := range []string{`{"canonical_url":"http://x"}`, `{"canonical_url":"https://x/path"}`, `{"canonical_url":"https://x","hosts":["y"]}`, `{"canonical_url":"https://x","public":{"/../admin":{"title":"Admin"}}}`, `{"public":{"/":{"title":"Home"}}}`, `{"change_password":"//example.org"}`, `{"security_contact":"x"}`, `{"icon":"/static/../secret"}`, `{"manifest":true}`, `{"publik":[]}`, `{}{}`} {
		if _, err := Parse([]byte(s)); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}
