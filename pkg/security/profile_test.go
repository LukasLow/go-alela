package security

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStrictAndReportOnlyProfiles(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "script-src *")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Cache-Control", "public, max-age=800")
		w.Header().Set("Strict-Transport-Security", "max-age=20")
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, "<script nonce=%q></script>", Nonce(r))
	})
	strict := Wrap(handler, Options{})
	get := func(h http.Handler) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://example.test/", nil))
		return w
	}
	a, b := get(strict), get(strict)
	for _, response := range []*httptest.ResponseRecorder{a, b} {
		csp := response.Header().Get("Content-Security-Policy")
		nonce := strings.Split(csp, "'nonce-")[1]
		nonce = strings.Split(nonce, "'")[0]
		if !strings.Contains(response.Body.String(), "nonce="+fmt.Sprintf("%q", nonce)) ||
			strings.Contains(csp, "unsafe-eval") || !strings.Contains(csp, "frame-ancestors 'none'") {
			t.Fatalf("mismatched or unsafe CSP %q, body %s", csp, response.Body)
		}
		if response.Header().Get("X-Frame-Options") != "DENY" ||
			response.Header().Get("Cache-Control") != "private, no-store" ||
			response.Header().Get("Strict-Transport-Security") != "" {
			t.Fatalf("profile headers %v", response.Header())
		}
	}
	if a.Body.String() == b.Body.String() {
		t.Fatal("request nonces were reused")
	}
	report := get(Wrap(handler, Options{Mode: ReportOnly, AllowWASM: true, HSTS: true, RequireTrustedTypes: true}))
	csp := report.Header().Get("Content-Security-Policy-Report-Only")
	if report.Header().Get("Content-Security-Policy") != "" || !strings.Contains(csp, "'wasm-unsafe-eval'") ||
		strings.Contains(csp, " 'unsafe-eval'") || !strings.Contains(csp, "trusted-types alela") ||
		report.Header().Get("Strict-Transport-Security") == "" {
		t.Fatalf("report profile headers %v", report.Header())
	}
}

func TestOriginHostAndBodyGuards(t *testing.T) {
	h := Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.ReadAll(r.Body); err != nil {
			WriteError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}), Options{Mode: ReportOnly, MaxBodyBytes: 4, Hosts: []string{"example.test", "*.example.test"}})
	for _, test := range []struct {
		name, method, host, origin, metadata, upgrade, body string
		want                                                int
		unknownLength                                       bool
	}{
		{name: "non-browser write", method: "POST", host: "example.test", want: 204},
		{name: "same origin with explicit default port", method: "POST", host: "example.test", origin: "http://example.test:80", want: 204},
		{name: "same-site metadata", method: "POST", host: "example.test", origin: "http://example.test", metadata: "same-site", want: 403},
		{name: "foreign port", method: "POST", host: "example.test", origin: "http://example.test:123", want: 403},
		{name: "foreign scheme", method: "POST", host: "example.test", origin: "https://example.test", want: 403},
		{name: "WebSocket origin", method: "GET", host: "example.test", origin: "http://foreign.test", upgrade: "websocket", want: 403},
		{name: "host wildcard", method: "POST", host: "site.example.test", want: 204},
		{name: "host wildcard depth", method: "POST", host: "a.site.example.test", want: 421},
		{name: "declared body", method: "POST", host: "example.test", body: "12345", want: 413},
		{name: "streamed body", method: "POST", host: "example.test", body: "12345", want: 413, unknownLength: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := httptest.NewRequest(test.method, "http://"+test.host+"/", strings.NewReader(test.body))
			if test.origin != "" {
				r.Header.Set("Origin", test.origin)
			}
			if test.metadata != "" {
				r.Header.Set("Sec-Fetch-Site", test.metadata)
			}
			if test.upgrade != "" {
				r.Header.Set("Upgrade", test.upgrade)
			}
			if test.unknownLength {
				r.ContentLength = -1
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != test.want || w.Header().Get("Content-Security-Policy-Report-Only") == "" {
				t.Fatalf("status %d (want %d), headers %v, body %s", w.Code, test.want, w.Header(), w.Body)
			}
		})
	}
}

func TestPanicAndStreaming(t *testing.T) {
	h := Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/panic" {
			w.Header().Set("Set-Cookie", "leaked=unsafe")
			panic("private secret")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Content-Security-Policy", "script-src *")
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintln(w, "data: ready")
	}), Options{})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://example.test/panic", nil))
	if w.Code != 500 || !strings.Contains(w.Body.String(), "incident ") || strings.Contains(w.Body.String(), "private secret") ||
		w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Set-Cookie") != "" {
		t.Fatalf("panic response %d %v %s", w.Code, w.Header(), w.Body)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://example.test/events", nil))
	if !w.Flushed || !strings.Contains(w.Result().Header.Get("Content-Security-Policy"), "object-src 'none'") ||
		!strings.Contains(w.Body.String(), "data: ready") {
		t.Fatalf("stream response %v %s", w.Result().Header, w.Body)
	}
}

