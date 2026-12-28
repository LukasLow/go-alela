package build

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/LukasLow/go-alela/pkg/compiler"
)

// A renderer is an unqualified Go identifier, including a local alias for an
// explicitly generated renderer in another package. Raw library templates are
// not an input directory of the application bundle.
func TestExplicitRendererPackages(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	framework, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	base := t.TempDir()
	root, library := filepath.Join(base, "app"), filepath.Join(base, "designlib")
	put := func(dir, file, source string) {
		t.Helper()
		if err := write(filepath.Join(dir, filepath.FromSlash(file)), []byte(source)); err != nil {
			t.Fatal(err)
		}
	}
	replace := "replace github.com/LukasLow/go-alela => " + strconv.Quote(filepath.ToSlash(framework)) + "\n"
	put(root, "go.mod", "module example.test/app\n\ngo 1.27.4\nrequire (\n github.com/LukasLow/go-alela v0.0.0\n example.test/designlib v0.0.0\n)\n"+replace+"replace example.test/designlib => ../designlib\n")
	put(library, "go.mod", "module example.test/designlib\n\ngo 1.27.4\nrequire github.com/LukasLow/go-alela v0.0.0\n"+replace)
	put(root, "main.go", "package main\nfunc main(){}\n")
	for _, fixture := range []struct {
		dir, file, logical, pkg, name, class string
	}{
		{root, "pkg/design/", "example.test/app/pkg/design/Badge.alela", "design", "Badge", "local"},
		{library, "", "example.test/designlib/Badge.alela", "designlib", "Badge", "module"},
	} {
		source := fmt.Sprintf(`<props>label string</props><b class="%s">{label}<slot/>{@render footer}</b><style>.%s {font-weight:bold}</style>`, fixture.class, fixture.class)
		put(fixture.dir, fixture.file+"Badge.alela", source)
		code, err := compiler.CompileWeb(fixture.logical, []byte(source), fixture.pkg, fixture.name)
		if err != nil {
			t.Fatal(err)
		}
		put(fixture.dir, fixture.file+"badge.go", string(code))
	}
	put(root, "alela/routes/www/+page.alela", `<go>
import "example.test/app/pkg/design"
import "example.test/designlib"
LocalBadge := design.Badge
ModuleBadge := designlib.Badge
</go><html lang="en"><head><title>Probe</title></head><body><LocalBadge label={r.URL.Query().Get("label")}><span>child</span></LocalBadge><ModuleBadge label="module">{#snippet footer}<span>footer</span>{/snippet}</ModuleBadge></body></html>`)
	if err := Bundle(t.Context(), root); err != nil {
		t.Fatal(err)
	}
	put(root, "main_test.go", `package main
import (
 "example.test/app/alela"
 "net/http/httptest"
 "regexp"
 "strings"
 "testing"
)
func TestPage(t *testing.T){
 w:=httptest.NewRecorder()
 alela.Handler().ServeHTTP(w,httptest.NewRequest("GET","http://localhost/?label=%3Cimg%20src%3Dx%3E",nil))
 s:=w.Body.String()
 for _,want:=range []string{"&lt;img src=x&gt;","<span>child</span>","module<span>footer</span>",".local[data-", ".module[data-"}{
  if w.Code!=200||!strings.Contains(s,want){t.Fatalf("missing %q: %d %q",want,w.Code,s)}
 }
 if strings.Contains(s,"<img src=x>"){t.Fatalf("unescaped: %s",s)}
 nonce:=regexp.MustCompile("nonce-([A-Z2-7]+)").FindStringSubmatch(w.Header().Get("Content-Security-Policy"))
 if len(nonce)!=2 || strings.Count(s,"<style nonce=\""+nonce[1]+"\"")!=2 {t.Fatalf("CSP nonce not applied: %q %q",nonce,s)}
}
`)
	if err := command(t.Context(), root, []string{"GOWORK=off", "GOPROXY=off"}, "test", "."); err != nil {
		t.Fatal(err)
	}
}

