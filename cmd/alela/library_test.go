package main

import (
	"bytes"
	"os"
	"path/filepath"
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
	if err := cache.Bundle(ctx, app); err != nil {
		t.Fatal(err)
	}
	before, err := devFingerprint(app, cache)
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(ui, "components/Button.alela"), `<a href="/nonexistent">Missing</a><slot/>`)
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
