// Command alela compiles and serves Alela websites.
package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/LukasLow/go-alela/pkg/audit"
	"github.com/LukasLow/go-alela/pkg/build"
	"github.com/LukasLow/go-alela/pkg/routes"
)

const usage = `Alela Go · web compiler
  alela docs [TOPIC]
  alela init [--multi-host] [DIR]
  alela init --lib [--module PATH] [DIR]
  alela add MODULE[@VERSION]
  alela update MODULE[@VERSION]
  alela remove MODULE
  alela libdocs [DIR]
  alela playground [-addr 127.0.0.1:8080] [DIR]
  alela bundle [DIR]
  alela new NAME
  alela routes [DIR]
  alela check [--strict] [--secret-env NAME] [DIR]
  alela generate -o NEW_DIR [DIR]
  alela build [-o FILE] [DIR]
  alela run [-addr 127.0.0.1:8080] [DIR]
  alela dev [-addr 127.0.0.1:8080] [DIR]
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil && ctx.Err() == nil {
		fmt.Fprintln(os.Stderr, "alela:", err)
		os.Exit(1)
	}
}
func run(ctx context.Context, args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Print(usage)
		return nil
	}
	op := args[0]
	if op == "docs" {
		return writeDocs(os.Stdout, args[1:])
	}
	flags := flag.NewFlagSet(op, flag.ContinueOnError)
	addr := flags.String("addr", "127.0.0.1:8080", "listen address")
	output := flags.String("o", "", "output path")
	var multiHost, library bool
	var module string
	if op == "init" {
		flags.BoolVar(&library, "lib", false, "create a component library")
		flags.StringVar(&module, "module", "", "library module path")
		flags.BoolVar(&multiHost, "multi-host", false, "create www, app and api sites for localhost")
	}
	var strict bool
	var secretEnv []string
	if op == "check" {
		flags.BoolVar(&strict, "strict", false, "audit site release inputs before building")
		flags.Func("secret-env", "check this environment variable's value without printing it (repeatable)", func(name string) error {
			secretEnv = append(secretEnv, name)
			return nil
		})
	}
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if len(secretEnv) > 0 && !strict {
		return fmt.Errorf("--secret-env requires --strict")
	}
	if flags.NArg() > 1 {
		return fmt.Errorf("provide one website directory after the flags")
	}
	if op == "add" || op == "update" || op == "remove" {
		root, err := os.Getwd()
		if err != nil {
			return err
		}
		return changeLibrary(ctx, root, op, flags.Arg(0))
	}
	root := flags.Arg(0)
	if op == "new" {
		return scaffold(root)
	}
	if root == "" {
		root = "."
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	project, err := isProject(root)
	if err != nil {
		return err
	}
	if project {
		switch op {
		case "generate":
			return fmt.Errorf("use alela bundle for projects with alela/routes")
		case "routes":
			return build.WithProjectInputs(ctx, root, func(dir, _ string, ids []string) error {
				return printRoutes(dir, root, ids)
			})
		}
	}
	switch op {
	case "playground", "libdocs":
		return libraryGuide(ctx, root, op, *addr, os.Stdout)
	case "init":
		if library && multiHost || !library && module != "" {
			return fmt.Errorf("use --module with --lib, and --multi-host separately")
		}
		if library {
			return initLibrary(ctx, root, module)
		}
		return initProject(ctx, root, multiHost)
	case "bundle":
		return build.Bundle(ctx, root)
	case "routes", "generate":
		if op == "routes" {
			return printRoutes(root, root, nil)
		}
		sites, err := routes.Scan(root)
		if err != nil {
			return err
		}
		if *output == "" {
			return fmt.Errorf("generate requires -o NEW_DIR")
		}
		if err = os.Mkdir(*output, 0755); err != nil {
			return err
		}
		return build.Generate(ctx, root, *output, sites)
	case "build":
		if *output == "" {
			*output = filepath.Join(root, ".alela", "server")
		}
		if err = projectBuild(ctx, root, *output, nil); err != nil {
			return err
		}
		fmt.Println(*output)
		return nil
	case "check", "run", "dev":
		opts := audit.Options{SecretEnv: secretEnv}
		if strict && !project {
			if err := reportAudit(audit.Check(ctx, root, opts)); err != nil {
				return err
			}
		}
		dir, err := os.MkdirTemp("", "alela-run-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		var cache *build.ViewCache
		if op == "dev" {
			cache = new(build.ViewCache)
		}
		bin := filepath.Join(dir, "server.exe")
		var initial string
		if strict && project {
			err = build.CheckProject(ctx, root, func() error {
				if err := build.WithProjectInputs(ctx, root, func(dir, _ string, ids []string) error {
					return reportAudit(audit.CheckProjectInputs(ctx, dir, root, ids, opts))
				}); err != nil {
					return err
				}
				return requireMain(ctx, root)
			}, func() error { return compileProject(ctx, root, bin) })
			err = opts.Redact(err)
		} else if cache != nil {
			initial, err = initialDevBuild(root, cache, func() error { return projectBuild(ctx, root, bin, cache) })
		} else {
			err = projectBuild(ctx, root, bin, cache)
		}
		if err != nil {
			return err
		}
		if op == "check" {
			if err = audit.CheckArtifact(bin, secretEnv); err != nil {
				return err
			}
			fmt.Println("OK", root)
			return nil
		}
		return serve(ctx, root, bin, *addr, initial, cache)
	default:
		return fmt.Errorf("unknown command %q\n%s", op, usage)
	}
}
func isProject(root string) (bool, error) {
	_, err := os.Lstat(filepath.Join(root, "alela", "routes"))
	if os.IsNotExist(err) {
		return false, nil
	}
	return err == nil, err
}

func printRoutes(dir, root string, ids []string) error {
	sites, err := routes.Scan(dir)
	if err != nil {
		return err
	}
	for i, site := range sites {
		id := site.ID
		if len(ids) != 0 {
			id = ids[i]
		}
		fmt.Printf("%s · %s\n", id, strings.Join(site.Hosts, ", "))
		for _, route := range site.Routes {
			file, err := filepath.Rel(dir, route.File)
			if err != nil {
				return err
			}
			if len(ids) != 0 {
				file = audit.AuthoredPath(root, dir, site, id, file)
			}
			fmt.Printf("  %-7s %-26s %s\n", route.Method, route.Path, file)
		}
	}
	return nil
}

// Record inputs before reading them. Edits during compilation must trigger
// the first reload even when the dependency list is initially unknown.
func initialDevBuild(root string, cache *build.ViewCache, compile func() error) (string, error) {
	start, err := fingerprint(root)
	if err != nil {
		return "", err
	}
	snapshots := map[string]string{}
	cache.OnLibrary = func(dir string) error {
		hash, err := fingerprint(dir)
		snapshots[dir] = hash
		return err
	}
	defer func() { cache.OnLibrary = nil }()
	if err := compile(); err != nil {
		return "", err
	}
	for _, dir := range cache.LibraryRoots() {
		start += snapshots[dir]
	}
	return start, nil
}

func devFingerprint(root string, cache *build.ViewCache) (string, error) {
	result, err := fingerprint(root)
	if err != nil {
		return "", err
	}
	for _, dir := range cache.LibraryRoots() {
		hash, err := fingerprint(dir)
		if os.IsNotExist(err) {
			result += dir + "-missing"
			continue
		}
		if err != nil {
			return "", err
		}
		result += hash
	}
	return result, nil
}

func fingerprint(root string) (string, error) {
	h := sha256.New()
	err := filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if rel != "." && (strings.HasPrefix(name, ".") || name == "target" ||
				name == "node_modules" || rel == filepath.Join("alela", "zz_output")) {
				return filepath.SkipDir
			}
			return nil
		}
		if rel == filepath.Join("alela", "bundle.go") || strings.HasPrefix(name, ".") {
			return nil
		}
		input := strings.HasSuffix(name, ".go") || name == "go.mod" || name == "go.sum" || name == "go.work" || name == "alela.lib.json" || rel == "site.json"
		if !input {
			for _, dir := range []string{"alela", "routes", "sites", "components", "server", "static", "wasm", "assets", "styles"} {
				if strings.HasPrefix(rel, dir+string(filepath.Separator)) {
					input = true
					break
				}
			}
		}
		if input {
			info, err := d.Info()
			if err != nil {
				return err
			}
			fmt.Fprintln(h, rel, info.Size(), info.ModTime().UnixNano())
		}
		return nil
	})
	return string(h.Sum(nil)), err
}

func serve(ctx context.Context, root, bin, addr, last string, cache *build.ViewCache) error {
	var control io.WriteCloser
	start := func(path string) (*exec.Cmd, chan error, error) {
		cmd := exec.Command(path, "-addr", addr)
		cmd.Dir = root
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if runtime.GOOS == "windows" {
			var err error
			control, err = cmd.StdinPipe()
			if err != nil {
				return nil, nil, err
			}
			cmd.Env = append(cmd.Environ(), "ALELA_MANAGED_STDIN=1")
		} else {
			cmd.Env = append(cmd.Environ(), "ALELA_MANAGED_STDIN=0")
		}
		if err := cmd.Start(); err != nil {
			return nil, nil, err
		}
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		return cmd, done, nil
	}
	cmd, done, err := start(bin)
	if err != nil {
		return err
	}
	if cache == nil {
		select {
		case err := <-done:
			return err
		case <-ctx.Done():
			drain(cmd, done, control)
			return ctx.Err()
		}
	}
	candidate := filepath.Join(filepath.Dir(bin), "next-server.exe")
	ticker := time.NewTicker(400 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case err := <-done:
			return err
		case <-ctx.Done():
			drain(cmd, done, control)
			return ctx.Err()
		case <-ticker.C:
			next, err := devFingerprint(root, cache)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				continue
			}
			if next == last {
				continue
			}
			err = projectBuild(ctx, root, candidate, cache)
			// Keep the edit pending while another process owns the project.
			if !errors.Is(err, build.ErrBundleInProgress) {
				last = next
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				continue
			}
			drain(cmd, done, control)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			bin, candidate = candidate, bin
			cmd, done, err = start(bin)
			if err != nil {
				return err
			}
		}
	}
}
func drain(cmd *exec.Cmd, done <-chan error, control io.WriteCloser) {
	var err error
	if control != nil {
		err = control.Close()
	} else {
		err = cmd.Process.Signal(os.Interrupt)
	}
	if err == nil {
		timer := time.NewTimer(6 * time.Second)
		defer timer.Stop()
		select {
		case <-done:
			return
		case <-timer.C:
		}
	}
	_ = cmd.Process.Kill()
	<-done
}

func scaffold(path string) error {
	if path == "" {
		return fmt.Errorf("new requires a directory name")
	}
	if err := os.Mkdir(path, 0755); err != nil {
		return err
	}
	for name, src := range map[string]string{
		"main.go": build.MainSource,
		"routes/+page.alela": `<!doctype html>
