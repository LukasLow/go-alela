package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/LukasLow/go-alela/pkg/build"
	"github.com/LukasLow/go-alela/pkg/compiler"
)

func libraryGuide(ctx context.Context, root, op, addr string, out io.Writer) error {
	lib, err := build.ReadLibrary(root)
	if err != nil {
		return err
	}
	module, err := moduleCommand(ctx, root, "list", "-m", "-f", "{{.Path}}")
	if err != nil {
		return err
	}
	if !build.ValidLibraryModule(module) {
		return fmt.Errorf("invalid library module %q", module)
	}
	var page, doc strings.Builder
	fmt.Fprintf(&doc, "# %s\n\n```html\n<use>ui %q</use>\n```\n", module, module)
	fmt.Fprintf(&page, `<use>ui %q</use><!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Alela UI playground</title><script src="/_alela/live.js" defer></script>`, module)
	if _, err := os.Stat(filepath.Join(root, "styles/tokens.css")); err == nil {
		fmt.Fprintf(&page, `<link rel="stylesheet" href="/static/lib/%s/styles/tokens.css">`, module)
	}
	fmt.Fprintf(&page, `<link rel="stylesheet" href="/static/style.css"></head><body><main><header><small>ALELA / COMPONENTS</small><h1>Playground</h1><code>%s</code></header><label><input type="checkbox" id="theme"> Alternate theme</label>`, module)
	for _, name := range lib.Exports {
		src, err := lib.Source(name)
		if err != nil {
			return err
		}
		d, err := compiler.Describe(name, src)
		if err != nil {
			return err
		}
		sample, err := os.ReadFile(filepath.Join(root, "examples", name+".alela"))
		if os.IsNotExist(err) {
			sample = []byte("<ui." + name + "/>")
		} else if err != nil {
			return err
		}
		example := strings.TrimSpace(string(sample))
		props := strings.Join(d.Props, "\n")
		slots := strings.Join(d.Slots, ", ")
		fmt.Fprintf(&doc, "\n## %s\n", name)
		fmt.Fprintf(&page, `<section><h2>%s</h2>`, name)
		if props != "" {
			fmt.Fprintf(&doc, "\nProps\n\n```go\n%s\n```\n", props)
			fmt.Fprintf(&page, `<pre>{%q}</pre>`, props)
		}
		if slots != "" {
			fmt.Fprintf(&doc, "\nSlots · %s\n", slots)
			fmt.Fprintf(&page, `<p>Slots · %s</p>`, slots)
		}
		fmt.Fprintf(&doc, "\n```html\n%s\n```\n", example)
		fmt.Fprintf(&page, `<div class="demo">%s</div><pre><code>{%q}</code></pre></section>`, example, example)
	}
	if op == "libdocs" {
		_, err = io.WriteString(out, doc.String())
		return err
	}
	page.WriteString("</main></body></html>")
	app, err := os.MkdirTemp("", "alela-playground-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(app)
	if err = initProject(ctx, app, false); err != nil {
		return err
	}
	if err = playgroundReplacements(ctx, app, root, module); err != nil {
		return err
	}
	// Use a local version matching Go's major suffix without an @latest lookup.
	suffix := `/(v[0-9]+)$`
	if strings.HasPrefix(module, "gopkg.in/") {
		suffix = `[.](v[0-9]+)(-unstable)?$`
	}
	version := "v0.0.0"
	if match := regexp.MustCompile(suffix).FindStringSubmatch(module); match != nil {
		version = match[1] + ".0.0"
	}
	if err = changeLibrary(ctx, app, "add", module+"@"+version); err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(app, "alela/routes/www/+page.alela"), []byte(page.String()), 0644); err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(app, "alela/static/www/style.css"), []byte(playgroundCSS), 0644); err != nil {
		return err
	}
	return run(build.WithoutLibraryWorkspace(ctx), []string{"dev", "-addr", addr, app})
}

const playgroundCSS = `
body { margin: 0; background: #f5f6fa; color: #20283e; font: 16px/1.5 system-ui }
main { max-width: 56rem; margin: auto; padding: 3rem 5vw }
header { margin-bottom: 1.5rem; overflow-wrap: anywhere }
small { color: #3156ce; letter-spacing: .15em; font-weight: 700 }
h1 { font-size: clamp(2rem,7vw,4rem); letter-spacing: -.05em; margin: 0 }
section { margin-top: 2rem; background: white; padding: 1.5rem; border: 1px solid #dce1ed; border-radius: 1rem }
h2 { margin: 0 }
pre { white-space: pre-wrap; overflow-wrap: anywhere; color: #34446d }
.demo { display: flex; flex-wrap: wrap; align-items: center; gap: 1rem; padding: 2rem 1rem; background: #f5f6fa; border-radius: .6rem }
main:has(#theme:checked) { --ui-primary: #006451; --ui-tint: #d3f7df; --ui-radius: 1.5rem }
`

// Go ignores replace directives from dependency modules. Mirror the
// selected library's directives in the temporary app, keeping its runtime.
func playgroundReplacements(ctx context.Context, app, root, module string) error {
	data, err := moduleCommand(ctx, root, "mod", "edit", "-json")
	if err != nil {
		return err
	}
	var deps struct {
		Replace []struct {
			Old, New struct{ Path, Version string }
		}
	}
	if err = json.Unmarshal([]byte(data), &deps); err != nil {
		return err
	}
	args := []string{"mod", "edit", "-replace=" + module + "=" + root}
	for _, rep := range deps.Replace {
		if rep.Old.Path == module || rep.Old.Path == "github.com/LukasLow/go-alela" {
			continue
		}
		old, target := rep.Old.Path, rep.New.Path
		if rep.Old.Version != "" {
			old += "@" + rep.Old.Version
		}
		if rep.New.Version != "" {
			target += "@" + rep.New.Version
		} else if !filepath.IsAbs(target) {
			target = filepath.Join(root, target)
		}
		args = append(args, "-replace="+old+"="+target)
	}
	_, err = moduleCommand(ctx, app, args...)
	return err
}
