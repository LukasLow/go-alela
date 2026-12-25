package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/LukasLow/go-alela/pkg/build"
)

func initProject(ctx context.Context, root string, multiHost bool) error {
	entries, err := os.ReadDir(root)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if len(entries) != 0 {
		return fmt.Errorf("init needs an empty directory")
	}
	name := strings.ToLower(filepath.Base(root))
	if !regexp.MustCompile("^[a-z0-9][a-z0-9_-]*$").MatchString(name) {
		return fmt.Errorf("choose a simple project directory name")
	}
	exe, _ := os.Executable()
	_, src, _, _ := runtime.Caller(0)
	framework := ""
	for _, dir := range []string{os.Getenv("ALELA_SOURCE"), filepath.Dir(filepath.Dir(exe)), filepath.Join(filepath.Dir(src), "../.."), "."} {
		if dir == "" {
			continue
		}
		data, e := os.ReadFile(filepath.Join(dir, "go.mod"))
		if e == nil && strings.HasPrefix(string(data), "module github.com/LukasLow/go-alela\n") {
			framework, _ = filepath.Abs(dir)
			break
		}
	}
	if framework == "" {
		framework = "./alela/runtime"
		if err := build.WriteRuntimeModule(filepath.Join(root, framework)); err != nil {
			return err
		}
	}
	module := "example.com/" + name
	files := map[string]string{
		"go.mod": fmt.Sprintf("module %s\n\ngo 1.27.4\n\nrequire github.com/LukasLow/go-alela v0.0.0\nreplace github.com/LukasLow/go-alela => %q\n", module, framework),
		"main.go": fmt.Sprintf(`package main

import (
 "log"
 "%s/alela"
 "github.com/LukasLow/go-alela/pkg/web"
)

func main() {
 web.Handler = alela.Handler
 if err := web.Run(web.Options{Name:"%s"}); err != nil { log.Fatal(err) }
}
`, module, name),
		"alela/routes/www/+page.alela": `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Pulse · Workspace</title><link rel="stylesheet" href="/static/style.css"></head>
<body><main><p>Pulse / Workspace</p><h1>Service overview</h1><a href="/api/v1/status">Check API status</a></main></body></html>
`,
		"alela/static/www/style.css":                "body{font:18px system-ui;background:#f4f6fb;color:#162338}main{max-width:56rem;margin:14vh auto;padding:2rem}a{color:#2358b7}\n",
		"alela/routes/www/api/v1/status/+api.alela": "GET status.Show\n",
		"pkg/status/status.go": `package status

import "net/http"

func Show(w http.ResponseWriter, r *http.Request) {
 w.Header().Set("Content-Type","application/json")
 w.Write([]byte("{\"status\":\"ok\"}\n"))
}
`,
		".gitignore": "/.alela/\n",
	}
	if multiHost {
		addStarterSites(files, module, name)
	}
	for path, data := range files {
		file := filepath.Join(root, path)
		if err = os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			return err
		}
		f, e := os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
		if e != nil {
			return e
		}
		_, e = f.WriteString(data)
		closeErr := f.Close()
		if e != nil {
			return e
		}
		if closeErr != nil {
			return closeErr
		}
	}
	cmd := exec.CommandContext(ctx, "gofmt", "-w", "main.go", "pkg/status/status.go")
	cmd.Dir = root
	if err = cmd.Run(); err != nil {
		return err
	}
	return build.Bundle(ctx, root)
}

func projectBuild(ctx context.Context, root, output string, cache *build.ViewCache) error {
	project, err := isProject(root)
	if err != nil {
		return err
	}
	if !project {
		return build.Build(ctx, root, output)
	}
	if err := requireMain(ctx, root); err != nil {
		return err
	}
	return cache.WithBundle(ctx, root, func() error { return compileProject(ctx, root, output) })
}

func compileProject(ctx context.Context, root, output string) error {
	dest, err := filepath.Abs(output)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "go", "build", "-trimpath", "-ldflags=-s -w", "-o", dest, ".")
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func requireMain(ctx context.Context, root string) error {
	cmd := exec.CommandContext(ctx, "go", "list", "-e", "-f", "{{.Name}}", ".")
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	data, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("identify executable main package: %w", err)
	}
	if strings.TrimSpace(string(data)) != "main" {
		return fmt.Errorf("expected an executable main package in %s", root)
	}
	return nil
}