func TestNativeLibrary(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	framework, _ := filepath.Abs("../..")
	base := t.TempDir()
	root := filepath.Join(base, "app")
	put := func(path, s string) {
		t.Helper()
		if err := write(filepath.Join(base, path), []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	put("app/go.mod", "module example.test/app\n\ngo 1.27.4\nrequire (\n github.com/LukasLow/go-alela v0.0.0\n example.test/ui v0.0.0\n)\nreplace github.com/LukasLow/go-alela => "+strconv.Quote(filepath.ToSlash(framework))+"\nreplace example.test/ui => ../ui\n")
	put("app/main.go", "package main\nfunc main(){}")
	put("ui/go.mod", "module example.test/ui\ngo 1.27.4\n")
	put("ui/alela.lib.json", `{"version":1,"exports":["Card","Unused"]}`)
	put("ui/components/Card.alela/view.html", `<article><Badge/><slot/></article>`)
	put("ui/components/Card.alela/style.css", "article { color: red }")
	put("ui/components/Card.alela/client.js", "root.hidden=false")
	put("ui/components/internal/Badge.alela", "<b>private</b>")
	put("ui/components/Unused.alela", "{broken")
	put("ui/assets/icon.txt", "asset")
	put("app/alela/components/www/Badge.alela", "<b>local</b>")
	put("app/alela/components/www/Panel.alela/view.html", `<use>ui "example.test/ui"</use><ui.Card><Badge/></ui.Card>`)
	put("app/alela/components/www/Panel.alela/client.js", "root.dataset.panel='ready'")
	put("app/alela/routes/www/+page.alela", `<Panel/>`)
	if err := Bundle(t.Context(), root); err != nil {
		t.Fatal(err)
	}
	put("app/main_test.go", `package main
import("testing";"net/http/httptest";"strings";"example.test/app/alela")
func TestPage(t *testing.T){
 for path,wants:=range map[string][]string{"/":{"<b>private</b>","<b>local</b>","root.hidden=false","root.dataset.panel","article[data-"},"/static/lib/example.test/ui/assets/icon.txt":{"asset"}} {
 w:=httptest.NewRecorder()
 alela.Handler().ServeHTTP(w,httptest.NewRequest("GET","http://localhost"+path,nil))
 for _,want:=range wants{if w.Code!=200||!strings.Contains(w.Body.String(),want){t.Fatalf("missing %q: %d %q",want,w.Code,w.Body.String())}}
 }}
`)
	if err := command(t.Context(), root, nil, "test", "."); err != nil {
		t.Fatal(err)
	}
}

func TestLibraryBoundaries(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	root := t.TempDir()
	put := func(path, s string) {
		t.Helper()
		if err := write(filepath.Join(root, path), []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	put("go.mod", "module example.test/ui\ngo 1.27.4\n")
	put("alela.lib.json", `{"version":1,"exports":["Card"]}`)
	put("components/Card.alela", "<Private/>")
	put("components/internal/Private.alela", "<Card/>")
	for _, tc := range []struct{ name, want string }{
		{"Card", "cyclic library reference"}, {"Private", "does not export"}, {"Missing", "does not export"},
	} {
		g := generator{libs: newLibraries(t.Context(), root, t.TempDir(), nil), pkg: "site", dir: t.TempDir()}
		if _, err := g.resolve("")("example.test/ui", tc.name); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
	put("alela.lib.json", `{"version":1,"exports":["Private"]}`)
	if _, err := ReadLibrary(root); err == nil {
		t.Error("allowed internal export")
	}
	for _, input := range []string{"../ui", "example.test/../foo", "./...", "-json", "all", "ui@latest", "example.test/ui@v1"} {
		if ValidLibraryModule(input) {
			t.Errorf("accepted %q", input)
		}
	}
}
