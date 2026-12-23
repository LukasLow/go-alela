package build

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStageAuditInputs(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	files := map[string]bool{
		"pkg/catalog/item.go":                               true,
		"internal/store/db.go":                              true,
		"alela/external/demo/Makefile":                      true,
		"alela/external/demo/src/main.rs":                   true,
		"alela/external/demo/client.js":                     true,
		"alela/external/demo/target/debug/vendor.rs":        false,
		"alela/external/demo/.out/generated.js":             false,
		"alela/external/demo/node_modules/package/index.js": false,
		"alela/zz_output/www/view.go":                       false,
	}
	for name := range files {
		path := filepath.Join(src, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := stageAuditInputs(t.Context(), src, dst); err != nil {
		t.Fatal(err)
	}
	for name, want := range files {
		data, err := os.ReadFile(filepath.Join(dst, name))
		if want && (err != nil || string(data) != name) || !want && !os.IsNotExist(err) {
			t.Errorf("%s: expected staged=%v, got %q (%v)", name, want, data, err)
		}
	}
}