<html lang="de">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Alela</title></head>
<body><main><p>Alela · Go</p><h1>Hallo, Welt.</h1><a href="/api/hello/Welt">API öffnen →</a></main></body>
</html>
<style>
:global(body){margin:0;background:#f4f3ea;color:#172e28;font:1.2rem system-ui}
main{max-width:52rem;margin:20vh auto;padding:2rem}h1{font-size:clamp(3rem,9vw,7rem);letter-spacing:-.06em;margin:.2em 0}a{color:#05765b}
</style>
`,
		"routes/api/hello/[name]/+get.go": `//go:build alela

package routes

import (
 "encoding/json"
 "net/http"
)

func Handle(w http.ResponseWriter, r *http.Request) {
 w.Header().Set("Content-Type","application/json")
 json.NewEncoder(w).Encode(map[string]string{"hello": r.PathValue("name")})
}
`,
		".gitignore": ".alela/\n",
	} {
		file := filepath.Join(path, name)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(file, []byte(src), 0644); err != nil {
			return err
		}
	}
	fmt.Println("alela dev", path)
	return nil
}

func reportAudit(findings []audit.Finding, err error) error {
	if err != nil {
		return err
	}
	if len(findings) > 0 {
		for _, finding := range findings {
			fmt.Fprintln(os.Stderr, finding)
		}
		return fmt.Errorf("strict check found %d release issues", len(findings))
	}
	return nil
}
