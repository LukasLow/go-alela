package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LukasLow/go-alela/pkg/routes"
)

func TestFolderComponentRenders(t *testing.T) {
	root := t.TempDir()
	writeComponentFixtures(t, root, map[string]string{
		"routes/+page.alela":                           `<Badge label="Alela"><Plain/></Badge>`,
		"components/Plain.alela":                       `<i>flat</i>`,
		"components/widgets/Badge.alela/view.html":     `<b class="badge">{labelText}<slot/></b>`,
		"components/widgets/Badge.alela/+props.alela":  "label string\n",
		"components/widgets/Badge.alela/+go.alela":     "import \"strings\"\nlabelText := strings.ToUpper(label)",
		"components/widgets/Badge.alela/style.css":     ".badge { color: red }",
		"components/widgets/Badge.alela/client.js":     "if (true) { console.log('folder'); }",
		"components/widgets/Badge.alela/example.alela": "<invalid()",
	})
	out, err := generateComponentFixtures(t, root)
	if err != nil {
		t.Fatal(err)
	}
	generatedTest := `package main
import (
	"net/http/httptest"
	"strings"
	"testing"
)
func TestRenderedComponent(t *testing.T) {
	w := httptest.NewRecorder()
	NewHandler().ServeHTTP(w, httptest.NewRequest("GET", "http://localhost/", nil))
	body := w.Body.String()
	for _, want := range []string{"ALELA<i>flat</i>", ".badge[data-", "console.log('folder')", "<style nonce=", "<script nonce="} {
		if !strings.Contains(body, want) { t.Errorf("rendered body missing %q in %q", want, body) }
	}
	if w.Code != 200 {t.Fatalf("status %d", w.Code)}
}
`
	if err := write(filepath.Join(out, "component_test.go"), []byte(generatedTest)); err != nil {
		t.Fatal(err)
	}
	if err := command(t.Context(), out, []string{"GOWORK=off", "GOPROXY=off"}, "test", "."); err != nil {
		t.Fatal(err)
	}
}

func TestFolderComponentInvalidInputs(t *testing.T) {
	tests := []struct {
		name, diagnostic string
		files            map[string]string
	}{
		{
			name: "missing view", diagnostic: "view.html",
			files: map[string]string{"components/Badge.alela/style.css": "b {}"},
		},
		{
			name: "duplicate flat and folder", diagnostic: "duplicate component Badge",
			files: map[string]string{
				"components/Badge.alela":                  "<b/>",
				"components/nested/badge.alela/view.html": "<b/>",
			},
		},
		{
			name: "view line number", diagnostic: "view.html:2:",
			files: map[string]string{
				"components/Badge.alela/view.html":    "<p>Example</p>\n{bad+}",
				"components/Badge.alela/+props.alela": "label string",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeComponentFixtures(t, root, test.files)
			writeComponentFixtures(t, root, map[string]string{"routes/+page.alela": "<Badge/>"})
			if _, err := generateComponentFixtures(t, root); err == nil || !strings.Contains(err.Error(), test.diagnostic) {
				t.Fatalf("got %v, want %q", err, test.diagnostic)
			}
		})
	}
}

func TestFolderComponentRejectsSymlink(t *testing.T) {
	root := t.TempDir()
	writeComponentFixtures(t, root, map[string]string{
		"routes/+page.alela":               "<Badge/>",
		"components/Badge.alela/view.html": "<b/>",
		"foreign.css":                      "b {}",
	})
	if err := os.Symlink(filepath.Join(root, "foreign.css"), filepath.Join(root, "components/Badge.alela/style.css")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := generateComponentFixtures(t, root); err == nil || !strings.Contains(err.Error(), "style.css must be a regular file") {
		t.Fatalf("got %v, want rejected symlink", err)
	}
}

func generateComponentFixtures(t *testing.T, root string) (string, error) {
	t.Helper()
	sites, err := routes.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	return out, Generate(t.Context(), root, out, sites)
}

func writeComponentFixtures(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for file, source := range files {
		if err := write(filepath.Join(root, filepath.FromSlash(file)), []byte(source)); err != nil {
			t.Fatal(err)
		}
	}
}
