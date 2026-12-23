package build

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestExternalImports(t *testing.T) {
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("requires make")
	}
	root := t.TempDir()
	put := func(path, src string) {
		if err := write(filepath.Join(root, path), []byte(src)); err != nil {
			t.Fatal(err)
		}
	}
	put("go.mod", "module example.com/fixture\n\ngo 1.25\n")
	for _, id := range []string{"api", "app", "www"} {
		put("alela/sites/"+id+".json", `{"hosts":["`+id+`.example.com"]}`)
		page := "<main>hello</main>"
		if id != "api" {
			page += `<script type="module" src="/_alela/external/demo.mjs"></script>`
		}
		put("alela/routes/"+id+"/+page.alela", page)
	}
	const mod = "alela/external/demo/"
	put(mod+"Makefile", "wasm:\n\t@mkdir -p .out\n\t@echo built >> count\n\t@cp input .out/demo.wasm\n\t@echo private > .out/private.txt\n")
	put(mod+"input", "\x00asm\x01\x00\x00\x00")
	put("alela/external/unused/Makefile", "wasm:\n\t@exit 1\n")
	var cache ViewCache
	for range 2 {
		if err := cache.Bundle(context.Background(), root); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(filepath.Join(root, mod, "count"))
	if err != nil || string(b) != "built\nbuilt\n" {
		t.Fatalf("expected one build per bundle: %q, %v", b, err)
	}
	for _, id := range []string{"site0", "site1", "site2"} {
		path := filepath.Join(root, "alela/zz_output/public", id, "runtime/external")
		if id == "site0" {
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("unreferenced module exposed")
			}
			continue
		}
		files, err := os.ReadDir(path)
		if err != nil || len(files) != 2 {
			t.Fatalf("unexpected public files: %v %v", files, err)
		}
		data, err := os.ReadFile(filepath.Join(path, "demo.mjs"))
		if err != nil || !bytes.Contains(data, []byte("instantiateStreaming")) {
			t.Fatal("missing default loader")
		}
	}
	put(mod+"input", "no wasm")
	if err := cache.Bundle(context.Background(), root); err == nil || !strings.Contains(err.Error(), "invalid WebAssembly") {
		t.Fatalf("invalid artifact accepted: %v", err)
	}
	put("alela/routes/app/+page.alela", `<script type="module" src="/_alela/external/../demo.mjs"></script>`)
	if err := cache.Bundle(context.Background(), root); err == nil || !strings.Contains(err.Error(), "invalid external") {
		t.Fatalf("unsafe name accepted: %v", err)
	}
}
