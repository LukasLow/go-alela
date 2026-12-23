package routes

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func writeFixture(t *testing.T, root, filename, content string) {
	t.Helper()
	file := filepath.Join(root, filepath.FromSlash(filename))
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func request(handler http.Handler, method, host, target string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, nil)
	r.Host = host
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, r)
	return response
}

func TestScanAndDispatch(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{
		"sites/blog/routes/+page.alela",
		"sites/blog/routes/+404.alela",
		"sites/blog/routes/(content)/posts/[slug]/+page.alela",
		"sites/blog/routes/(content)/posts/[slug]/+post.go",
		"sites/blog/routes/posts/new/+page.alela",
		"sites/blog/routes/docs/[...rest]/+get.go",
		"sites/blog/routes/meta space/+page.alela",
		"sites/shop/routes/+page.alela",
	} {
		writeFixture(t, root, name, "")
	}
	writeFixture(t, root, "sites/blog/site.json", `{"hosts":["Blog.Example", "localhost"]}`)
	writeFixture(t, root, "sites/shop/site.json", `{"hosts":["shop.example"]}`)
	sites, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(sites) != 2 || sites[0].ID != "blog" || len(sites[0].Routes) != 7 {
		t.Fatalf("unexpected sites %#v", sites)
	}
	names := make(map[string]bool)
	for _, route := range sites[0].Routes {
		if names[route.Name] || !filepath.IsAbs(route.File) {
			t.Fatalf("invalid route %#v", route)
		}
		names[route.Name] = true
	}

	handler, err := New(sites, func(site Site, route Route) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if route.Kind == "fallback" {
				w.Header().Set("X-Fallback", site.ID)
			}
			fmt.Fprintf(w, "%s:%s:%s:%s", site.ID, route.Path, r.PathValue("slug"), r.PathValue("rest"))
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		method, host, target string
		code                 int
		want                 string
	}{
		{"GET", "BLOG.EXAMPLE.:8080", "/", 200, "blog:/{$}::"},
		{"HEAD", "localhost", "/posts/new", 200, "blog:/posts/new::"},
		{"GET", "localhost", "/posts/new", 200, "blog:/posts/new::"},
		{"POST", "localhost", "/posts/new", 200, "blog:/posts/{slug}:new:"},
		{"GET", "localhost", "/posts/a%20b", 200, "blog:/posts/{slug}:a b:"},
		{"GET", "localhost", "/docs/go/http", 200, "blog:/docs/{rest...}::go/http"},
		{"GET", "localhost", "/docs", 307, ""},
		{"GET", "localhost", "/meta%20space", 200, "blog:/meta%20space::"},
		{"DELETE", "localhost", "/posts/new", 405, ""},
		{"GET", "localhost", "/missing", 404, "blog:::"},
		{"GET", "shop.example", "/", 200, "shop:/{$}::"},
		{"GET", "shop.example", "/posts/new", 404, "404 page not found"},
		{"GET", "other.example", "/", 421, ""},
		{"GET", "localhost@shop.example", "/", 421, ""},
		{"GET", "localhost:bogus", "/", 421, ""},
		{"GET", "localhoſt", "/", 421, ""},
	} {
		t.Run(test.method+" "+test.host+test.target, func(t *testing.T) {
			got := request(handler, test.method, test.host, test.target)
			if got.Code != test.code || !strings.Contains(got.Body.String(), test.want) {
				t.Fatalf("got %d %q, want %d %q", got.Code, got.Body.String(), test.code, test.want)
			}
			if test.code == 405 && got.Header().Get("Allow") != "GET, HEAD, POST" {
				t.Fatalf("Allow = %q", got.Header().Get("Allow"))
			}
			if test.want == "blog:::" && got.Header().Get("X-Fallback") != "blog" {
				t.Fatalf("fallback headers were lost: %v", got.Header())
			}
		})
	}
}

func TestScanRejectsConflicts(t *testing.T) {
	for _, test := range []struct {
		first, second string
		want          string
	}{
		{"[id]/+page.alela", "[slug]/+get.go", "conflict"},
		{"(a)/+page.alela", "(b)/+page.alela", "conflict"},
		{"[...rest]/extra/+page.alela", "", "last path segment"},
		{"[slug]/[slug]/+page.alela", "", "duplicate wildcard"},
		{"posts/+404.alela", "", "directly in the routes directory"},
		{"[bad-name]/+page.alela", "", "invalid parameter name"},
	} {
		t.Run(test.first, func(t *testing.T) {
			root := t.TempDir()
			writeFixture(t, root, "routes/"+test.first, "")
			if test.second != "" {
				writeFixture(t, root, "routes/"+test.second, "")
			}
			if _, err := Scan(root); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Scan error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestStaticAssets(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "routes/+page.alela", "")
	writeFixture(t, root, "routes/secret.txt", "secret")
	writeFixture(t, root, "static/visible.txt", "on disk")
	writeFixture(t, root, "static/.hidden", "hidden")
	if err := os.Symlink("../routes/secret.txt", filepath.Join(root, "static", "escaped.txt")); err != nil {
		t.Logf("symlink test unavailable: %v", err)
	}
	sites, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	sites[0].Assets = fstest.MapFS{"runtime.js": {Data: []byte("embedded runtime")}}
	resolver := func(Site, Route) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "home") })
	}
	handler, err := New(sites, resolver)
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		method, host, target string
		code                 int
		want                 string
	}{
		{"GET", "another.example", "/", 200, "home"},
		{"GET", "[::1]:8080", "/", 200, "home"},
		{"GET", "bad host", "/", 421, ""},
		{"GET", "localKost", "/", 421, ""},
		{"GET", "localhost", "/static/visible.txt", 200, "on disk"},
		{"GET", "localhost", "/static/escaped.txt", 404, ""},
		{"GET", "localhost", "/static/.hidden", 404, ""},
		{"GET", "localhost", "/static/%2e%2e/routes/secret.txt", 404, ""},
		{"GET", "localhost", "/static/", 404, ""},
		{"POST", "localhost", "/static/visible.txt", 405, ""},
		{"GET", "localhost", "/_alela/runtime.js", 200, "embedded runtime"},
		{"GET", "localhost", "/_alela/visible.txt", 404, ""},
	} {
		t.Run(test.method+" "+test.host+test.target, func(t *testing.T) {
			response := request(handler, test.method, test.host, test.target)
			if response.Code != test.code || !strings.Contains(response.Body.String(), test.want) {
				t.Fatalf("got %d %q, want %d %q", response.Code, response.Body.String(), test.code, test.want)
			}
		})
	}

	sites[0].Static = fstest.MapFS{"visible.txt": {Data: []byte("embedded static")}}
	handler, err = New(sites, resolver)
	if err != nil {
		t.Fatal(err)
	}
	if response := request(handler, "GET", "localhost", "/static/visible.txt"); response.Body.String() != "embedded static" {
		t.Fatalf("got %d %q, want embedded file", response.Code, response.Body.String())
	}
}

func TestDuplicateHostConfiguration(t *testing.T) {
	root := t.TempDir()
	for _, id := range []string{"a", "b"} {
		writeFixture(t, root, "sites/"+id+"/routes/+page.alela", "")
	}
	writeFixture(t, root, "sites/a/site.json", `{"hosts":["Example.Test"]}`)
	writeFixture(t, root, "sites/b/site.json", `{"hosts":["example.test:8080"]}`)
	if _, err := Scan(root); err == nil {
		t.Fatal("Scan accepted a duplicate canonical host")
	}
}
