package build

import (
	"os"
	"path/filepath"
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
