package build

import (
	"fmt"
	"path/filepath"
	"strconv"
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
