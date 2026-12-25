package audit

import (
	"github.com/LukasLow/go-alela/pkg/routes"
	"testing"
)

func TestCrossSiteModuleLinks(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "sites/app/site.json", `{"hosts":["app.example.test"]}`)
	writeFixture(t, root, "sites/app/routes/+page.alela", `<script type="module" src="/_alela/external/chart.mjs"></script>`)
	writeFixture(t, root, "sites/app/wasm/graph/main.go", "package main")
	writeFixture(t, root, "alela/external/chart/Makefile", "wasm:\n")
	writeFixture(t, root, "sites/www/site.json", `{"hosts":["www.example.test"]}`)
	writeFixture(t, root, "sites/www/routes/+page.alela", "<p>home</p>")
	sites, err := routes.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	inv, err := newInventory(t.Context(), root, sites, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range sites {
		for _, file := range []string{"external/chart.mjs", "external/chart.wasm", "graph.wasm", "wasm_exec.js"} {
			for _, dest := range []string{"www", "app"} {
				url := "https://" + dest + ".example.test/_alela/" + file
				reason := inv.target(src, siteBase(src, "/"), url, false, "GET")
				if (reason == "") != (dest == "app") {
					t.Errorf("from %s to %s: %q", src.ID, url, reason)
				}
			}
		}
	}
}
