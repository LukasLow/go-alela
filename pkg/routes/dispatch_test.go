package routes

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/LukasLow/go-alela/pkg/completeness"
	"github.com/LukasLow/go-alela/pkg/security"
)

func configuredSiteFixture() Site {
	return Site{
		ID:    "www",
		Hosts: []string{"example.test"},
		Config: &completeness.Config{
			Hosts:    []string{"example.test"},
			Origin:   "https://example.test",
			Name:     "Example",
			Icon:     "/static/icon.svg",
			Manifest: true,
			Health:   true,
			Password: "/profile",
			Contact:  "mailto:security@example.test",
			Expires:  "2030-01-01T00:00:00Z",
			Public: map[string]completeness.Page{
				"/":      {Title: "Home", Description: "Welcome"},
				"/items": {Title: "Items"},
			},
		},
		Static: fstest.MapFS{
			"icon.svg":    {Data: []byte("<svg></svg>")},
			"app.js":      {Data: []byte("console.log('ok')")},
			"robots.txt":  {Data: []byte("User-agent: *\nDisallow: /private\n")},
			"favicon.ico": {Data: []byte("ico-bytes")},
		},
		Assets: fstest.MapFS{
			"runtime.js": {Data: []byte("runtime-bytes")},
		},
		Routes: []Route{
			{Kind: "page", Method: "GET", Path: "/{$}", File: "routes/+page.alela"},
			{Kind: "page", Method: "GET", Path: "/items", File: "routes/items/+page.alela"},
			{Kind: "api", Method: "HEAD", Path: "/items", File: "routes/items/+head.go"},
			{Kind: "api", Method: "POST", Path: "/items", File: "routes/items/+post.go"},
			{Kind: "page", Method: "GET", Path: "/items/{id}", File: "routes/items/[id]/+page.alela"},
			{Kind: "api", Method: "POST", Path: "/items/{id}", File: "routes/items/[id]/+post.go"},
			{Kind: "page", Method: "GET", Path: "/docs/", File: "routes/docs/+page.alela"},
			{Kind: "api", Method: "GET", Path: "/files/{rest...}", File: "routes/files/[...rest]/+get.go"},
			{Kind: "page", Method: "GET", Path: "/a%2Fb", File: "routes/a%2Fb/+page.alela"},
			{Kind: "page", Method: "GET", Path: "/meta%20space", File: "routes/meta space/+page.alela"},
			{Kind: "api", Method: "GET", Path: "/healthz", File: "routes/healthz/+get.go"},
			{Kind: "fallback", File: "routes/+404.alela"},
		},
	}
}

