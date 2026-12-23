package build

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

func (g *generator) walkComponents(root string) error {
	return walkInputs(root, func(path string, entry fs.DirEntry) error {
		if !strings.HasSuffix(entry.Name(), ".alela") {
			return nil
		}
		if !entry.IsDir() && !entry.Type().IsRegular() {
			return fmt.Errorf("component %s must be a regular file or directory", path)
		}
		if err := g.component(path, entry.IsDir()); err != nil {
			return err
		}
		if entry.IsDir() {
			return fs.SkipDir
		}
		return nil
	})
}

func (g *generator) component(path string, folder bool) error {
	base := strings.TrimSuffix(filepath.Base(path), ".alela")
	var identifier strings.Builder
	for _, part := range strings.FieldsFunc(base, func(r rune) bool { return r == '_' || r == '-' }) {
		first, length := utf8.DecodeRuneInString(part)
		identifier.WriteRune(unicode.ToUpper(first))
		identifier.WriteString(part[length:])
	}
	name := identifier.String()
	if old, ok := g.components[name]; ok {
		return fmt.Errorf("duplicate component %s in %s and %s", name, old, path)
	}
	g.components[name] = path
	if !folder {
		return g.render(path, name)
	}

	view := filepath.Join(path, "view.html")
	source, err := readComponentFile(view, false)
	if err != nil {
		return err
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
		body, err := readComponentFile(file, true)
		if err != nil {
			return err
		}
		if len(body) == 0 {
			continue
		}
		if bytes.Contains(bytes.ToLower(body), []byte("</"+section.tag)) {
			return fmt.Errorf("component file %s cannot contain a closing %s tag", file, section.tag)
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
	return g.renderSource(view, name, assembled.Bytes())
}

func readComponentFile(path string, optional bool) ([]byte, error) {
	info, err := os.Lstat(path)
	if optional && os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("component file %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("component file %s must be a regular file", path)
	}
	return os.ReadFile(path)
}
