package tests

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/LukasLow/go-alela/pkg/build"
)

// Compare the whole output tree, including assets and ownership metadata.
// This catches stale files even when the changed view itself looks correct.
func output(t *testing.T, p Project) map[string][]byte {
	t.Helper()
	dir := os.DirFS(p.Path("alela/zz_output"))
	files := map[string][]byte{}
	must(t, fs.WalkDir(dir, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(dir, path)
		files[path] = b
		return err
	}))
	if len(files) == 0 {
		t.Fatal("no generated files")
	}
	return files
}

func compareTrees(t *testing.T, got, want map[string][]byte) {
	t.Helper()
	for path, b := range want {
		if have, ok := got[path]; !ok {
			t.Errorf("missing %s", path)
		} else if !bytes.Equal(have, b) {
			t.Errorf("different bytes in %s", path)
		}
	}
	for path := range got {
		if _, ok := want[path]; !ok {
			t.Errorf("unexpected %s", path)
		}
	}
}

func incremental(t *testing.T, p Project) {
	var cache build.ViewCache
	p.Write(t, "alela/components/www/Card.alela/view.html", "<aside>first</aside>")
	p.Write(t, "alela/components/www/Card.alela/style.css", "aside { color: red }")
	p.Write(t, "alela/routes/www/old/+page.alela", "<p>old</p>")
	p.Write(t, "alela/static/www/old.txt", "old")
	must(t, cache.Bundle(t.Context(), p.Dir))
	prev := output(t, p)
	p.Write(t, page, "<div>{</div>")
	if cache.Bundle(t.Context(), p.Dir) == nil {
		t.Fatal("invalid view accepted")
	}
	compareTrees(t, output(t, p), prev)
	p.Write(t, page, "<main><Card/></main>")
	p.Write(t, "alela/components/www/Card.alela/style.css", "aside { color: tan }")
	must(t, os.Rename(p.Path("alela/routes/www/old"), p.Path("alela/routes/www/new")))
	must(t, os.Remove(p.Path("alela/static/www/old.txt")))
	must(t, cache.Bundle(t.Context(), p.Dir))
	warm := output(t, p)
	// Move the generated tree aside so the cold path cannot reuse published files.
	must(t, os.Rename(p.Path("alela/zz_output"), filepath.Join(p.Dir, "previous")))
	must(t, p.Bundle(t))
	compareTrees(t, warm, output(t, p))
}
