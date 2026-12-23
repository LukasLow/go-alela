package routes

import (
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// New builds a dispatcher from scanned sites and their page and API handlers.
func New(sites []Site, resolve func(Site, Route) http.Handler) (http.Handler, error) {
	hosts, err := indexHosts(sites)
	if err != nil {
		return nil, err
	}
	handlers := make([]http.Handler, len(sites))
	for index, site := range sites {
		handler, err := newSiteHandler(site, resolve)
		if err != nil {
			return nil, fmt.Errorf("routes: site %q: %w", site.ID, err)
		}
		handlers[index] = handler
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		index, ok := lookupHost(hosts, r.Host)
		if ok {
			handlers[index].ServeHTTP(w, r)
			return
		}
		http.Error(w, http.StatusText(http.StatusMisdirectedRequest), http.StatusMisdirectedRequest)
	}), nil
}

func newSiteHandler(site Site, resolve func(Site, Route) http.Handler) (http.Handler, error) {
	mux := http.NewServeMux()
	exact := http.NewServeMux()
	// Exact GETs need no parameter extraction. ServeMux still validates every
	// pattern and handles escaped paths, other verbs, subtrees and redirects.
	type endpoint struct {
		pattern string
		handler http.Handler
	}
	var literal map[string]endpoint
	var fallback http.Handler
	for _, route := range site.Routes {
		if resolve == nil {
			return nil, fmt.Errorf("missing route resolver")
		}
		handler := resolve(site, route)
		if handler == nil {
			return nil, fmt.Errorf("missing handler for %s", route.File)
		}
		switch route.Kind {
		case "fallback":
			if fallback != nil {
				return nil, fmt.Errorf("multiple fallback handlers")
			}
			fallback = handler
		case "page", "api":
			if route.Method == "" || !strings.HasPrefix(route.Path, "/") {
				return nil, fmt.Errorf("invalid method or path for %s", route.File)
			}
			first, _, _ := strings.Cut(strings.TrimPrefix(route.Path, "/"), "/")
			if first == "static" || first == "_alela" {
				return nil, fmt.Errorf("route %s uses a reserved asset path: %s", route.File, route.Path)
			}
			pattern := route.Method + " " + route.Path
			if err := register(mux, pattern, handler); err != nil {
				return nil, fmt.Errorf("%s: %w", route.File, err)
			}
			if route.Method == http.MethodGet && route.Path != "/" {
				path := route.Path
				if path == "/{$}" {
					path = "/"
				}
				if isCleanPath(path) && (path == "/" || !strings.HasSuffix(path, "/")) && !strings.ContainsAny(path, "{%}") {
					if literal == nil {
						literal = make(map[string]endpoint)
					}
					literal[path] = endpoint{pattern, handler}
				}
			}
			// Discovery URLs have literal paths without a trailing slash.
			if site.Config != nil && !strings.HasSuffix(route.Path, "/") &&
				!strings.Contains(route.Path, "/{") {
				exact.Handle(pattern, handler)
			}
		default:
			return nil, fmt.Errorf("unknown route kind %q", route.Kind)
		}
	}

	var app http.Handler = mux
	if fallback != nil {
		app = withFallback(mux, fallback)
	}
	if site.Config != nil {
		for p := range site.Config.Public {
			req, err := http.NewRequest("GET", p, nil)
			if err != nil {
				return nil, err
			}
			_, pattern := mux.Handler(req)
			valid := false
			for _, rt := range site.Routes {
				if rt.Kind == "page" && pattern == "GET "+rt.Path {
					valid = true
				}
			}
			if !valid {
				return nil, fmt.Errorf("public path %q has no matching page", p)
			}
		}
		assetsFS := site.Static
		if assetsFS == nil && site.Dir != "" {
			assetsFS = os.DirFS(filepath.Join(site.Dir, "static"))
		}
		if icon := site.Config.Icon; icon != "" && assetsFS != nil {
			info, e := fs.Stat(assetsFS, strings.TrimPrefix(icon, "/static/"))
			if e != nil || !info.Mode().IsRegular() {
				return nil, fmt.Errorf("missing icon %q", icon)
			}
		}
		var staticPaths map[string]bool
		if assetsFS != nil {
			static := assets(site.Static, site.Dir)
			for _, file := range []string{"robots.txt", "sitemap.xml", "llms.txt", "manifest.webmanifest", "favicon.svg", "favicon.ico"} {
				if info, e := fs.Stat(assetsFS, file); e != nil || !info.Mode().IsRegular() {
					continue
				}
				req, _ := http.NewRequest("GET", "/"+file, nil)
				if _, pattern := exact.Handler(req); pattern != "" {
					continue
				}
				if staticPaths == nil {
					staticPaths = make(map[string]bool)
				}
				path := "/" + file
				pattern := "GET " + path
				fileHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					r.SetPathValue("asset", file)
					static.ServeHTTP(w, r)
				})
				staticPaths[path] = true
				exact.Handle(pattern, fileHandler)
				if literal == nil {
					literal = make(map[string]endpoint)
				}
				literal[path] = endpoint{pattern, fileHandler}
			}
		}
		next := app
		if len(literal) > 0 || len(staticPaths) > 0 {
			inner := next
			next = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet && r.URL.RawPath == "" && r.RequestURI != "*" {
					if hit, ok := literal[r.URL.Path]; ok {
						r.Pattern = hit.pattern
						hit.handler.ServeHTTP(w, r)
						return
					}
				} else if len(staticPaths) > 0 && staticPaths[r.URL.Path] {
					if handler, pattern := exact.Handler(r); pattern != "" {
						r.Pattern = pattern
						handler.ServeHTTP(w, r)
						return
					}
					if handler, pattern := mux.Handler(r); pattern == "" {
						// Keep the method response of a registered GET asset, including
						// any methods that application routes also allow at this path.
						probe := &routeStatus{headers: make(http.Header)}
						handler.ServeHTTP(probe, r)
						allow := "GET, HEAD"
						for method := range strings.SplitSeq(probe.Header().Get("Allow"), ", ") {
							if method != "" && method != http.MethodGet && method != http.MethodHead {
								allow += ", " + method
							}
						}
						w.Header().Set("Allow", allow)
						http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
						return
					}
				}
				inner.ServeHTTP(w, r)
			})
		}
		app = site.Config.Wrap(next, exact)
	}
	outer := http.NewServeMux()
	outer.Handle("/", app)
	outer.Handle("/_alela/{asset...}", assets(site.Assets, ""))
	outer.Handle("/static/{asset...}", assets(site.Static, site.Dir))
	if site.Config != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if canBypassOuter(r) {
				r.Pattern = "/"
				app.ServeHTTP(w, r)
				return
			}
			outer.ServeHTTP(w, r)
		}), nil
	}
	if len(literal) == 0 {
		return outer, nil
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.RawPath == "" && r.Pattern == "" && r.RequestURI != "*" {
			if hit, ok := literal[r.URL.Path]; ok {
				r.Pattern = hit.pattern
				hit.handler.ServeHTTP(w, r)
				return
			}
		}
		outer.ServeHTTP(w, r)
	}), nil
}

