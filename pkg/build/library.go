package build

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/LukasLow/go-alela/pkg/compiler"
	"github.com/LukasLow/go-alela/pkg/routes"
)

// Library describes a source module. A manifest is an explicit public API. Other components stay module-private.
type Library struct {
	Version int      `json:"version"`
	Exports []string `json:"exports"`
	files   map[string]libraryFile
}
type libraryFile struct {
	path   string
	folder bool
	public bool
}

// ReadLibrary indexes component names without parsing unused views.
func ReadLibrary(dir string) (*Library, error) {
	data, err := readRegularFile(filepath.Join(dir, "alela.lib.json"), false)
	if err != nil {
		return nil, err
	}
	lib := &Library{files: map[string]libraryFile{}}
	if err = json.Unmarshal(data, lib); err != nil {
		return nil, err
	}
	if lib.Version != 1 || len(lib.Exports) == 0 {
		return nil, fmt.Errorf("expected library version 1 and nonempty exports in %s", dir)
	}
	root := filepath.Join(dir, "components")
	err = visitComponents(root, func(path string, folder bool) error {
		name := componentName(path)
		if !token.IsIdentifier(name) || !ast.IsExported(name) || lib.files[name].path != "" {
			return fmt.Errorf("invalid or duplicate library component %s", path)
		}
		lib.files[name] = libraryFile{path, folder, false}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, name := range lib.Exports {
		f, ok := lib.files[name]
		rel, _ := filepath.Rel(root, f.path)
		if !ok || f.public || strings.Contains("/"+filepath.ToSlash(rel), "/internal/") {
			return nil, fmt.Errorf("missing, internal or duplicate export %q in %s", name, dir)
		}
		f.public = true
		lib.files[name] = f
	}
	return lib, nil
}

// Source returns an assembled public template for documentation tooling.
func (l *Library) Source(name string) ([]byte, error) {
	f := l.files[name]
	if !f.public {
		return nil, fmt.Errorf("unknown export %s", name)
	}
	return componentSource(f.path, f.folder)
}

var libraryModuleName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._~-]*(/[a-zA-Z0-9_~][a-zA-Z0-9._~-]*)+$`)

// ValidLibraryModule accepts concrete module names, never go list patterns.
func ValidLibraryModule(module string) bool {
	return libraryModuleName.MatchString(module) && !strings.Contains(module, "...") && filepath.IsLocal(module)
}

type isolatedLibraryWorkspace struct{}

// WithoutLibraryWorkspace resolves template imports using the application's
// go.mod even if the caller runs inside an unrelated workspace.
func WithoutLibraryWorkspace(ctx context.Context) context.Context {
	return context.WithValue(ctx, isolatedLibraryWorkspace{}, true)
}

// LibraryDir only queries modules in the application's existing Go build list.
func LibraryDir(ctx context.Context, root, module string) (string, error) {
	if !ValidLibraryModule(module) {
		return "", fmt.Errorf("invalid library module path in <use>")
	}
	cmd := exec.CommandContext(ctx, "go", "list", "-mod=readonly", "-m", "-json", module)
	cmd.Dir = root
	if ctx.Value(isolatedLibraryWorkspace{}) == true {
		cmd.Env = append(cmd.Environ(), "GOWORK=off")
	}
	data, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("cannot resolve %s in %s (use alela add or check go.work): %w", module, root, err)
	}
	var mod struct{ Path, Dir string }
	if err = json.Unmarshal(data, &mod); err != nil || mod.Path != module {
		return "", fmt.Errorf("unexpected go list result for %q", module)
	}
	if mod.Dir == "" {
		return "", fmt.Errorf("module %s unavailable locally, run go mod download %s", module, module)
	}
	return mod.Dir, nil
}

// libraries belongs to one site. Compilation follows only reachable edges.
type libraries struct {
	ctx               context.Context
	root, site, audit string
	loaded            map[string]*Library
	states            map[string]string
	cache             *ViewCache
}

func newLibraries(ctx context.Context, root, site string, cache *ViewCache) *libraries {
	return &libraries{ctx: ctx, root: root, site: site, cache: cache, loaded: map[string]*Library{}, states: map[string]string{}}
}

func (l *libraries) load(module string) (*Library, error) {
	if lib := l.loaded[module]; lib != nil {
		return lib, nil
	}
	dir, err := LibraryDir(l.ctx, l.root, module)
	if err != nil {
		return nil, err
	}
	if l.cache != nil {
		if err := l.cache.watchLibrary(dir); err != nil {
			return nil, err
		}
	}
	lib, err := ReadLibrary(dir)
	if err != nil {
		return nil, err
	}
	for _, kind := range []string{"assets", "styles"} {
		base := filepath.Join(dir, kind)
		err = walk(base, "", func(file string) error {
			rel, err := filepath.Rel(base, file)
			if err != nil {
				return err
			}
			target := filepath.Join(l.site, "static", "lib", module, kind, rel)
			if _, err := os.Lstat(target); !os.IsNotExist(err) {
				return fmt.Errorf("library asset conflict: %s", target)
			}
			data, err := readRegularFile(file, false)
			if err != nil {
				return err
			}
			return write(target, data)
		})
		if err != nil {
			return nil, err
		}
	}
	l.loaded[module] = lib
	return lib, nil
}

func (g *generator) resolve(owner string) compiler.Resolver {
	return func(module, name string) (string, error) {
		local := module == ""
		if local {
			module = owner
		}
		if module == "" {
			return name, nil
		}
		l := g.libs
		lib, err := l.load(module)
		if err != nil {
			return "", err
		}
		f, ok := lib.files[name]
		if !ok || (!local && !f.public) {
			return "", fmt.Errorf("%s does not export %s", module, name)
		}
		key := module + "/" + name
		if id, seen := l.states[key]; seen {
			if id == "" {
				return "", fmt.Errorf("cyclic library reference to %s", key)
			}
			return id, nil
		}
		l.states[key] = ""
		id := fmt.Sprintf("alelaLib%x_%s", sha256.Sum256([]byte(module)), name)
		src, err := componentSource(f.path, f.folder)
		if err != nil {
			return "", err
		}
		file := key + ".alela"
		code, err := compiler.CompileWebResolved(file, src, g.pkg, id, g.external, g.resolve(module))
		if err != nil {
			return "", err
		}
		if l.audit != "" {
			target := filepath.Join(l.audit, filepath.FromSlash(file))
			if _, err := os.Lstat(target); !os.IsNotExist(err) {
				return "", fmt.Errorf("library audit input conflict: %s", file)
			}
			err = write(target, src)
		} else {
			err = write(filepath.Join(g.dir, "view_"+id+".go"), code)
		}
		if err != nil {
			return "", err
		}
		l.states[key] = id
		return id, nil
	}
}

// Stage assembled library templates alongside the site's authored inputs so
// strict checks see the same sections and asset URLs as the renderer.
func stageLibraries(ctx context.Context, root string, input routes.Site) error {
	site := input.Dir
	l := newLibraries(ctx, root, site, nil)
	l.audit = filepath.Join(site, "components", "_libraries")
	g := generator{libs: l, pkg: "audit", external: map[string]bool{}}
	scan := func(path string, folder bool) error {
		src, err := componentSource(path, folder)
		if err != nil || !bytes.Contains(src, []byte("<use")) {
			return err
		}
		_, err = compiler.CompileWebResolved(path, src, g.pkg, "View", g.external, g.resolve(""))
		return err
	}
	if err := visitComponents(filepath.Join(site, "components"), scan); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, route := range input.Routes {
		if route.Kind == "api" {
			continue
		}
		layouts, err := routeLayouts(input, route)
		if err != nil {
			return err
		}
		for _, file := range append(layouts, route.File) {
			if seen[file] {
				continue
			}
			seen[file] = true
			if err := scan(file, false); err != nil {
				return err
			}
		}
	}
	return nil
}
