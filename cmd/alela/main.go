// Command alela compiles and serves Alela websites.
package main

import (
	"context"
	"crypto/sha256"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/LukasLow/go-alela/pkg/audit"
	"github.com/LukasLow/go-alela/pkg/build"
	"github.com/LukasLow/go-alela/pkg/routes"
)

const usage = `Alela Go · web compiler
  alela docs [TOPIC]
  alela init [DIR]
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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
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
	if _, e := os.Stat(filepath.Join(root, "alela", "routes")); e == nil && (op == "routes" || op == "generate" || strict) {
		if op == "generate" {
			return fmt.Errorf("use alela bundle for projects with alela/routes")
		}
		if err := build.WithProjectInputs(ctx, root, func(dir, module string, ids []string) error {
			if op == "routes" {
				return run(ctx, []string{"routes", dir})
			}
			return strictCheck(ctx, dir, secretEnv)
		}); err != nil {
			return err
		}
		if op == "routes" {
			return nil
		}
		strict = false
	}
	switch op {
	case "init":
		return initProject(ctx, root)
	case "bundle":
		return build.Bundle(ctx, root)
	case "routes", "generate":
		sites, err := routes.Scan(root)
		if err != nil {
			return err
		}
		if op == "generate" {
			if *output == "" {
				return fmt.Errorf("generate requires -o NEW_DIR")
			}
			if err = os.Mkdir(*output, 0755); err != nil {
				return err
			}
			return build.Generate(ctx, root, *output, sites)
		}
		for _, s := range sites {
			fmt.Printf("%s · %s\n", s.ID, strings.Join(s.Hosts, ", "))
			for _, r := range s.Routes {
				rel, _ := filepath.Rel(root, r.File)
				fmt.Printf("  %-7s %-26s %s\n", r.Method, r.Path, rel)
			}
		}
		return nil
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
		if strict {
			if err := strictCheck(ctx, root, secretEnv); err != nil {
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
		bin := filepath.Join(dir, "server")
		if err = projectBuild(ctx, root, bin, cache); err != nil {
			return err
		}
		if op == "check" {
			if err = audit.CheckArtifact(bin, secretEnv); err != nil {
				return err
			}
			fmt.Println("OK", root)
			return nil
		}
		return serve(ctx, root, bin, *addr, cache)
	default:
		return fmt.Errorf("unknown command %q\n%s", op, usage)
	}
}
func fingerprint(root string) string {
	h := sha256.New()
	for _, folder := range []string{"alela/external", "alela/routes", "alela/static", "alela/components", "alela/sites", "alela/wasm", "main.go", "go.mod", "go.sum", "pkg", "internal", "site.json", "routes", "sites", "components", "server", "static", "wasm"} {
		filepath.WalkDir(filepath.Join(root, folder), func(path string, d fs.DirEntry, err error) error {
			if err == nil && d.IsDir() && (strings.HasPrefix(d.Name(), ".") || d.Name() == "target" || d.Name() == "node_modules") {
				return filepath.SkipDir
			}
			if err == nil && !d.IsDir() {
				if info, e := d.Info(); e == nil {
					fmt.Fprintln(h, path, info.Size(), info.ModTime().UnixNano())
				}
			}
			return nil
		})
	}
	return string(h.Sum(nil))
}
func serve(ctx context.Context, root, bin, addr string, cache *build.ViewCache) error {
	start := func() (*exec.Cmd, chan error, error) {
		cmd := exec.CommandContext(ctx, bin, "-addr", addr)
		cmd.Dir = root
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			return nil, nil, err
		}
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		return cmd, done, nil
	}
	cmd, done, err := start()
	if err != nil {
		return err
	}
	if cache == nil {
		return <-done
	}
	last := fingerprint(root)
	ticker := time.NewTicker(400 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case err := <-done:
			return err
		case <-ticker.C:
			next := fingerprint(root)
			if next == last {
				continue
			}
			last = next
			if err = projectBuild(ctx, root, bin, cache); err != nil {
				fmt.Fprintln(os.Stderr, err)
				continue
			}
			cmd.Process.Kill()
			<-done
			cmd, done, err = start()
			if err != nil {
				return err
			}
		}
	}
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

func strictCheck(ctx context.Context, root string, secretEnv []string) error {
	findings, err := audit.Check(ctx, root, audit.Options{SecretEnv: secretEnv})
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