func TestConfiguredDispatchContract(t *testing.T) {
	site := configuredSiteFixture()
	h, err := New([]Site{site}, func(_ Site, rt Route) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if rt.Kind == "fallback" {
				w.Header().Set("X-Fallback", "yes")
				w.Header().Set("X-Pattern", r.Pattern)
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Write(completeness.Document(w, r, []byte("<head></head>fallback:"+r.URL.Path), 6))
				return
			}
			if rt.Path == "/items/{id}" && r.PathValue("id") == "not-found" {
				w.Header().Set("X-Pattern", r.Pattern)
				w.WriteHeader(http.StatusNotFound)
				io.WriteString(w, "item missing")
				return
			}
			w.Header().Set("X-Pattern", r.Pattern)
			if rt.Kind == "page" {
				body := fmt.Sprintf("<head></head>%s:%s:%s:%s", rt.Method, rt.Path, r.PathValue("id"), r.PathValue("rest"))
				w.Write(completeness.Document(w, r, []byte(body), 6))
				return
			}
			if rt.Method == "HEAD" {
				w.Header().Set("X-Custom-Head", "yes")
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if rt.Path == "/healthz" {
				io.WriteString(w, "custom-health")
				return
			}
			fmt.Fprintf(w, "%s:%s:%s:%s", rt.Method, rt.Path, r.PathValue("id"), r.PathValue("rest"))
		})
	})
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name        string
		method      string
		target      string
		wantCode    int
		wantBody    string
		wantPattern string
		wantAllow   string
		wantLoc     string
		wantRobots  string
		wantHeader  map[string]string
	}{
		{
			name:        "root public page decorated",
			method:      "GET",
			target:      "/",
			wantCode:    200,
			wantBody:    `rel="canonical" href="https://example.test/"`,
			wantPattern: "GET /{$}",
		},
		{
			name:        "literal public page decorated",
			method:      "GET",
			target:      "/items",
			wantCode:    200,
			wantBody:    `property="og:title" content="Items"`,
			wantPattern: "GET /items",
		},
		{
			name:        "literal explicit HEAD beats GET",
			method:      "HEAD",
			target:      "/items",
			wantCode:    204,
			wantPattern: "HEAD /items",
			wantHeader:  map[string]string{"X-Custom-Head": "yes"},
		},
		{
			name:        "literal POST",
			method:      "POST",
			target:      "/items",
			wantCode:    200,
			wantBody:    "POST:/items::",
			wantPattern: "POST /items",
		},
		{
			name:      "literal method not allowed",
			method:    "DELETE",
			target:    "/items",
			wantCode:  405,
			wantAllow: "GET, HEAD, POST",
		},
		{
			name:        "param non-public page decorated with noindex",
			method:      "GET",
			target:      "/items/42",
			wantCode:    200,
			wantBody:    "GET:/items/{id}:42:",
			wantPattern: "GET /items/{id}",
			wantRobots:  "noindex",
		},
		{
			name:        "param POST",
			method:      "POST",
			target:      "/items/42",
			wantCode:    200,
			wantBody:    "POST:/items/{id}:42:",
			wantPattern: "POST /items/{id}",
		},
		{
			name:      "param method not allowed",
			method:    "DELETE",
			target:    "/items/42",
			wantCode:  405,
			wantAllow: "GET, HEAD, POST",
		},
		{
			name:        "handler own 404 does not trigger fallback",
			method:      "GET",
			target:      "/items/not-found",
			wantCode:    404,
			wantBody:    "item missing",
			wantPattern: "GET /items/{id}",
			wantHeader:  map[string]string{"X-Fallback": ""},
		},
		{
			name:     "subtree redirect",
			method:   "GET",
			target:   "/docs",
			wantCode: 307,
			wantLoc:  "/docs/",
		},
		{
			name:        "subtree match",
			method:      "GET",
			target:      "/docs/sub",
			wantCode:    200,
			wantBody:    "GET:/docs/::",
			wantPattern: "GET /docs/",
			wantRobots:  "noindex",
		},
		{
			name:     "catch-all redirect",
			method:   "GET",
			target:   "/files",
			wantCode: 307,
			wantLoc:  "/files/",
		},
		{
			name:        "catch-all match",
			method:      "GET",
			target:      "/files/a/b",
			wantCode:    200,
			wantBody:    "GET:/files/{rest...}::a/b",
			wantPattern: "GET /files/{rest...}",
		},
		{
			name:        "encoded path matches literal route",
			method:      "GET",
			target:      "/i%74ems",
			wantCode:    200,
			wantBody:    "GET:/items::",
			wantPattern: "GET /items",
		},
		{
			name:     "dirty double slash redirects",
			method:   "GET",
			target:   "/items//42?q=1",
			wantCode: 307,
			wantLoc:  "/items/42?q=1",
		},
		{
			name:     "dirty dot-dot redirects",
			method:   "GET",
			target:   "/a/../items",
			wantCode: 307,
			wantLoc:  "/items",
		},
		{
			name:     "dirty dot redirects",
			method:   "GET",
			target:   "/items/.",
			wantCode: 307,
			wantLoc:  "/items",
		},
		{
			name:        "encoded slash route",
			method:      "GET",
			target:      "/a%2Fb",
			wantCode:    200,
			wantBody:    "GET:/a%2Fb::",
			wantPattern: "GET /a%2Fb",
		},
		{
			name:        "escaped space route",
			method:      "GET",
			target:      "/meta%20space",
			wantCode:    200,
			wantBody:    "GET:/meta%20space::",
			wantPattern: "GET /meta%20space",
		},
		{
			name:     "built-in sitemap GET",
			method:   "GET",
			target:   "/sitemap.xml",
			wantCode: 200,
			wantBody: "<loc>https://example.test/items</loc>",
		},
		{
			name:     "built-in sitemap HEAD",
			method:   "HEAD",
			target:   "/sitemap.xml",
			wantCode: 200,
		},
		{
			name:     "built-in llms.txt",
			method:   "GET",
			target:   "/llms.txt",
			wantCode: 200,
			wantBody: "# Example",
		},
		{
			name:     "built-in manifest",
			method:   "GET",
			target:   "/manifest.webmanifest",
			wantCode: 200,
			wantBody: `"name":"Example"`,
		},
		{
			name:     "built-in security.txt",
			method:   "GET",
			target:   "/.well-known/security.txt",
			wantCode: 200,
			wantBody: "mailto:security@example.test",
		},
		{
			name:     "built-in change-password redirect",
			method:   "GET",
			target:   "/.well-known/change-password",
			wantCode: 302,
			wantLoc:  "/profile",
		},
		{
			name:        "explicit route overrides built-in healthz",
			method:      "GET",
			target:      "/healthz",
			wantCode:    200,
			wantBody:    "custom-health",
			wantPattern: "GET /healthz",
		},
		{
			name:      "explicit healthz method not allowed",
			method:    "POST",
			target:    "/healthz",
			wantCode:  405,
			wantAllow: "GET, HEAD",
		},
		{
			name:     "static discovery robots.txt overrides built-in",
			method:   "GET",
			target:   "/robots.txt",
			wantCode: 200,
			wantBody: "Disallow: /private",
		},
		{
			name:     "static discovery robots.txt HEAD",
			method:   "HEAD",
			target:   "/robots.txt",
			wantCode: 200,
		},
		{
			name:      "static discovery robots.txt POST returns 405 not fallback",
			method:    "POST",
			target:    "/robots.txt",
			wantCode:  405,
			wantAllow: "GET, HEAD",
		},
		{
			name:     "static discovery favicon.ico GET",
			method:   "GET",
			target:   "/favicon.ico",
			wantCode: 200,
			wantBody: "ico-bytes",
		},
		{
			name:      "static discovery favicon.ico POST returns 405",
			method:    "POST",
			target:    "/favicon.ico",
			wantCode:  405,
			wantAllow: "GET, HEAD",
		},
		{
			name:     "static asset",
			method:   "GET",
			target:   "/static/app.js",
			wantCode: 200,
			wantBody: "console.log('ok')",
		},
		{
			name:     "static prefix redirect",
			method:   "GET",
			target:   "/static",
			wantCode: 307,
			wantLoc:  "/static/",
		},
		{
			name:     "runtime asset",
			method:   "GET",
			target:   "/_alela/runtime.js",
			wantCode: 200,
			wantBody: "runtime-bytes",
		},
		{
			name:     "runtime prefix redirect",
			method:   "GET",
			target:   "/_alela",
			wantCode: 307,
			wantLoc:  "/_alela/",
		},
		{
			name:        "static-like prefix reaches fallback",
			method:      "GET",
			target:      "/static-like",
			wantCode:    404,
			wantBody:    "fallback:/static-like",
			wantPattern: "/",
			wantRobots:  "noindex",
			wantHeader:  map[string]string{"X-Fallback": "yes"},
		},
		{
			name:        "missing GET reaches fallback with config context",
			method:      "GET",
			target:      "/missing",
			wantCode:    404,
			wantBody:    "fallback:/missing",
			wantPattern: "/",
			wantRobots:  "noindex",
			wantHeader:  map[string]string{"X-Fallback": "yes"},
		},
		{
			name:       "missing POST reaches fallback",
			method:     "POST",
			target:     "/missing",
			wantCode:   404,
			wantBody:   "fallback:/missing",
			wantRobots: "noindex",
			wantHeader: map[string]string{"X-Fallback": "yes"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := request(h, tc.method, "example.test", tc.target)
			if got.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d (body=%q, headers=%v)", got.Code, tc.wantCode, got.Body.String(), got.Header())
			}
			if tc.wantBody != "" && !strings.Contains(got.Body.String(), tc.wantBody) {
				t.Errorf("body = %q, want substring %q", got.Body.String(), tc.wantBody)
			}
			if tc.method == "HEAD" && got.Body.Len() != 0 {
				t.Errorf("HEAD body = %q, want empty", got.Body.String())
			}
			if tc.wantPattern != "" && got.Header().Get("X-Pattern") != tc.wantPattern {
				t.Errorf("X-Pattern = %q, want %q", got.Header().Get("X-Pattern"), tc.wantPattern)
			}
			if tc.wantAllow != "" && got.Header().Get("Allow") != tc.wantAllow {
				t.Errorf("Allow = %q, want %q", got.Header().Get("Allow"), tc.wantAllow)
			}
			if tc.wantLoc != "" && got.Header().Get("Location") != tc.wantLoc {
				t.Errorf("Location = %q, want %q", got.Header().Get("Location"), tc.wantLoc)
			}
			if tc.wantRobots != "" && got.Header().Get("X-Robots-Tag") != tc.wantRobots {
				t.Errorf("X-Robots-Tag = %q, want %q", got.Header().Get("X-Robots-Tag"), tc.wantRobots)
			}
			for k, want := range tc.wantHeader {
				if got.Header().Get(k) != want {
					t.Errorf("header %s = %q, want %q", k, got.Header().Get(k), want)
				}
			}
		})
	}

	t.Run("asterisk request URI", func(t *testing.T) {
		r := httptest.NewRequest("OPTIONS", "http://example.test/", nil)
		r.RequestURI = "*"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusBadRequest || w.Header().Get("Connection") != "close" {
			t.Fatalf("got %d %v, want 400 Connection: close", w.Code, w.Header())
		}
	})

	t.Run("nested inside parent ServeMux clears parent path values", func(t *testing.T) {
		parent := http.NewServeMux()
		parent.Handle("/{outer...}", h)
		r := httptest.NewRequest("GET", "http://example.test/items", nil)
		w := httptest.NewRecorder()
		parent.ServeHTTP(w, r)
		if w.Code != 200 || w.Header().Get("X-Pattern") != "GET /items" {
			t.Fatalf("got %d pattern=%q body=%q", w.Code, w.Header().Get("X-Pattern"), w.Body.String())
		}
	})

	t.Run("ResponseWriter unwrap reaches security profileWriter through fallback", func(t *testing.T) {
		site := configuredSiteFixture()
		sh, err := New([]Site{site}, func(_ Site, rt Route) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				security.EnableWASM(w)
				w.WriteHeader(http.StatusNoContent)
				if err := http.NewResponseController(w).Flush(); err != nil {
					t.Errorf("Flush failed: %v", err)
				}
			})
		})
		if err != nil {
			t.Fatal(err)
		}
		wrapped := security.Wrap(sh, security.Options{AllowWASM: true})
		got := request(wrapped, "GET", "example.test", "/items/42")
		if got.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want 204", got.Code)
		}
		if csp := got.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "'wasm-unsafe-eval'") {
			t.Fatalf("CSP = %q, want wasm-unsafe-eval via Unwrap", csp)
		}
	})
}

