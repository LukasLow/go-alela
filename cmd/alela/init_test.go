package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitAndBundle(t *testing.T) {
	src, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("ALELA_SOURCE", src)
	dir := filepath.Join(t.TempDir(), "demo")
	cli := func(op string) error { return run(context.Background(), []string{op, dir}) }
	if err = cli("init"); err != nil {
		t.Fatal(err)
	}
	if cli("init") == nil {
		t.Fatal("overwrote existing project")
	}
	put := func(path, data string) {
		file := filepath.Join(dir, path)
		if e := os.MkdirAll(filepath.Dir(file), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(file, []byte(data), 0644); e != nil {
			t.Fatal(e)
		}
	}
	put("alela/static/+shared/brand.txt", "shared")
	put("alela/static/+shared/style.css", "shared")
	put("alela/sites/www.json", `{"hosts":["www.localhost"]}`)
	put("alela/sites/api.json", `{"hosts":["api.localhost"]}`)
	put("alela/routes/api/v1/status/+api.alela", "GET status.Show\nPOST status.Show")
	put("main_test.go", `package main
 import ("testing"; "net/http/httptest"; "strings"; "example.com/demo/alela")
 func TestSite(t *testing.T){
 h:=alela.Handler()
 for _,tc:=range []struct{method,url string;code int; body string}{
 {"GET","http://www.localhost/",200,"Service overview"},
 {"GET","http://www.localhost/static/brand.txt",200,"shared"},
 {"GET","http://www.localhost/static/style.css",200,"font:"},
 {"GET","http://api.localhost/static/brand.txt",404,""},
 {"POST","http://api.localhost/v1/status",200,"ok"},
 {"GET","http://api.localhost/v1/status",200,"ok"},
 {"GET","http://unknown.localhost/",421,""},
 }{w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest(tc.method,tc.url,nil));if w.Code!=tc.code||!strings.Contains(w.Body.String(),tc.body){t.Errorf("%s %d %q",tc.url,w.Code,w.Body.String())}}
 }`)
	if err = cli("bundle"); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	if data, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("%v %s", e, data)
	}
	path := filepath.Join(dir, "alela/zz_output/router.go")
	old, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = cli("bundle"); err != nil {
		t.Fatal(err)
	}
	if info, e := os.Stat(path); e != nil || !os.SameFile(info, old) {
		t.Fatal("unchanged output replaced")
	}
	put("alela/routes/api/v1/status/+api.alela", "GET status.Show\nGET status.Show")
	if cli("bundle") == nil {
		t.Fatal("duplicate method accepted")
	}
	put("alela/routes/api/v1/status/+api.alela", "GET status.Show")
	put("alela/zz_output/notes.txt", "mine")
	if e := cli("bundle"); e == nil || !strings.Contains(e.Error(), "unmanaged") {
		t.Fatalf("unmanaged file not protected: %v", e)
	}
}
