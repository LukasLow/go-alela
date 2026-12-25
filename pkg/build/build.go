package build

import (
	"bytes"
	"compress/gzip"
	"context"
	_ "embed"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"

	bundle "github.com/LukasLow/go-alela/pkg"
	"github.com/LukasLow/go-alela/pkg/routes"
)

//go:embed main.tmpl
var entry string

func command(ctx context.Context, dir string, env []string, args ...string) error {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), env...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("go %s: %w", args[0], err)
	}
	return nil
}

// Build stages a fresh module so no generated files can overwrite authored sources.
func Build(ctx context.Context, root, output string) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	sites, err := routes.Scan(root)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "alela-build-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err = Generate(ctx, root, dir, sites); err != nil {
		return err
	}
	dest, err := filepath.Abs(output)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}
	return command(ctx, dir, []string{"GOWORK=off"}, "build", "-trimpath", "-ldflags=-s -w", "-o", dest, ".")
}

// Generate emits a standalone Go module in a fresh directory.
func Generate(ctx context.Context, root, dir string, sites []routes.Site) error {
	if err := validateSites(sites); err != nil {
		return err
	}
	runtimeDir, module, err := stageModule(ctx, root, dir)
	if err != nil {
		return err
	}
	if err := writeRuntime(runtimeDir); err != nil {
		return err
	}
	for i, site := range sites {
		name := fmt.Sprintf("site%d", i)
		g := generator{root: root, dir: filepath.Join(dir, "generated", name), pkg: name, site: site, layouts: map[string]string{}, components: map[string]string{}}
		if err = g.generate(); err != nil {
			return err
		}
		if err = assets(ctx, site.Dir, filepath.Join(dir, "public", name)); err != nil {
			return err
		}
	}
	imports := make([]string, len(sites))
	for i := range sites {
		imports[i] = fmt.Sprintf("%s/generated/site%d", module, i)
	}
	data, err := routerSource(sites, imports, false)
	if err != nil {
		return err
	}
	if err = write(filepath.Join(dir, "alela_generated.go"), data); err != nil {
		return err
	}
	mainSource, err := os.ReadFile(filepath.Join(root, "main.go"))
	if os.IsNotExist(err) {
		mainSource = []byte(MainSource)
	} else if err != nil {
		return err
	}
	return write(filepath.Join(dir, "main.go"), mainSource)
}

// WriteRuntimeModule stages the CLI's bundled Go runtime for an application
// without a framework checkout. The caller supplies a fresh directory.
func WriteRuntimeModule(dir string) error {
	if err := write(filepath.Join(dir, "go.mod"), []byte("module "+framework+"\n\ngo 1.25\n")); err != nil {
		return err
	}
	return writeRuntime(dir)
}

func writeRuntime(runtimeDir string) error {
	if err := fs.WalkDir(bundle.Files, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || (path != "LICENSE" && !strings.HasSuffix(path, ".go")) || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, err := bundle.Files.ReadFile(path)
		if err != nil {
			return err
		}
		return write(filepath.Join(runtimeDir, "pkg", path), data)
	}); err != nil {
		return err
	}
	return write(filepath.Join(runtimeDir, "pkg/web/compiled.go"), []byte("package web\nimport \"errors\"\nfunc sourceRun()error{return errors.New(\"missing generated handler\")}\n"))
}

var moduleName = regexp.MustCompile("^[a-zA-Z0-9_-]+$")

func assets(ctx context.Context, site, out string) error {
	base := filepath.Join(site, "static")
	if err := walk(base, "", func(file string) error {
		rel, _ := filepath.Rel(base, file)
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		return write(filepath.Join(out, "static", rel), data)
	}); err != nil {
		return err
	}
	runtime := filepath.Join(out, "runtime")
	for _, file := range []string{"live.js", "wasm.js"} {
		data, err := bundle.Files.ReadFile("client/" + file)
		if err != nil {
			return err
		}
		if err = write(filepath.Join(runtime, file), data); err != nil {
			return err
		}
	}
	wasm := filepath.Join(site, "wasm")
	modules, err := os.ReadDir(wasm)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, mod := range modules {
		if !mod.IsDir() || strings.HasPrefix(mod.Name(), ".") {
			continue
		}
		if !moduleName.MatchString(mod.Name()) {
			return fmt.Errorf("invalid wasm module %s", mod.Name())
		}
		dest := filepath.Join(runtime, mod.Name()+".wasm")
		if err = command(ctx, filepath.Join(wasm, mod.Name()), []string{"GOOS=js", "GOARCH=wasm", "GO111MODULE=auto", "CGO_ENABLED=0"}, "build", "-trimpath", "-ldflags=-s -w", "-o", dest, "."); err != nil {
			return err
		}
		raw, err := os.ReadFile(dest)
		if err != nil {
			return err
		}
		var compressed bytes.Buffer
		writer := gzip.NewWriter(&compressed)
		if _, err = writer.Write(raw); err != nil {
			return err
		}
		if err = writer.Close(); err != nil {
			return err
		}
		if err = write(dest+".gz", compressed.Bytes()); err != nil {
			return err
		}
		if err = os.Remove(dest); err != nil {
			return err
		}
		goroot, err := exec.CommandContext(ctx, "go", "env", "GOROOT").Output()
		if err != nil {
			return err
		}
		js, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(goroot)), "lib", "wasm", "wasm_exec.js"))
		if err != nil {
			return err
		}
		if err = write(filepath.Join(runtime, "wasm_exec.js"), js); err != nil {
			return err
		}
	}
	return nil
}

// MainSource is the editable entry point for a new website.
const MainSource = `package main

import (
 "log"
 "github.com/LukasLow/go-alela/pkg/web"
)

func main() {
 if err := web.Run(web.Options{Name:"Alela",Address:"127.0.0.1:8080"}); err != nil {
  log.Fatal(err)
 }
}
`

func routerSource(sites []routes.Site, imports []string, project bool) ([]byte, error) {
	t, err := template.New("main").Parse(entry)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if project {
		buf.WriteString(generatedHeader)
	}
	if err = t.Execute(&buf, struct {
		Sites   []routes.Site
		Imports []string
		Project bool
	}{sites, imports, project}); err != nil {
		return nil, err
	}
	return format.Source(buf.Bytes())
}