func TestConfiguredStaticDiscoveryPrecedenceAndMethods(t *testing.T) {
	t.Run("static discovery beats wildcard GET and merges wildcard POST methods", func(t *testing.T) {
		site := Site{
			ID:     "www",
			Hosts:  []string{"example.test"},
			Config: &completeness.Config{},
			Static: fstest.MapFS{"robots.txt": {Data: []byte("static-robots")}},
			Routes: []Route{
				{Kind: "page", Method: "GET", Path: "/{slug}", File: "routes/[slug]/+page.alela"},
				{Kind: "api", Method: "POST", Path: "/{slug}", File: "routes/[slug]/+post.go"},
				{Kind: "fallback", File: "routes/+404.alela"},
			},
		}
		h, err := New([]Site{site}, func(_ Site, rt Route) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, "%s:%s:%s", rt.Kind, rt.Method, r.PathValue("slug"))
			})
		})
		if err != nil {
			t.Fatal(err)
		}
		if got := request(h, "GET", "example.test", "/robots.txt"); got.Code != 200 || got.Body.String() != "static-robots" {
			t.Fatalf("GET /robots.txt: %d %q", got.Code, got.Body.String())
		}
		if got := request(h, "HEAD", "example.test", "/robots.txt"); got.Code != 200 || got.Body.Len() != 0 {
			t.Fatalf("HEAD /robots.txt: %d %q", got.Code, got.Body.String())
		}
		if got := request(h, "GET", "example.test", "/%72obots.txt"); got.Code != 200 || got.Body.String() != "static-robots" {
			t.Fatalf("GET /%%72obots.txt: %d %q", got.Code, got.Body.String())
		}
		if got := request(h, "POST", "example.test", "/robots.txt"); got.Code != 200 || got.Body.String() != "api:POST:robots.txt" {
			t.Fatalf("POST /robots.txt: %d %q", got.Code, got.Body.String())
		}
		if got := request(h, "DELETE", "example.test", "/robots.txt"); got.Code != 405 || got.Header().Get("Allow") != "GET, HEAD, POST" {
			t.Fatalf("DELETE /robots.txt: %d Allow=%q", got.Code, got.Header().Get("Allow"))
		}
		if got := request(h, "GET", "example.test", "/other"); got.Code != 200 || got.Body.String() != "page:GET:other" {
			t.Fatalf("GET /other: %d %q", got.Code, got.Body.String())
		}
		if got := request(h, "GET", "example.test", "/robots.txt/"); got.Code != 404 || got.Body.String() != "fallback::" {
			t.Fatalf("GET /robots.txt/: %d %q", got.Code, got.Body.String())
		}
	})

	t.Run("explicit GET route beats static discovery and built-in", func(t *testing.T) {
		site := Site{
			ID:     "www",
			Hosts:  []string{"example.test"},
			Config: &completeness.Config{},
			Static: fstest.MapFS{"robots.txt": {Data: []byte("static-robots")}},
			Routes: []Route{
				{Kind: "api", Method: "GET", Path: "/robots.txt", File: "routes/robots.txt/+get.go"},
			},
		}
		h, err := New([]Site{site}, func(_ Site, rt Route) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, "explicit:%s", r.Pattern)
			})
		})
		if err != nil {
			t.Fatal(err)
		}
		if got := request(h, "GET", "example.test", "/robots.txt"); got.Code != 200 || got.Body.String() != "explicit:GET /robots.txt" {
			t.Fatalf("GET /robots.txt: %d %q", got.Code, got.Body.String())
		}
		if got := request(h, "HEAD", "example.test", "/robots.txt"); got.Code != 200 {
			t.Fatalf("HEAD /robots.txt: %d", got.Code)
		}
		if got := request(h, "POST", "example.test", "/robots.txt"); got.Code != 405 || got.Header().Get("Allow") != "GET, HEAD" {
			t.Fatalf("POST /robots.txt: %d Allow=%q", got.Code, got.Header().Get("Allow"))
		}
	})

	t.Run("static GET coexists with explicit HEAD and POST on discovery path", func(t *testing.T) {
		site := Site{
			ID:     "www",
			Hosts:  []string{"example.test"},
			Config: &completeness.Config{},
			Static: fstest.MapFS{"robots.txt": {Data: []byte("static-robots")}},
			Routes: []Route{
				{Kind: "api", Method: "HEAD", Path: "/robots.txt", File: "routes/robots.txt/+head.go"},
				{Kind: "api", Method: "POST", Path: "/robots.txt", File: "routes/robots.txt/+post.go"},
			},
		}
		h, err := New([]Site{site}, func(_ Site, rt Route) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-Explicit", rt.Method)
				w.Header().Set("X-Pattern", r.Pattern)
				if rt.Method != "HEAD" {
					fmt.Fprintf(w, "explicit:%s", rt.Method)
				}
			})
		})
		if err != nil {
			t.Fatal(err)
		}
		if got := request(h, "GET", "example.test", "/robots.txt"); got.Code != 200 || got.Body.String() != "static-robots" {
			t.Fatalf("GET /robots.txt: %d %q", got.Code, got.Body.String())
		}
		if got := request(h, "HEAD", "example.test", "/robots.txt"); got.Code != 200 || got.Header().Get("X-Explicit") != "HEAD" || got.Header().Get("X-Pattern") != "HEAD /robots.txt" {
			t.Fatalf("HEAD /robots.txt: %d headers=%v", got.Code, got.Header())
		}
		if got := request(h, "POST", "example.test", "/robots.txt"); got.Code != 200 || got.Body.String() != "explicit:POST" || got.Header().Get("X-Pattern") != "POST /robots.txt" {
			t.Fatalf("POST /robots.txt: %d %q headers=%v", got.Code, got.Body.String(), got.Header())
		}
		if got := request(h, "DELETE", "example.test", "/robots.txt"); got.Code != 405 || got.Header().Get("Allow") != "GET, HEAD, POST" {
			t.Fatalf("DELETE /robots.txt: %d Allow=%q", got.Code, got.Header().Get("Allow"))
		}
	})

	t.Run("configured site without static discovery files preserves fallback and methods", func(t *testing.T) {
		site := Site{
			ID:     "www",
			Hosts:  []string{"example.test"},
			Config: &completeness.Config{},
			Routes: []Route{
				{Kind: "page", Method: "GET", Path: "/{slug}", File: "routes/[slug]/+page.alela"},
				{Kind: "fallback", File: "routes/+404.alela"},
			},
		}
		h, err := New([]Site{site}, func(_ Site, rt Route) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, "%s:%s", rt.Kind, r.PathValue("slug"))
			})
		})
		if err != nil {
			t.Fatal(err)
		}
		if got := request(h, "GET", "example.test", "/robots.txt"); got.Code != 200 || !strings.Contains(got.Body.String(), "Disallow: /") {
			t.Fatalf("GET /robots.txt: %d %q", got.Code, got.Body.String())
		}
		if got := request(h, "POST", "example.test", "/robots.txt"); got.Code != 405 || got.Header().Get("Allow") != "GET, HEAD" {
			t.Fatalf("POST /robots.txt: %d Allow=%q", got.Code, got.Header().Get("Allow"))
		}
		if got := request(h, "GET", "example.test", "/a/b"); got.Code != 404 || got.Body.String() != "fallback:" {
			t.Fatalf("GET /a/b: %d %q", got.Code, got.Body.String())
		}
	})
}

