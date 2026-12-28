// Package build assembles a web project into self-contained Go sources.
package build

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/LukasLow/go-alela/pkg/compiler"
	"github.com/LukasLow/go-alela/pkg/routes"
)

func write(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func walk(dir, ext string, visit func(string) error) error {
	return walkInputs(dir, func(path string, d fs.DirEntry) error {
		if d.Type().IsRegular() && strings.HasSuffix(path, ext) {
			return visit(path)
		}
		return nil
	})
}

func walkInputs(dir string, visit func(string, fs.DirEntry) error) error {
	if _, err := os.Lstat(dir); os.IsNotExist(err) {
		return nil
	}
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink not allowed in build inputs: %s", path)
		}
		return visit(path, d)
	})
}

type generator struct {
	libs           *libraries
	external       map[string]bool
	cache          *ViewCache
	root, dir, pkg string
	site           routes.Site
	layouts        map[string]string
	components     map[string]string
	middleware     bool
	serverNames    map[string]string
}

func (g *generator) render(file, name string) error {
	src, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return g.renderSource(file, name, src)
}

func (g *generator) renderSource(file, name string, src []byte) error {
	rel, _ := filepath.Rel(g.root, file)
	if g.external == nil {
		g.external = make(map[string]bool)
	}
	var out []byte
	var err error
	if g.libs != nil && bytes.Contains(src, []byte("<use")) {
		out, err = compiler.CompileWebResolved(filepath.ToSlash(rel), src, g.pkg, name, g.external, g.resolve(""))
	} else {
		out, err = g.cache.compile(filepath.ToSlash(rel), src, g.pkg, name, g.external)
	}
	if err != nil {
		return err
	}
	return write(filepath.Join(g.dir, "view_"+name+".go"), out)
}

// API source files may all use Handle. Give each function a route-local
// generated name while preserving references to it inside its own body.
func (g *generator) server(path, name string) error {
	set := token.NewFileSet()
	source, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var mode parser.Mode
	if bytes.HasPrefix(source, []byte(apiAdapterHeader)) {
		mode = parser.ParseComments
	}
	f, err := parser.ParseFile(set, path, source, mode)
	if err != nil {
		return err
	}
	f.Name.Name = g.pkg
	if name == "" {
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "Middleware" {
				g.middleware = true
			}
		}
	}
	symbol := "Handle"
	if filepath.Base(path) == "+load.go" {
		symbol = "Load"
	}
	if name != "" {
		found := false
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Name.Name != symbol {
				continue
			}
			found = true
			obj := fn.Name.Obj
			ast.Inspect(fn, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && id.Obj == obj && obj != nil {
					id.Name = name
				}
				return true
			})
			fn.Name.Name = name
		}
		if !found {
			return fmt.Errorf("%s: expected func %s", path, symbol)
		}
	}
	var buf bytes.Buffer
	if err = format.Node(&buf, set, f); err != nil {
		return err
	}
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(path), ".go")
	}
	if g.serverNames == nil {
		g.serverNames = map[string]string{}
	}
	if old, ok := g.serverNames[name]; ok {
		return fmt.Errorf("server filename conflict between %s and %s", old, path)
	}
	g.serverNames[name] = path
	return write(filepath.Join(g.dir, "server_"+name+".go"), buf.Bytes())
}

func (g *generator) generate() error {
	if g.root != g.site.Dir {
		if err := g.walkComponents(filepath.Join(g.root, "components")); err != nil {
			return err
		}
	}
	if err := g.walkComponents(filepath.Join(g.site.Dir, "components")); err != nil {
		return err
	}
	if err := walk(filepath.Join(g.site.Dir, "server"), ".go", func(path string) error {
		if strings.HasSuffix(path, "_test.go") {
			return nil
		}
		return g.server(path, "")
	}); err != nil {
		return err
	}
	var handlers strings.Builder
	fmt.Fprintf(&handlers, "package %s\nimport (\"net/http\"; \"github.com/LukasLow/go-alela/pkg/live\")\nvar _ = live.Page\nvar Handlers = map[string]http.Handler{\n", g.pkg)
	for i, route := range g.site.Routes {
		name := fmt.Sprintf("alelaRoute%d", i)
		if route.Kind == "api" {
			if err := g.server(route.File, name); err != nil {
				return err
			}
			fmt.Fprintf(&handlers, "%q:http.HandlerFunc(%s),\n", route.Name, name)
			continue
		}
		if err := g.render(route.File, name); err != nil {
			return err
		}
		loader := "nil"
		if route.Kind == "page" {
			file := filepath.Join(filepath.Dir(route.File), "+load.go")
			if stat, e := os.Lstat(file); e == nil {
				if !stat.Mode().IsRegular() {
					return fmt.Errorf("invalid loader %s", file)
				}
				loader = fmt.Sprintf("alelaLoad%d", i)
				if err := g.server(file, loader); err != nil {
					return err
				}
			} else if !os.IsNotExist(e) {
				return e
			}
		}
		fmt.Fprintf(&handlers, "%q:live.LoadedPage(%s,%s", route.Name, loader, name)
		layouts, err := routeLayouts(g.site, route)
		if err != nil {
			return err
		}
		for _, layout := range layouts {
			fn, ok := g.layouts[layout]
			if !ok {
				fn = fmt.Sprintf("alelaLayout%d", len(g.layouts))
				g.layouts[layout] = fn
				if err := g.render(layout, fn); err != nil {
					return err
				}
			}
			fmt.Fprintf(&handlers, ",%s", fn)
		}
		handlers.WriteString("),\n")
	}
	handlers.WriteString("}\n")
	if g.middleware {
		handlers.WriteString("func init(){for key,h:=range Handlers{Handlers[key]=Middleware(h)}}\n")
	}
	out, err := format.Source([]byte(handlers.String()))
	if err != nil {
		return err
	}
	return write(filepath.Join(g.dir, "registry.go"), out)
}

// Keep layout selection identical for generation and library auditing.
func routeLayouts(site routes.Site, route routes.Route) ([]string, error) {
	var layouts []string
	for dir := filepath.Dir(route.File); dir != site.Dir && dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		layout := filepath.Join(dir, "+layout.alela")
		info, err := os.Lstat(layout)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("invalid layout %s", layout)
		}
		layouts = append(layouts, layout)
	}
	return layouts, nil
}