func canBypassOuter(r *http.Request) bool {
	return r.Pattern == "" &&
		r.RequestURI != "*" &&
		r.Method != http.MethodConnect &&
		r.URL.RawPath == "" &&
		isCleanPath(r.URL.Path) &&
		!isAssetPath(r.URL.Path)
}

func isCleanPath(p string) bool {
	if len(p) == 0 || p[0] != '/' {
		return false
	}
	if len(p) == 1 {
		return true
	}
	start := 1
	for i := 1; i <= len(p); i++ {
		if i < len(p) && p[i] != '/' {
			continue
		}
		segLen := i - start
		if segLen == 0 {
			return i == len(p)
		}
		if segLen == 1 && p[start] == '.' {
			return false
		}
		if segLen == 2 && p[start] == '.' && p[start+1] == '.' {
			return false
		}
		start = i + 1
	}
	return true
}

func isAssetPath(p string) bool {
	if strings.HasPrefix(p, "/static") {
		return len(p) == len("/static") || p[len("/static")] == '/'
	}
	if strings.HasPrefix(p, "/_alela") {
		return len(p) == len("/_alela") || p[len("/_alela")] == '/'
	}
	return false
}

func register(mux *http.ServeMux, pattern string, handler http.Handler) (err error) {
	defer func() {
		if failure := recover(); failure != nil {
			err = fmt.Errorf("invalid or conflicting pattern %q: %v", pattern, failure)
		}
	}()
	mux.Handle(pattern, handler)
	return nil
}

func withFallback(mux *http.ServeMux, fallback http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.RequestURI == "*" {
			mux.ServeHTTP(w, r)
			return
		}
		prevPattern := r.Pattern
		probe := &fallbackProbe{ResponseWriter: w, request: r}
		mux.ServeHTTP(probe, r)
		if probe.notFound {
			r.Pattern = prevPattern
			response := &fallbackResponse{ResponseWriter: w}
			fallback.ServeHTTP(response, r)
			response.WriteHeader(http.StatusNotFound)
		}
	})
}

type fallbackProbe struct {
	http.ResponseWriter
	request     *http.Request
	headers     http.Header
	passthrough bool
	notFound    bool
}

func (w *fallbackProbe) Header() http.Header {
	if w.passthrough || w.request.Pattern != "" {
		return w.ResponseWriter.Header()
	}
	if w.headers == nil {
		w.headers = make(http.Header)
	}
	return w.headers
}

