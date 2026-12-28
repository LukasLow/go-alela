package build

import (
	"bytes"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

func (g *generator) walkComponents(root string) error {
	return visitComponents(root, g.component)
}

func visitComponents(root string, visit func(string, bool) error) error {
	return walkInputs(root, func(path string, entry fs.DirEntry) error {
		if !strings.HasSuffix(entry.Name(), ".alela") {
			return nil
		}
		if !entry.IsDir() && !entry.Type().IsRegular() {
			return fmt.Errorf("component %s must be a regular file or directory", path)
		}
		if err := visit(path, entry.IsDir()); err != nil {
			return err
		}
		if entry.IsDir() {
			return fs.SkipDir
		}
		return nil
	})
}

func componentName(path string) string {
	base := strings.TrimSuffix(filepath.Base(path), ".alela")
	var identifier strings.Builder
	for _, part := range strings.FieldsFunc(base, func(r rune) bool { return r == '_' || r == '-' }) {
		first, length := utf8.DecodeRuneInString(part)
		identifier.WriteRune(unicode.ToUpper(first))
		identifier.WriteString(part[length:])
	}
	return identifier.String()
}

func (g *generator) component(path string, folder bool) error {
	name := componentName(path)
	if old, ok := g.components[name]; ok {
		return fmt.Errorf("duplicate component %s in %s and %s", name, old, path)
	}
	g.components[name] = path
	source, err := componentSource(path, folder)
	if err != nil {
		return err
	}
	if folder {
		path = filepath.Join(path, "view.html")
	}
	return g.renderSource(path, name, source)
}

func componentSource(path string, folder bool) ([]byte, error) {
	if !folder {
		return readRegularFile(path, false)
	}

	view := filepath.Join(path, "view.html")
	source, err := readRegularFile(view, false)
	if err != nil {
		return nil, err
	}
	var assembled bytes.Buffer
	assembled.Write(source)
	for _, section := range []struct {
		file, tag string
	}{
		{"+props.alela", "props"},
		{"+go.alela", "go"},
		{"style.css", "style"},
		{"client.js", "script"},
	} {
		file := filepath.Join(path, section.file)
		body, err := readRegularFile(file, true)
		if err != nil {
			return nil, err
		}
		if len(body) == 0 {
			continue
		}
		if bytes.Contains(bytes.ToLower(body), []byte("</"+section.tag)) {
			return nil, fmt.Errorf("component file %s cannot contain a closing %s tag", file, section.tag)
		}
		if section.tag == "script" {
			sections := string(assembled.Bytes()[len(source):])
			assembled.Reset()
			assembled.WriteString(sections)
			// A lexical function and DOM scope per instance prevent scripts that use
			// the same local names from sharing state.
			assembled.WriteString(`<alela-scope data-scope>`)
			assembled.Write(source)
			assembled.WriteString(`<script>(function(root){
 const run=()=>{const alela=window.alela.scope(root);
 `)
			assembled.Write(body)
			assembled.WriteString("\n};if(window.alela)run();else document.addEventListener('DOMContentLoaded',run,{once:true});})(document.currentScript.parentElement);</script></alela-scope>")
		} else {
			fmt.Fprintf(&assembled, "\n<%s>%s</%s>", section.tag, body, section.tag)
		}
	}
	return assembled.Bytes(), nil
}

func readRegularFile(path string, optional bool) ([]byte, error) {
	info, err := os.Lstat(path)
	if optional && os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s must be a regular file", path)
	}
	return os.ReadFile(path)
}

// Stage overlays by the name the compiler uses. A selected directory owns all
// of its component's files, including optional CSS and client scripts.
func stageComponents(dest string, roots []string) error {
	type component struct {
		path, relative string
		folder         bool
	}
	selected := make(map[string]component)
	for _, root := range roots {
		layer := make(map[string]component)
		err := visitComponents(root, func(path string, folder bool) error {
			name := componentName(path)
			if other, ok := layer[name]; ok {
				return fmt.Errorf("duplicate component %s in %s and %s", name, other.path, path)
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			layer[name] = component{path, rel, folder}
			return nil
		})
		if err != nil {
			return err
		}
		maps.Copy(selected, layer)
	}
	for _, name := range slices.Sorted(maps.Keys(selected)) {
		c := selected[name]
		target := filepath.Join(dest, c.relative)
		if c.folder {
			if err := os.CopyFS(target, os.DirFS(c.path)); err != nil {
				return err
			}
		} else {
			data, err := readRegularFile(c.path, false)
			if err != nil {
				return err
			}
			if err := write(target, data); err != nil {
				return err
			}
		}
	}
	return nil
}