func TestConfiguredCleanAndAssetPaths(t *testing.T) {
	site := Site{
		ID:     "www",
		Hosts:  []string{"example.test"},
		Config: &completeness.Config{},
		Static: fstest.MapFS{"app.js": {Data: []byte("static-js")}},
		Assets: fstest.MapFS{"runtime.js": {Data: []byte("runtime-js")}},
		Routes: []Route{
			{Kind: "page", Method: "GET", Path: "/{$}", File: "routes/+page.alela"},
			{Kind: "page", Method: "GET", Path: "/items", File: "routes/items/+page.alela"},
			{Kind: "page", Method: "GET", Path: "/items/", File: "routes/items-sub/+page.alela"},
			{Kind: "page", Method: "GET", Path: "/static-page", File: "routes/static-page/+page.alela"},
			{Kind: "page", Method: "GET", Path: "/_alela-page", File: "routes/_alela-page/+page.alela"},
			{Kind: "page", Method: "GET", Path: "/a/.b", File: "routes/a/.b/+page.alela"},
			{Kind: "page", Method: "GET", Path: "/a/...", File: "routes/a/.../+page.alela"},
		},
	}
	h, err := New([]Site{site}, func(_ Site, rt Route) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, r.Pattern)
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		target   string
		wantCode int
		wantLoc  string
		wantBody string
	}{
		{"/", 200, "", "GET /{$}"},
		{"//", 307, "/", ""},
		{"/.", 307, "/", ""},
		{"/./", 307, "/", ""},
		{"/..", 307, "/", ""},
		{"/../", 307, "/", ""},
		{"/items", 200, "", "GET /items"},
		{"/items/", 200, "", "GET /items/"},
		{"/items//", 307, "/items/", ""},
		{"/items/.", 307, "/items", ""},
		{"/items/..", 307, "/", ""},
		{"/items/./a", 307, "/items/a", ""},
		{"/items/../items", 307, "/items", ""},
		{"/a/.b", 200, "", "GET /a/.b"},
		{"/a/...", 200, "", "GET /a/..."},
		{"/static", 307, "/static/", ""},
		{"/static/", 404, "", ""},
		{"/static/app.js", 200, "", "static-js"},
		{"/static-page", 200, "", "GET /static-page"},
		{"/_alela", 307, "/_alela/", ""},
		{"/_alela/", 404, "", ""},
		{"/_alela/runtime.js", 200, "", "runtime-js"},
		{"/_alela-page", 200, "", "GET /_alela-page"},
	} {
		got := request(h, "GET", "example.test", tc.target)
		if got.Code != tc.wantCode {
			t.Errorf("GET %s: status = %d, want %d (loc=%q body=%q)", tc.target, got.Code, tc.wantCode, got.Header().Get("Location"), got.Body.String())
		}
		if tc.wantLoc != "" && got.Header().Get("Location") != tc.wantLoc {
			t.Errorf("GET %s: Location = %q, want %q", tc.target, got.Header().Get("Location"), tc.wantLoc)
		}
		if tc.wantBody != "" && got.Body.String() != tc.wantBody {
			t.Errorf("GET %s: body = %q, want %q", tc.target, got.Body.String(), tc.wantBody)
		}
	}
}