func (w *fallbackProbe) WriteHeader(status int) {
	if w.notFound {
		return
	}
	if w.passthrough || w.request.Pattern != "" {
		w.ResponseWriter.WriteHeader(status)
		return
	}
	if status == http.StatusNotFound {
		w.notFound = true
		return
	}
	w.passthrough = true
	dst := w.ResponseWriter.Header()
	for key, values := range w.headers {
		dst[key] = values
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *fallbackProbe) Write(body []byte) (int, error) {
	if w.notFound {
		return len(body), nil
	}
	if !w.passthrough && w.request.Pattern == "" {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

func (w *fallbackProbe) Unwrap() http.ResponseWriter { return w.ResponseWriter }

type routeStatus struct {
	headers http.Header
	code    int
}

func (w *routeStatus) Header() http.Header { return w.headers }

func (w *routeStatus) WriteHeader(code int) { w.code = code }

func (w *routeStatus) Write(body []byte) (int, error) { return len(body), nil }

type fallbackResponse struct {
	http.ResponseWriter
	wroteHeader bool
}

func (w *fallbackResponse) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}
	if status >= 100 && status < 200 {
		w.ResponseWriter.WriteHeader(status)
		return
	}
	w.wroteHeader = true
	w.ResponseWriter.WriteHeader(http.StatusNotFound)
}

func (w *fallbackResponse) Write(body []byte) (int, error) {
	w.WriteHeader(http.StatusNotFound)
	return w.ResponseWriter.Write(body)
}

func indexHosts(sites []Site) (map[string]int, error) {
	if len(sites) == 0 {
		return nil, fmt.Errorf("routes: no sites configured")
	}
	hosts := make(map[string]int)
	ids := make(map[string]bool)
	for index, site := range sites {
		if site.ID == "" || ids[site.ID] {
			return nil, fmt.Errorf("routes: invalid or duplicate site ID %q", site.ID)
		}
		ids[site.ID] = true
		if len(site.Hosts) == 0 {
			return nil, fmt.Errorf("routes: site %q must declare at least one host", site.ID)
		}
		for _, raw := range site.Hosts {
			host := raw
			if raw != "*" {
				var err error
				host, err = normalizeHost(raw)
				if err != nil {
					return nil, fmt.Errorf("routes: site %q: %w", site.ID, err)
				}
			}
			if prior, ok := hosts[host]; ok {
				return nil, fmt.Errorf("routes: host %q is repeated by sites %q and %q", host, sites[prior].ID, site.ID)
			}
			hosts[host] = index
		}
	}
	return hosts, nil
}

func lookupHost(hosts map[string]int, authority string) (int, bool) {
	// Only DNS names are valid verbatim keys. The wildcard is configuration
	// syntax and IPv6 keys have had their required brackets removed.
	if authority != "*" && !strings.Contains(authority, ":") {
		if index, ok := hosts[authority]; ok {
			return index, true
		}
	}
	host, err := normalizeHost(authority)
	if err != nil {
		return 0, false
	}
	index, ok := hosts[host]
	if !ok {
		index, ok = hosts["*"]
	}
	return index, ok
}

func normalizeHost(authority string) (string, error) {
	bad := func() error { return fmt.Errorf("invalid host %q", authority) }
	var host, port string
	var hasPort bool
	bracketed := strings.HasPrefix(authority, "[")
	if bracketed {
		if strings.HasSuffix(authority, "]") {
			host = authority[1 : len(authority)-1]
		} else {
			var err error
			host, port, err = net.SplitHostPort(authority)
			if err != nil {
				return "", bad()
			}
			hasPort = true
		}
	} else {
		host, port, hasPort = strings.Cut(authority, ":")
	}
	if hasPort {
		if _, err := strconv.ParseUint(port, 10, 16); err != nil {
			return "", bad()
		}
	}
	if bracketed {
		ip, err := netip.ParseAddr(host)
		if err != nil || !ip.Is6() || ip.Zone() != "" {
			return "", bad()
		}
		return ip.String(), nil
	}
	host = strings.TrimSuffix(host, ".")
	if len(host) == 0 || len(host) > 253 {
		return "", bad()
	}
	start := 0
	uppercase := false
	for i := 0; i < len(host); i++ {
		c := host[i]
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		case c >= 'A' && c <= 'Z':
			uppercase = true
		case c == '-' && i != start:
		case c == '.':
			if i == start || i-start > 63 || host[i-1] == '-' {
				return "", bad()
			}
			start = i + 1
		default:
			return "", bad()
		}
	}
	if start == len(host) || len(host)-start > 63 || host[len(host)-1] == '-' {
		return "", bad()
	}
	if !uppercase {
		return host, nil
	}
	return strings.ToLower(host), nil
}