func TestSafeRedirect(t *testing.T) {
	for _, path := range []string{
		"/projects?view=mine", "https://allowed.test/settings",
	} {
		if !SafeRedirect(path, "allowed.test") {
			t.Errorf("rejected %q", path)
		}
	}
	for _, path := range []string{
		"//external.test", "/%2fexternal.test", "/%09/external.test", "/%5cexternal.test",
		"https://allowed.test@external.test", "https://allowed.test:8080/", "http://allowed.test/",
		"javascript:alert(1)", "https://other.test/",
	} {
		if SafeRedirect(path, "allowed.test") {
			t.Errorf("accepted %q", path)
		}
	}
}

func TestWASMOptInIsResponseScoped(t *testing.T) {
	h := Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/wasm" {
			EnableWASM(w)
		}
		w.WriteHeader(http.StatusNoContent)
	}), Options{})
	for _, path := range []string{"/wasm", "/", "/wasm", "/"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://example.test"+path, nil))
		csp := w.Header().Get("Content-Security-Policy")
		if strings.Contains(csp, " 'wasm-unsafe-eval'") != (path == "/wasm") {
			t.Fatalf("unexpected WebAssembly permission on %s: %s", path, csp)
		}
	}
}

func TestResponseHeaderOwnership(t *testing.T) {
	app := Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }), Options{})
	capture := func() http.Header {
		w := httptest.NewRecorder()
		app.ServeHTTP(w, httptest.NewRequest("GET", "https://example.test/", nil))
		return w.Header()
	}
	first, second := capture(), capture()
	if first.Get("Content-Security-Policy") == second.Get("Content-Security-Policy") {
		t.Fatal("reused nonce")
	}
	first.Add("X-Content-Type-Options", "custom")
	if first.Get("X-Frame-Options") != "DENY" {
		t.Fatal("adjacent field overwritten")
	}
	first["X-Frame-Options"][0] = "changed"
	if second.Get("X-Frame-Options") != "DENY" {
		t.Fatal("shared backing store across requests")
	}
}

func TestProfileCacheAndPolicyHeaders(t *testing.T) {
	for _, tc := range []struct {
		name, contentType, requestHeader string
		setCookie, private, vary         bool
	}{
		{"public", "application/json", "", false, false, false},
		{"authorized", "application/json", "Authorization", false, true, false},
		{"cookie", "application/json", "Cookie", false, true, true},
		{"set-cookie", "application/json", "", true, true, true},
		{"xhtml", "Application/XHTML+XML; charset=utf-8", "", false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", tc.contentType)
				w.Header().Set("Cache-Control", "public")
				w.Header().Set("Content-Security-Policy-Report-Only", "default-src *")
				if tc.setCookie {
					w.Header().Set("Set-Cookie", "foo=bar")
				}
			}), Options{RequireTrustedTypes: true, ReportURI: "/reports"})
			r := httptest.NewRequest("GET", "https://example.test/", nil)
			if tc.requestHeader != "" {
				r.Header.Set(tc.requestHeader, "foo=bar")
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			h := w.Header()
			wantCache := "public"
			if tc.private {
				wantCache = "private, no-store"
			}
			if h.Get("Cache-Control") != wantCache || (h.Get("Vary") == "Cookie") != tc.vary ||
				h.Get("Content-Security-Policy-Report-Only") != "" ||
				!strings.HasSuffix(h.Get("Content-Security-Policy"), "; require-trusted-types-for 'script'; trusted-types alela; report-uri /reports") {
				t.Fatalf("headers %v", h)
			}
		})
	}
}

type benchResponse struct {
	header http.Header
	io.Writer
}

func (w benchResponse) Header() http.Header { return w.header }
func (w benchResponse) WriteHeader(int)     {}

func BenchmarkWrap(b *testing.B) {
	for _, tc := range []struct {
		name, contentType string
		size              int
	}{
		// Match the cached response size from benchmarks/ssr/go.
		{"HTML", "text/html; charset=utf-8", 5598},
		{"API", "application/json", 128},
		{"CSS", "text/css; charset=utf-8", 512},
	} {
		b.Run(tc.name, func(b *testing.B) {
			body := make([]byte, tc.size)
			handler := Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", tc.contentType)
				w.Write(body)
			}), Options{})
			r := httptest.NewRequest("GET", "http://example.test/", nil)
			w := benchResponse{make(http.Header), io.Discard}
			b.ReportAllocs()
			for b.Loop() {
				clear(w.header)
				handler.ServeHTTP(w, r)
			}
		})
	}
}
