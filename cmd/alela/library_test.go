package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/LukasLow/go-alela/pkg/audit"
	"github.com/LukasLow/go-alela/pkg/build"
)

func TestLibraryLifecycle(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "off")
	ctx := t.Context()
	base := t.TempDir()
	app, ui := filepath.Join(base, "app"), filepath.Join(base, "ui")
	if err := run(ctx, []string{"init", "--lib", "--module", "example.test/ui", ui}); err != nil {
		t.Fatal(err)
	}
	if err := initProject(ctx, app, false); err != nil {
		t.Fatal(err)
	}
	if _, err := moduleCommand(ctx, app, "mod", "edit", "-replace=example.test/ui=../ui"); err != nil {
		t.Fatal(err)
	}
	t.Chdir(app)
	must := func(args ...string) {
		t.Helper()
		if err := run(ctx, args); err != nil {
			t.Fatal(err)
		}
	}
	must("add", "example.test/ui@v0.0.0")
	if _, err := moduleCommand(ctx, app, "mod", "tidy"); err != nil {
		t.Fatal(err)
	}
	must("update", "example.test/ui@v0.0.1")
	write := func(file, data string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("alela/routes/www/+page.alela", `<use>ui "example.test/ui"</use><html lang="en"><head><title>OK</title></head><body><ui.Button>Hello</ui.Button></body></html>`)
	cache := new(build.ViewCache)
	before, err := initialDevBuild(app, cache, func() error {
		return cache.WithBundle(ctx, app, func() error {
			// Simulate an edit after generation but before the dev server starts.
			write(filepath.Join(ui, "components/Button.alela"), `<a href="/nonexistent">Missing</a><slot/>`)
			return nil
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	after, err := devFingerprint(app, cache)
	if err != nil || before == after {
		t.Fatalf("library edit missed: %v", err)
	}
	if err := build.WithProjectInputs(ctx, app, func(stage, module string, ids []string) error {
		findings, err := audit.CheckProjectInputs(ctx, stage, app, ids, audit.Options{})
		if err != nil {
			return err
		}
		for _, f := range findings {
			if f.Code == "local-url" && strings.Contains(f.File, "example.test/ui/Button.alela") {
				return nil
			}
		}
		t.Fatalf("library not audited: %+v", findings)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	must("remove", "example.test/ui")
	if _, err := moduleCommand(ctx, app, "mod", "tidy"); err != nil {
		t.Fatal(err)
	}
	if err := build.Bundle(ctx, app); err == nil {
		t.Fatal("removed module resolved")
	}
	write(filepath.Join(base, "go.work"), "go 1.27.4\nuse (\n ./app\n ./ui\n)\n")
	t.Setenv("GOWORK", filepath.Join(base, "go.work"))
	if _, err := moduleCommand(ctx, app, "mod", "edit", "-dropreplace=example.test/ui"); err != nil {
		t.Fatal(err)
	}
	must("bundle")
}
func TestLibraryDocs(t *testing.T) {
	root, err := filepath.Abs("../../libraries/alela-ui")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := libraryGuide(t.Context(), root, "libdocs", "", &out); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"## Button", "disabled bool", "children, footer", "<ui.CheckIcon/>", "## Disclosure"} {
		if !strings.Contains(out.String(), part) {
			t.Errorf("missing %s", part)
		}
	}
}

func TestStrictLibraryDiagnostic(t *testing.T) {
	const key = "ALELA_TEST_REDACTION"
	if os.Getenv("ALELA_TEST_CHECK_CHILD") == "1" {
		os.Args = []string{"alela", "check", "--strict", "--secret-env", key}
		main()
		return
	}
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "off")
	app := filepath.Join(t.TempDir(), "app")
	if err := initProject(t.Context(), app, false); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"syntheticSecretValue428", `syntheticSecret"Value428`} {
		src := `<use>ui ` + strconv.Quote("example.test/"+value) + `</use><ui.Button/>`
		if err := os.WriteFile(filepath.Join(app, "alela/routes/www/+page.alela"), []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestStrictLibraryDiagnostic$")
		cmd.Dir = app
		cmd.Env = append(cmd.Environ(), "ALELA_TEST_CHECK_CHILD=1", key+"="+value)
		output, err := cmd.CombinedOutput()
		if err == nil || bytes.Contains(output, []byte("syntheticSecret")) || (!bytes.Contains(output, []byte("diagnostic redacted")) && !bytes.Contains(output, []byte("invalid library module path"))) {
			t.Fatalf("expected a redacted error, got %v: %s", err, output)
		}
	}
}

func TestRemoveRetainsGoImport(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "off")
	ctx := t.Context()
	base := t.TempDir()
	app, ui := filepath.Join(base, "app"), filepath.Join(base, "ui")
	if err := initLibrary(t.Context(), ui, "example.test/ui"); err != nil {
		t.Fatal(err)
	}
	if err := initProject(ctx, app, false); err != nil {
		t.Fatal(err)
	}
	if _, err := moduleCommand(ctx, app, "mod", "edit", "-replace=example.test/ui=../ui", "-require=example.test/ui@v0.0.0"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app, "helper.go"), []byte("package main\nimport _ \"example.test/ui\"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{"add", "remove"} {
		spec := "example.test/ui"
		if op == "add" {
			spec += "@v0.0.0"
		}
		if err := changeLibrary(ctx, app, op, spec); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := moduleCommand(ctx, app, "build", "-mod=readonly", "-o", filepath.Join(base, "app.exe"), "."); err != nil {
		t.Fatal(err)
	}
}

func TestPlaygroundWorkspace(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	base := t.TempDir()
	ui := filepath.Join(base, "preview")
	other := filepath.Join(base, "other")
	if err := initLibrary(t.Context(), ui, ""); err != nil {
		t.Fatal(err)
	}
	if err := initLibrary(t.Context(), other, "example.test/other"); err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(base, "go.work")
	if err := os.WriteFile(work, []byte("go 1.27.4\nuse ./other\n"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOWORK", work)
	// Stop before opening a listener and prove the requested view was compiled.
	if err := os.WriteFile(filepath.Join(ui, "components/Button.alela"), []byte("<OnlyInRequestedLibrary/>"), 0644); err != nil {
		t.Fatal(err)
	}
	err := run(t.Context(), []string{"playground", "-addr", "invalid", ui})
	if err == nil || !strings.Contains(err.Error(), "does not export OnlyInRequestedLibrary") {
		t.Fatalf("wrong preview module: %v", err)
	}
}

func TestPlaygroundLocalDependency(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "off")
	base := t.TempDir()
	ui := filepath.Join(base, "ui")
	icons := filepath.Join(base, "icons")
	if err := initLibrary(t.Context(), ui, "example.test/ui"); err != nil {
		t.Fatal(err)
	}
	if err := initLibrary(t.Context(), icons, "example.test/icons"); err != nil {
		t.Fatal(err)
	}
	if _, err := moduleCommand(t.Context(), ui, "mod", "edit", "-require=example.test/icons@v0.0.0", "-replace=example.test/icons=../icons"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ui, "components/Button.alela"), []byte(`<use>icons "example.test/icons"</use><icons.Missing/>`), 0644); err != nil {
		t.Fatal(err)
	}
	err := run(t.Context(), []string{"playground", "-addr", "invalid", ui})
	if err == nil || !strings.Contains(err.Error(), "example.test/icons does not export Missing") {
		t.Fatalf("unresolved local dependency: %v", err)
	}
}

func TestLibraryAuditIgnoresDraft(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "off")
	base := t.TempDir()
	app, ui := filepath.Join(base, "app"), filepath.Join(base, "ui")
	ctx := t.Context()
	if err := initLibrary(t.Context(), ui, "example.test/ui"); err != nil {
		t.Fatal(err)
	}
	if err := initProject(ctx, app, false); err != nil {
		t.Fatal(err)
	}
	if _, err := moduleCommand(ctx, app, "mod", "edit", "-require=example.test/ui@v0.0.0", "-replace=example.test/ui=../ui"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(app, "alela/routes/www")
	put := func(name, src string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
	}
	put("+page.alela", `<html lang="en"><head><title>OK</title><link rel="stylesheet" href="/static/lib/example.test/ui/styles/tokens.css"></head><body></body></html>`)
	put("draft.alela", `<use>ui "example.test/ui"</use><ui.Button/>`)
	check := func(wantMissing bool) {
		t.Helper()
		if err := build.WithProjectInputs(ctx, app, func(stage, module string, ids []string) error {
			findings, err := audit.CheckProjectInputs(ctx, stage, app, ids, audit.Options{})
			if err != nil {
				return err
			}
			missing := false
			for _, f := range findings {
				if f.Code == "local-url" && strings.Contains(f.Message, "static asset") {
					missing = true
				}
			}
			if missing != wantMissing {
				t.Fatalf("missing asset = %v, want %v, findings: %v", missing, wantMissing, findings)
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	check(true)
	put("+layout.alela", `<use>ui "example.test/ui"</use><ui.Button/><slot/>`)
	check(false)
}

func TestInitLibraryModulePath(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	root := filepath.Join(t.TempDir(), "ui")
	if err := run(t.Context(), []string{"init", "--lib", "--module", "example.test/ui/v1", root}); err == nil {
		t.Fatal("accepted invalid /v1 suffix")
	}
	if err := run(t.Context(), []string{"init", "--lib", "--module", "example.test/ui/v2", root}); err != nil {
		t.Fatal(err)
	}
}

func TestPlaygroundMajorVersions(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "off")
	for _, module := range []string{"example.test/ui/v2", "gopkg.in/example.v2", "gopkg.in/example.v3-unstable"} {
		t.Run(module, func(t *testing.T) {
			ui := filepath.Join(t.TempDir(), "ui")
			if err := initLibrary(t.Context(), ui, module); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(ui, "components/Button.alela"), []byte("<OnlyInRequestedLibrary/>"), 0644); err != nil {
				t.Fatal(err)
			}
			err := run(t.Context(), []string{"playground", "-addr", "invalid", ui})
			if err == nil || !strings.Contains(err.Error(), module+" does not export OnlyInRequestedLibrary") {
				t.Fatalf("wrong preview module: %v", err)
			}
		})
	}
}