func TestWithFallbackEdgeCases(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /empty", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("GET /own404/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, "own:%s", r.PathValue("id"))
	})
	fallback := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Fallback", "1")
		w.Header().Set("X-Pattern", r.Pattern)
		io.WriteString(w, "custom-404")
	})
	h := withFallback(mux, fallback)

	t.Run("empty 200 handler does not trigger fallback", func(t *testing.T) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "http://example.test/empty", nil))
		if w.Code != 200 || w.Body.Len() != 0 || w.Header().Get("X-Fallback") != "" {
			t.Fatalf("got %d %q %v", w.Code, w.Body.String(), w.Header())
		}
	})

	t.Run("matched handler writing 404 does not trigger fallback", func(t *testing.T) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "http://example.test/own404/abc", nil))
		if w.Code != 404 || w.Body.String() != "own:abc" || w.Header().Get("X-Fallback") != "" {
			t.Fatalf("got %d %q %v", w.Code, w.Body.String(), w.Header())
		}
	})

	t.Run("dirty missing path redirects instead of triggering fallback", func(t *testing.T) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "http://example.test//missing", nil))
		if w.Code != 307 || w.Header().Get("Location") != "/missing" || w.Header().Get("X-Fallback") != "" {
			t.Fatalf("got %d %q %v", w.Code, w.Body.String(), w.Header())
		}
	})

	t.Run("method not allowed preserves Allow header and does not trigger fallback", func(t *testing.T) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "http://example.test/empty", nil))
		if w.Code != 405 || w.Header().Get("Allow") != "GET, HEAD" || w.Header().Get("X-Fallback") != "" {
			t.Fatalf("got %d %q %v", w.Code, w.Body.String(), w.Header())
		}
	})

	t.Run("missing route runs fallback without text/plain pollution and restores pattern", func(t *testing.T) {
		r := httptest.NewRequest("GET", "http://example.test/missing", nil)
		r.Pattern = "/"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 404 || w.Body.String() != "custom-404" || w.Header().Get("X-Fallback") != "1" || w.Header().Get("X-Pattern") != "/" {
			t.Fatalf("got %d %q %v", w.Code, w.Body.String(), w.Header())
		}
	})

	t.Run("missing route HTML fallback is not polluted with text/plain from http.NotFound", func(t *testing.T) {
		htmlFallback := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			io.WriteString(w, "<!doctype html><html><body>not found</body></html>")
		})
		hh := withFallback(mux, htmlFallback)
		w := httptest.NewRecorder()
		hh.ServeHTTP(w, httptest.NewRequest("GET", "http://example.test/missing", nil))
		if w.Code != 404 || w.Header().Get("Content-Type") != "" || w.Header().Get("X-Content-Type-Options") != "" {
			t.Fatalf("got %d headers=%v, want unpolluted headers", w.Code, w.Header())
		}
	})
}

