package main

import "fmt"

// This optional starter uses the existing host allowlist. It can share one
// listener or run the same binary on separate addresses with isolated state.
func addStarterSites(files map[string]string, module, name string) {
	for _, id := range []string{"www", "app", "api"} {
		files["alela/sites/"+id+".json"] = fmt.Sprintf("{\"hosts\":[%q]}\n", id+".localhost")
	}
	files["alela/routes/app/+page.alela"] = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Workspace</title></head>
<body><main><h1>Workspace</h1><a href="/api/v1/status">Check API status</a></main></body></html>
`
	for _, path := range []string{"app/api/v1/status", "api/v1/status"} {
		files["alela/routes/"+path+"/+api.alela"] = "GET status.Show\n"
	}
	files["main.go"] = fmt.Sprintf(`package main

import (
 "log"
 "os"

 "%s/alela"
 "github.com/LukasLow/go-alela/pkg/web"
)

func main() {
 web.Handler = alela.Handler
 opts := web.Options{Name:%q}
 switch site := os.Getenv("ALELA_SITE"); site {
 case "":
 case "www","app","api":
  opts.Security.Hosts = []string{site+".localhost"}
 default:
  log.Fatal("ALELA_SITE must be www, app or api")
 }
 if err := web.Run(opts); err != nil { log.Fatal(err) }
}
`, module, name)
}
