package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppModule(t *testing.T) {
	root := t.TempDir()
	const mod = "module example.test/field\n\ngo 1.27\n"
	for name, src := range map[string]string{
		"go.mod": mod,
		"internal/greeting/greeting.go": `package greeting
 const Hello="From the app"`,
		"routes/+page.alela": `<go>import "example.test/field/internal/greeting"</go><p>{greeting.Hello}</p>`,
	} {
		if err := write(filepath.Join(root, name), []byte(src)); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GOPROXY", "off")
	if err := Build(t.Context(), root, filepath.Join(t.TempDir(), "server")); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil || string(b) != mod {
		t.Fatal("application go.mod was modified", err)
	}
}

func TestBundledRuntimeLicense(t *testing.T) {
	dir := t.TempDir()
	if err := WriteRuntimeModule(dir); err != nil {
		t.Fatal(err)
	}
	notice, err := os.ReadFile(filepath.Join(dir, "pkg", "LICENSE"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(notice), "https://mozilla.org/MPL/2.0/") {
		t.Fatal("missing MPL notice on copied sources")
	}
}