type benchSink struct {
	h      http.Header
	status int
}

func (s *benchSink) Header() http.Header         { return s.h }
func (s *benchSink) WriteHeader(status int)      { s.status = status }
func (s *benchSink) Write(p []byte) (int, error) { return len(p), nil }

func BenchmarkConfiguredDispatch(b *testing.B) {
	cases := []struct {
		name        string
		method      string
		target      string
		pattern     string
		wantID      string
		wantStatus  int
		configured  bool
		fallback    bool
		staticFiles fstest.MapFS
	}{
		{name: "unconfigured-exact", method: "GET", target: "/items/42", pattern: "/items/42", wantStatus: 204},
		{name: "unconfigured-param", method: "GET", target: "/items/42", pattern: "/items/{id}", wantID: "42", wantStatus: 204},
		{name: "exact", method: "GET", target: "/items/42", pattern: "/items/42", wantStatus: 204, configured: true},
		{name: "exact-static-paths", method: "GET", target: "/items/42", pattern: "/items/42", wantStatus: 204, configured: true, staticFiles: fstest.MapFS{"robots.txt": {Data: []byte("ok")}}},
		{name: "exact-fallback", method: "GET", target: "/items/42", pattern: "/items/42", wantStatus: 204, configured: true, fallback: true, staticFiles: fstest.MapFS{"robots.txt": {Data: []byte("ok")}}},
		{name: "param", method: "GET", target: "/items/42", pattern: "/items/{id}", wantID: "42", wantStatus: 204, configured: true},
		{name: "param-static-paths", method: "GET", target: "/items/42", pattern: "/items/{id}", wantID: "42", wantStatus: 204, configured: true, staticFiles: fstest.MapFS{"robots.txt": {Data: []byte("ok")}}},
		{name: "param-fallback", method: "GET", target: "/items/42", pattern: "/items/{id}", wantID: "42", wantStatus: 204, configured: true, fallback: true, staticFiles: fstest.MapFS{"robots.txt": {Data: []byte("ok")}}},
		{name: "post-param-fallback", method: "POST", target: "/items/42", pattern: "/items/{id}", wantID: "42", wantStatus: 204, configured: true, fallback: true, staticFiles: fstest.MapFS{"robots.txt": {Data: []byte("ok")}}},
		{name: "fallback-404", method: "GET", target: "/missing/page", pattern: "/items/{id}", wantStatus: 404, configured: true, fallback: true, staticFiles: fstest.MapFS{"robots.txt": {Data: []byte("ok")}}},
		{name: "discovery-builtin", method: "GET", target: "/robots.txt", pattern: "/items/{id}", wantStatus: 200, configured: true, fallback: true},
		{name: "discovery-static", method: "GET", target: "/robots.txt", pattern: "/items/{id}", wantStatus: 200, configured: true, fallback: true, staticFiles: fstest.MapFS{"robots.txt": {Data: []byte("User-agent: *\nAllow: /\n")}}},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			site := Site{
				ID:     "www",
				Hosts:  []string{"example.test"},
				Static: tc.staticFiles,
				Routes: []Route{
					{Kind: "api", Method: tc.method, Path: tc.pattern},
				},
			}
			if tc.configured {
				site.Config = &completeness.Config{}
			}
			if tc.fallback {
				site.Routes = append(site.Routes, Route{Kind: "fallback"})
			}
			h, err := New([]Site{site}, func(_ Site, rt Route) http.Handler {
				if rt.Kind == "fallback" {
					return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
						w.WriteHeader(http.StatusNotFound)
					})
				}
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Pattern != tc.method+" "+tc.pattern {
						b.Fatalf("pattern = %q", r.Pattern)
					}
					if tc.wantID != "" && r.PathValue("id") != tc.wantID {
						b.Fatalf("id = %q", r.PathValue("id"))
					}
					w.WriteHeader(http.StatusNoContent)
				})
			})
			if err != nil {
				b.Fatal(err)
			}
			r := httptest.NewRequest(tc.method, "http://example.test"+tc.target, nil)
			w := &benchSink{h: make(http.Header)}
			b.ReportAllocs()
			for b.Loop() {
				clear(w.h)
				w.status = 0
				r.Pattern = ""
				h.ServeHTTP(w, r)
				if tc.wantStatus != 200 && w.status != tc.wantStatus {
					b.Fatalf("status = %d, want %d", w.status, tc.wantStatus)
				}
			}
		})
	}
}

