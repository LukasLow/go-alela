package tests

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LukasLow/go-alela/pkg/audit"
	"github.com/LukasLow/go-alela/pkg/build"
)

const page = "alela/routes/www/+page.alela"
const api = "alela/routes/www/api/v1/status/+api.alela"

func TestProject(t *testing.T) {
	s := NewSuite(t)
	// Limit subprocess pressure independently of the machine's core count.
	slots := make(chan struct{}, 3)
	run := func(name, overlay string, fn func(*testing.T, Project)) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			slots <- struct{}{}
			defer func() { <-slots }()
			if overlay != "" {
				overlay = filepath.Join("testdata/projects", overlay)
			}
			fn(t, s.Project(t, overlay))
		})
	}
	run("incremental", "", incremental)
	run("strict-location", "", func(t *testing.T, p Project) {
		p.Write(t, page, strings.Replace(p.Read(t, page), "/static/style.css", "/static/absent.css", 1))
		out, err := p.CLI(t, "check", "--strict")
		if err == nil || !strings.Contains(out, "local-url") {
			t.Fatalf("expected broken link diagnostic, got %q", out)
		}
		if !strings.Contains(filepath.ToSlash(out), page) || !strings.Contains(out, "[www ") {
			t.Errorf("expected authored path and site, got %s", out)
		}
	})
	run("invalid-handler", "bad-api", func(t *testing.T, p Project) {
		err := p.Bundle(t)
		if err == nil {
			t.Fatal("bundle accepted status.DoesNotExist")
		} else if !strings.Contains(err.Error(), "DoesNotExist") {
			t.Fatalf("unexpected failure: %v", err)
		}
	})
	run("starter", "", func(t *testing.T, p Project) {
		if !strings.Contains(p.Read(t, api), "GET status.Show") {
			t.Fatal("starter API not found")
		}
		must(t, p.Bundle(t))
		if !testing.Short() {
			p.OK(t, "check", "--strict")
		}
	})
	run("route-sources", "", func(t *testing.T, p Project) {
		out := filepath.ToSlash(p.OK(t, "routes"))
		if !strings.Contains(out, "www ·") || !strings.Contains(out, page) || !strings.Contains(out, api) {
			t.Errorf("want site www and authored sources, got:\n%s", out)
		}
	})
	run("facade-ownership", "", func(t *testing.T, p Project) {
		const name = "alela/bundle.go"
		edited := p.Read(t, name) + "\n// preserve local edits\n"
		p.Write(t, name, edited)
		err := p.Bundle(t)
		if p.Read(t, name) != edited {
			t.Errorf("bundle.go changed despite local edits (error %v)", err)
		}
	})
	run("generated-ownership", "", func(t *testing.T, p Project) {
		const file = "alela/zz_output/www/notes.txt"
		p.Write(t, file, "mine")
		if p.Bundle(t) == nil || p.Read(t, file) != "mine" {
			t.Error("expected protected unmanaged file")
		}
	})
	run("shared-folder", "components", func(t *testing.T, p Project) {
		must(t, p.Bundle(t))
		got := p.Read(t, "alela/zz_output/www/view_Card.go")
		if !strings.Contains(got, "local") || strings.Contains(got, "SHARED_ONLY") || strings.Contains(got, "rebeccapurple") {
			t.Error("local component must replace the entire shared component including JS and CSS")
		}
	})
	for _, c := range []struct{ name, shared, local string }{
		{"flat-to-folder", "Card.alela", "Card.alela/view.html"},
		{"folder-to-flat", "Card.alela/view.html", "Card.alela"},
		{"normalized-component", "my-card.alela", "MyCard.alela"},
	} {
		run(c.name, "", func(t *testing.T, p Project) {
			p.Write(t, "alela/components/+shared/"+c.shared, "<p>shared</p>")
			p.Write(t, "alela/components/www/"+c.local, "<p>local</p>")
			must(t, p.Bundle(t))
			file := "Card"
			if c.name == "normalized-component" {
				file = "MyCard"
			}
			got := p.Read(t, "alela/zz_output/www/view_"+file+".go")
			if !strings.Contains(got, "local") || strings.Contains(got, "shared") {
				t.Error("expected local component only")
			}
		})
	}
	for _, name := range []string{"main", "public"} {
		run("site-"+name, "", func(t *testing.T, p Project) {
			must(t, os.Rename(p.Path("alela/routes/www"), p.Path("alela/routes/"+name)))
			if err := p.Bundle(t); err != nil {
				if !strings.Contains(err.Error(), name) {
					t.Fatalf("unrelated bundle error: %v", err)
				}
				return // rejecting the reserved name early is also a valid contract
			}
			if name == "main" {
				out, err := command(t.Context(), p.Dir, "go", "list", "-deps", ".")
				if err != nil {
					t.Errorf("accepted a non-importable site: %s", out)
				}
			} else {
				err := filepath.WalkDir(p.Path("alela/zz_output/public"), func(path string, d fs.DirEntry, err error) error {
					if err != nil {
						return err
					}
					if strings.HasSuffix(path, ".go") {
						t.Errorf("generated Go file in embedded assets: %s", d.Name())
					}
					return nil
				})
				if !os.IsNotExist(err) {
					must(t, err)
				}
			}
		})
	}
	for _, path := range []string{"main.go", "alela/sites/www.json"} {
		run("input-link-"+filepath.Base(path), "", func(t *testing.T, p Project) {
			source := filepath.Join(t.TempDir(), "outside")
			body := "{}"
			if path == "main.go" {
				body = p.Read(t, path)
				must(t, os.Remove(p.Path(path)))
			}
			must(t, os.WriteFile(source, []byte(body), 0600))
			must(t, os.MkdirAll(filepath.Dir(p.Path(path)), 0755))
			if err := os.Symlink(source, p.Path(path)); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			if err := p.Bundle(t); err == nil {
				t.Errorf("bundle accepted linked input %s", path)
			}
		})
	}
	for _, path := range []string{"main.go", "pkg/status/status.go", "internal/test/key.go", "alela/external/demo/client.js"} {
		run("audit-"+strings.ReplaceAll(path, "/", "-"), "", func(t *testing.T, p Project) {
			marker := "sk_" + "live_" + strings.Repeat("Z", 25)
			body := "package example\n"
			if path == "main.go" || strings.HasPrefix(path, "pkg/") {
				body = p.Read(t, path)
			}
			if strings.HasSuffix(path, ".js") {
				body = ""
			}
			p.Write(t, path, body+"\n// "+marker+"\n")
			var found bool
			err := build.WithProjectInputs(t.Context(), p.Dir, func(dir, module string, ids []string) error {
				findings, err := audit.Check(t.Context(), dir, audit.Options{})
				for _, f := range findings {
					if strings.Contains(f.String(), marker) {
						t.Fatal("diagnostic disclosed value")
					}
					if f.Code == "secret" {
						found = true
					}
				}
				return err
			})
			must(t, err)
			if !found {
				t.Errorf("no credential diagnostic for %s", path)
			}
		})
	}
	for _, prefix := range []string{"static", "_alela"} {
		run("reserved-"+prefix, "", func(t *testing.T, p Project) {
			p.Write(t, "alela/sites/www.json", fmt.Sprintf(`{"canonical_url":"https://example.test","public":{"/%s/news":{"title":"News"}}}`, prefix))
			p.Write(t, "alela/routes/www/"+prefix+"/news/+page.alela", p.Read(t, page))
			err := build.WithProjectInputs(t.Context(), p.Dir, func(dir, module string, ids []string) error {
				findings, e := audit.Check(t.Context(), dir, audit.Options{})
				if e == nil {
					for _, f := range findings {
						if strings.Contains(f.String(), prefix+"/news") {
							return nil
						}
					}
					t.Errorf("no diagnostic for unreachable /%s/news, got %v", prefix, findings)
				}
				if e != nil && !strings.Contains(e.Error(), prefix) {
					return e
				}
				return nil
			})
			must(t, err)
		})
	}
	run("legacy-external", "", func(t *testing.T, p Project) {
		legacy := t.TempDir()
		must(t, os.MkdirAll(filepath.Join(legacy, "routes"), 0755))
		must(t, os.WriteFile(filepath.Join(legacy, "routes", "+page.alela"), []byte(`<!doctype html><html lang="en"><head><title>Test</title><script type="module" src="/_alela/external/ghost.mjs"></script></head><body><main>Test</main></body></html>`), 0644))
		findings, err := audit.Check(t.Context(), legacy, audit.Options{})
		must(t, err)
		for _, f := range findings {
			if f.Code == "local-url" || f.Code == "wasm-module" {
				return
			}
		}
		t.Errorf("expected diagnostic for missing external module, got %v", findings)
	})
	run("duplicate-method", "", func(t *testing.T, p Project) {
		p.Write(t, api, "GET status.Show\nGET status.Show")
		if err := p.Bundle(t); err == nil {
			t.Fatal("duplicate method accepted")
		}
	})
	if testing.Short() {
		return
	}
	const apps = "testdata/apps"
	entries, err := os.ReadDir(apps)
	must(t, err)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(apps, entry.Name())
		run("app-"+entry.Name(), "", func(t *testing.T, p Project) {
			p.overlay(t, filepath.Join(dir, "repo"))
			must(t, p.Bundle(t))
			expect, err := os.ReadFile(filepath.Join(dir, "want.json"))
			must(t, err)
			p.Write(t, "expectations.json", string(expect))
			p.Write(t, "alela_contract_test.go", `package main
import (
 "testing"
 "example.com/starter/alela"
 "github.com/LukasLow/go-alela/tests"
)
func TestAppContract(t *testing.T){ tests.CheckFile(t,alela.Handler(),"expectations.json") }
`)
			out, err := command(t.Context(), p.Dir, "go", "test", "-count=1", "-run", "^TestAppContract$", ".")
			if err != nil {
				t.Fatalf("generated app: %v\n%s", err, out)
			}
		})
	}
	run("check-missing", "", func(t *testing.T, p Project) {
		must(t, build.CheckBundle(t.Context(), p.Dir))
		for _, path := range []string{"alela/bundle.go", "alela/zz_output"} {
			t.Run(path, func(t *testing.T) {
				q := s.Project(t, "")
				target := q.Path(path)
				must(t, os.RemoveAll(target))
				if err := build.CheckBundle(t.Context(), q.Dir); err == nil || !strings.Contains(err.Error(), "stale") {
					t.Fatalf("missing output accepted or wrong diagnostic: %v", err)
				}
				if _, err := os.Lstat(target); !os.IsNotExist(err) {
					t.Fatalf("check recreated %s: %v", path, err)
				}
			})
		}
	})
	run("dev", "dev", devProbe)
	run("not-executable", "not-executable", func(t *testing.T, p Project) {
		expectRejection(t, p, "main", "check", "--strict")
	})
	run("missing-icon", "missing-icon", func(t *testing.T, p Project) {
		expectRejection(t, p, "missing.svg", "build")
	})
	run("failed-build-keeps-registry", "bad-api", func(t *testing.T, p Project) {
		const path = "alela/zz_output/www/server_alelaRoute1.go"
		old := p.Read(t, path)
		out, err := p.CLI(t, "build")
		if err == nil || !strings.Contains(out, "DoesNotExist") {
			t.Fatalf("expected missing symbol diagnostic, got %q", out)
		}
		if p.Read(t, path) != old {
			t.Error("failed build replaced working API adapter")
		}
		if !strings.Contains(out, "+api.alela") {
			t.Errorf("missing authored location: %s", out)
		}
	})
	run("check-drift", "", func(t *testing.T, p Project) {
		const view = "alela/zz_output/www/view_alelaRoute0.go"
		old := p.Read(t, view)
		p.Write(t, page, strings.ReplaceAll(p.Read(t, page), "Service overview", "New overview"))
		out, err := p.CLI(t, "check", "--strict")
		if p.Read(t, view) != old {
			t.Error("strict check silently rewrote the stale output")
		}
		if err == nil {
			t.Error("strict check did not report drift")
		} else if !strings.Contains(out, "stale") && !strings.Contains(out, "drift") {
			t.Errorf("unexpected diagnostic: %s", out)
		}
	})
	run("public-handler", "public-handler", func(t *testing.T, p Project) {
		out, e := command(t.Context(), p.Dir, "go", "test", "-count=1", "-run", "TestPublicHandler", ".")
		if e != nil {
			t.Fatalf("generated handler: %v\n%s", e, out)
		}
	})
	run("import-shadow", "", func(t *testing.T, p Project) {
		p.Write(t, page, `<go>
import "strings"
strings := strings.ToUpper("/test")
</go><a href={strings}>Test</a>`)
		p.OK(t, "build")
	})
	run("relocated-init", "", func(t *testing.T, p Project) {
		// An ordinary go install can retain runtime.Caller source paths.
		// They must never turn into a dependency on the build machine.
		p.cli = filepath.Join(t.TempDir(), "untrimmed.exe")
		if log, err := command(t.Context(), s.root, "go", "build", "-o", p.cli, "./cmd/alela"); err != nil {
			t.Fatalf("compile CLI: %v %s", err, log)
		}
		out, e := p.CLI(t, "init", "relocated")
		if e != nil {
			t.Fatalf("standalone CLI could not initialize outside the checkout: %s", out)
		}
		if !strings.Contains(p.Read(t, "relocated/go.mod"), "./alela/runtime") || !strings.Contains(p.Read(t, "relocated/alela/runtime/pkg/LICENSE"), "MPL-2.0") {
			t.Fatal("missing standalone runtime or license")
		}
		moved := filepath.Join(t.TempDir(), "moved")
		must(t, os.Rename(p.Path("relocated"), moved))
		if out, err := command(t.Context(), moved, "go", "build", "-mod=readonly", "-o", filepath.Join(t.TempDir(), "server"), "."); err != nil {
			t.Fatalf("plain build after moving application: %v\n%s", err, out)
		}
	})
}

func expectRejection(t *testing.T, p Project, reason string, args ...string) {
	t.Helper()
	out, err := p.CLI(t, args...)
	if err == nil {
		t.Errorf("accepted invalid %s: %s", reason, out)
	} else if !strings.Contains(out, reason) {
		t.Errorf("want error mentioning %q, got %q", reason, out)
	}
}
