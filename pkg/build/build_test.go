package build

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/LukasLow/go-alela/pkg/routes"
)

// Run against the generated module in isolation with network downloads disabled.
func TestGeneratedWebsites(t *testing.T) {
	root, err := filepath.Abs("../../examples/sites")
	if err != nil {
		t.Fatal(err)
	}
	sites, err := routes.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err = Generate(context.Background(), root, out, sites); err != nil {
		t.Fatal(err)
	}
	src := `package main
import("github.com/LukasLow/go-alela/pkg/security";"net/http";"net/http/httptest";"testing";"strings")
func TestSites(t *testing.T){
 app:=NewHandler()
 hit:=func(method,host,path string,c *http.Cookie)*httptest.ResponseRecorder{
 r:=httptest.NewRequest(method,"http://"+host+path,nil);if c!=nil{r.AddCookie(c)}
 w:=httptest.NewRecorder();app.ServeHTTP(w,r);return w
 }
 for _,v:=range []struct{host,path,content string; status int}{
 {"notes.localhost","/","Unter freiem",200},
 {"notes.localhost","/notizen/nebel","Farnblatts",200},
 {"notes.localhost","/notizen/no","404",404},
 {"notes.localhost","/api/notizen/nebel","Nebel",200},
 {"notes.localhost","/api/notizen/no","404",404},
 {"notes.localhost","/none","Vom Weg",404},
 {"studio.localhost","/","Gemeinsam",200},
 {"studio.localhost","/api/notizen/nebel","404",404},
 {"studio.localhost","/static/alpen.svg","404",404},
 {"notes.localhost","/static/alpen.svg","<svg",200},
 {"elsewhere.test","/","Misdirected",421},
 }{
 w:=hit("GET",v.host,v.path,nil)
 if w.Code!=v.status||!strings.Contains(w.Body.String(),v.content){t.Errorf("%v: %d %q",v,w.Code,w.Body.String())}
 }
 if w:=hit("POST","notes.localhost","/api/notizen/nebel",nil);w.Code!=405{t.Fatal(w.Code)}
 proxy:=NewHandlerWithSecurity(security.Options{BehindTLSProxy:true})
 request:=httptest.NewRequest("POST","http://studio.example/api/me",nil)
 request.Header.Set("Origin","https://studio.example")
 result:=httptest.NewRecorder();proxy.ServeHTTP(result,request)
 if result.Code!=200 {t.Fatal("proxy",result.Code)}
 for _,host:=range []string{"notes.example","studio.example"}{
 doc:=hit("GET",host,"/",nil)
 csp:=doc.Header().Get("Content-Security-Policy")
 if strings.Contains(csp,"wasm-unsafe-eval")||!strings.Contains(csp,"nonce-"){t.Fatal(csp)}
 if host=="notes.example"{
 if !strings.Contains(doc.Body.String(),"<link rel=\"canonical\" href=\"https://notes.example/\">"){t.Fatal(doc.Body.String())}
 }else if doc.Header().Get("X-Robots-Tag")!="noindex"{t.Fatal("private page indexable")}
 }
 first:=hit("POST","studio.localhost","/api/me",nil)
 if first.Code!=200||len(first.Result().Cookies())!=1{t.Fatal(first)}
 if w:=hit("POST","studio.localhost","/api/me",first.Result().Cookies()[0]);w.Body.String()!="{\"visits\":2}"{t.Fatal(w.Body.String())}
 req:=httptest.NewRequest("POST","http://studio.localhost/api/count",nil)
 req.Header.Set("Origin","https://other.invalid")
 w:=httptest.NewRecorder();app.ServeHTTP(w,req);if w.Code!=403{t.Fatal(w.Code)}
}
`
	if err = os.WriteFile(filepath.Join(out, "main_test.go"), []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	if err = command(t.Context(), out, []string{"GOWORK=off", "GOPROXY=off"}, "test", "."); err != nil {
		t.Fatal(err)
	}
}

func TestDuplicateComponents(t *testing.T) {
	root := t.TempDir()
	for _, file := range []string{"components/Badge.alela", "components/badge.alela", "components/nav/badge.alela", "routes/+page.alela"} {
		if err := write(filepath.Join(root, file), []byte("<div/>")); err != nil {
			t.Fatal(err)
		}
	}
	sites, err := routes.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = Generate(t.Context(), root, t.TempDir(), sites); err == nil {
		t.Fatal("duplicate component accepted")
	}
}

func TestDocumentPolicy(t *testing.T) {
	root := t.TempDir()
	writeComponentFixtures(t, root, map[string]string{
		"site.json":          `{"canonical_url":"https://demo.example","public":{"/":{"title":"Demo"}}}`,
		"routes/+page.alela": `<html><head><!-- </head> --><script>const text = '</head>'</script>{#if r.URL.Query().Has("wasm")}<script src="/_alela/wasm.js"></script>{/if}</head><body></body></html>`,
		"static/robots.txt":  "User-agent: *\nDisallow: /testing\n",
	})
	out, err := generateComponentFixtures(t, root)
	if err != nil {
		t.Fatal(err)
	}
	src := `package main
 import("net/http/httptest";"strings";"testing";"regexp")
 func TestHeaders(t *testing.T){
 app:=NewHandler()
 var last string
 for _,url:=range []string{"/","/?wasm","/"}{
 w:=httptest.NewRecorder()
 app.ServeHTTP(w,httptest.NewRequest("GET",url,nil))
 csp:=w.Header().Get("Content-Security-Policy")
 if strings.Contains(csp,"wasm-unsafe-eval")!=strings.Contains(url,"?"){t.Fatal(csp)}
 body:=w.Body.String()
 if strings.Index(body,"canonical")<strings.Index(body,"</script>"){t.Fatal(body)}
 nonce:=regexp.MustCompile("nonce-([A-Z2-7]+)").FindStringSubmatch(csp)
 if len(nonce)!=2||nonce[1]==last||!strings.Contains(body,nonce[1]){t.Fatal(csp,body)}
 last=nonce[1]
 }
 w:=httptest.NewRecorder();app.ServeHTTP(w,httptest.NewRequest("GET","/robots.txt",nil))
 if !strings.Contains(w.Body.String(),"/testing"){t.Fatal(w.Body.String())}
 }`
	if err = write(filepath.Join(out, "headers_test.go"), []byte(src)); err != nil {
		t.Fatal(err)
	}
	if err = command(t.Context(), out, []string{"GOWORK=off", "GOPROXY=off"}, "test", "."); err != nil {
		t.Fatal(err)
	}
}