func BenchmarkConfiguredDispatchWithSecurity(b *testing.B) {
	for _, tc := range []struct {
		name     string
		pattern  string
		wantID   string
		fallback bool
	}{
		{name: "exact", pattern: "/items/42"},
		{name: "exact-fallback", pattern: "/items/42", fallback: true},
		{name: "param", pattern: "/items/{id}", wantID: "42"},
		{name: "param-fallback", pattern: "/items/{id}", wantID: "42", fallback: true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			site := Site{
				ID:     "www",
				Hosts:  []string{"example.test"},
				Config: &completeness.Config{},
				Static: fstest.MapFS{"robots.txt": {Data: []byte("ok")}},
				Routes: []Route{
					{Kind: "api", Method: "GET", Path: tc.pattern},
				},
			}
			if tc.fallback {
				site.Routes = append(site.Routes, Route{Kind: "fallback"})
			}
			h, err := New([]Site{site}, func(_ Site, rt Route) http.Handler {
				if rt.Kind == "fallback" {
					return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
						w.WriteHeader(http.StatusNotFound)
					})
				}
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Pattern != "GET "+tc.pattern || (tc.wantID != "" && r.PathValue("id") != tc.wantID) {
						b.Fatalf("pattern=%q id=%q", r.Pattern, r.PathValue("id"))
					}
					w.WriteHeader(http.StatusNoContent)
				})
			})
			if err != nil {
				b.Fatal(err)
			}
			h = security.Wrap(h, security.Options{})
			r := httptest.NewRequest("GET", "http://example.test/items/42", nil)
			w := &benchSink{h: make(http.Header)}
			b.ReportAllocs()
			for b.Loop() {
				clear(w.h)
				w.status = 0
				r.Pattern = ""
				h.ServeHTTP(w, r)
				if w.status != http.StatusNoContent || w.h.Get("Content-Security-Policy") == "" {
					b.Fatalf("status=%d csp=%q", w.status, w.h.Get("Content-Security-Policy"))
				}
			}
		})
	}
}
