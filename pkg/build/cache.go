package build

import (
	"crypto/sha256"
	"slices"

	"github.com/LukasLow/go-alela/pkg/compiler"
)

// ViewCache reuses compiler output across sequential development builds.
// Keep a cache local to one project and one running compiler.
type ViewCache struct {
	// OnLibrary runs before a library is read for the first time in a build.
	OnLibrary func(dir string) error
	libraries map[string]bool
	entries   map[viewKey]cachedView
	size      int
}

type viewKey struct{ path, pkg, name string }
type cachedView struct {
	hash    [32]byte
	code    []byte
	modules map[string]bool
}

func (c *ViewCache) compile(path string, src []byte, pkg, name string, modules map[string]bool) ([]byte, error) {
	if c == nil {
		return compiler.CompileWebModules(path, src, pkg, name, modules)
	}
	key := viewKey{path, pkg, name}
	hash := sha256.Sum256(src)
	old, ok := c.entries[key]
	if ok && old.hash == hash {
		for id := range old.modules {
			modules[id] = true
		}
		return old.code, nil
	}
	found := map[string]bool{}
	code, err := compiler.CompileWebModules(path, src, pkg, name, found)
	for id := range found {
		modules[id] = true
	}
	if err != nil {
		return nil, err
	}
	const limit = 32 << 20
	if len(code) > limit {
		return code, nil
	}
	if c.entries == nil || len(c.entries) >= 4096 || c.size-len(old.code)+len(code) > limit {
		c.entries = make(map[viewKey]cachedView)
		c.size = 0
	} else {
		c.size -= len(old.code)
	}
	c.entries[key] = cachedView{hash, code, found}
	c.size += len(code)
	return code, nil
}

func (c *ViewCache) watchLibrary(dir string) error {
	if c.libraries == nil {
		c.libraries = map[string]bool{}
	}
	if !c.libraries[dir] && c.OnLibrary != nil {
		if err := c.OnLibrary(dir); err != nil {
			return err
		}
	}
	c.libraries[dir] = true
	return nil
}

// LibraryRoots includes dependencies discovered while bundling in dev mode.
func (c *ViewCache) LibraryRoots() []string {
	var dirs []string
	for dir := range c.libraries {
		dirs = append(dirs, dir)
	}
	slices.Sort(dirs)
	return dirs
}
