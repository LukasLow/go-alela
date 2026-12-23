package audit

import (
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/LukasLow/go-alela/pkg/routes"
)

const probeHostname = "alela-audit.invalid"

type inventory struct {
	probe http.Handler
	hosts map[string]routes.Site
	wasm  map[string]map[string]bool
}

func newInventory(sites []routes.Site) (inventory, error) {
	inv := inventory{hosts: make(map[string]routes.Site), wasm: make(map[string]map[string]bool)}
	for _, site := range sites {
		modules, err := os.ReadDir(filepath.Join(site.Dir, "wasm"))
		if err != nil && !os.IsNotExist(err) {
			return inventory{}, err
		}
		inv.wasm[site.ID] = make(map[string]bool)
		for _, module := range modules {
			if module.IsDir() && !strings.HasPrefix(module.Name(), ".") {
				inv.wasm[site.ID][module.Name()] = true
			}
		}
		for _, host := range site.Hosts {
			inv.hosts[hostname(host)] = site
		}
		if site.Config != nil && site.Config.Origin != "" {
			origin, _ := url.Parse(site.Config.Origin)
			inv.hosts[hostname(origin.Host)] = site
		}
	}
	var err error
	inv.probe, err = routes.New(sites, func(_ routes.Site, route routes.Route) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if route.Kind == "fallback" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})
	})
	return inv, err
}

func hostname(host string) string {
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	return strings.Trim(strings.ToLower(host), "[].")
}

func siteBase(site routes.Site, route string) *url.URL {
	host := site.Hosts[0]
	if host == "*" {
		host = probeHostname
	}
	if net.ParseIP(host) != nil && strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	decoded, err := url.PathUnescape(route)
	if err != nil {
		return &url.URL{Scheme: "https", Host: host, Path: route}
	}
	return &url.URL{Scheme: "https", Host: host, Path: decoded, RawPath: route}
}

func (inv inventory) target(site routes.Site, base *url.URL, raw string, unresolved bool, method string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	ref, err := url.Parse(raw)
	if err != nil {
		// Treat malformed external destinations as outside this local audit.
		if strings.Contains(raw, "://") || strings.HasPrefix(raw, "//") {
			return ""
		}
		return "invalid local URL"
	}
	ref.Scheme = strings.ToLower(ref.Scheme)
	if ref.Scheme == "javascript" {
		return "JavaScript URL is blocked by the site's script policy"
	}
	if ref.Scheme != "" && ref.Scheme != "https" && ref.Scheme != "http" {
		return ""
	}
	if ref.Path == "" && ref.Host == "" {
		return ""
	}
	if ref.Host == "" && !strings.HasPrefix(ref.Path, "/") && unresolved {
		return ""
	}
	target := base.ResolveReference(ref)
	dest, sameSite := inv.hosts[hostname(target.Host)]
	if !sameSite {
		if hostname(base.Host) != probeHostname || hostname(target.Host) != probeHostname {
			return ""
		}
		dest = site
	}
	path := target.Path
	if strings.HasPrefix(path, "/_alela/") {
		name := strings.TrimPrefix(path, "/_alela/")
		if id, ok := strings.CutPrefix(name, "external/"); ok && strings.HasSuffix(id, ".mjs") && !strings.Contains(id, "/") {
			// The project bundler resolves each literal script import and checks the named artifact.
			return ""
		}
		switch name {
		case "live.js", "wasm.js":
			return ""
		case "wasm_exec.js":
			if len(inv.wasm[dest.ID]) > 0 {
				return ""
			}
		default:
			if strings.HasSuffix(name, ".wasm") && inv.wasm[dest.ID][strings.TrimSuffix(name, ".wasm")] {
				return ""
			}
		}
		return "generated runtime asset does not exist on the destination site"
	}
	if strings.HasPrefix(path, "/static/") {
		if staticExists(dest.Dir, strings.TrimPrefix(path, "/static/")) {
			return ""
		}
		return "static asset does not exist on the destination site"
	}
	// Probe the real route table without invoking project code.
	target.RawQuery, target.Fragment = "", ""
	r, err := http.NewRequest(method, target.String(), nil)
	if err != nil {
		return "invalid local URL"
	}
	recorder := httptest.NewRecorder()
	inv.probe.ServeHTTP(recorder, r)
	if recorder.Code >= 400 {
		return "local destination has no matching route"
	}
	return ""
}

func staticExists(siteDir, file string) bool {
	if !fs.ValidPath(file) || file == "." || strings.Contains(file, "\\") {
		return false
	}
	base := filepath.Join(siteDir, "static")
	parts := strings.Split(file, "/")
	for i, part := range parts {
		if strings.HasPrefix(part, ".") {
			return false
		}
		base = filepath.Join(base, part)
		info, err := os.Lstat(base)
		if err != nil || (i < len(parts)-1 && !info.IsDir()) ||
			(i == len(parts)-1 && !info.Mode().IsRegular()) {
			return false
		}
	}
	return true
}
