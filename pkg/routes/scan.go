// Package routes discovers AlEla web routes and dispatches them by site and HTTP method.
package routes

import (
	"fmt"
	"github.com/LukasLow/go-alela/pkg/completeness"
	"go/token"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

// Site describes one directory of routes and its host aliases.
type Site struct {
	Config *completeness.Config
	ID     string
	Hosts  []string
	Dir    string
	Routes []Route
	// Static, when set, supplies the contents of the site's static directory.
	Static fs.FS
	// Assets supplies generated runtime files beneath /_alela/.
	Assets fs.FS
}

// Route describes a page, an API handler, or a site's fallback page.
type Route struct {
	Method string
	Path   string
	File   string
	Kind   string
	Name   string
}

// Scan discovers the sites and routes under root.
func Scan(root string) ([]Site, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	directory := filepath.Join(root, "sites")
	info, err := os.Lstat(directory)
	if os.IsNotExist(err) {
		site, err := scanSite(root, "default", []string{"*"})
		if err != nil {
			return nil, err
		}
		file := filepath.Join(root, "site.json")
		if info, e := os.Lstat(file); e == nil {
			if !info.Mode().IsRegular() {
				return nil, fmt.Errorf("invalid site.json")
			}
			data, e := os.ReadFile(file)
			if e != nil {
				return nil, e
			}
			cfg, e := completeness.Parse(data)
			if e != nil {
				return nil, e
			}
			site.Config = &cfg
			if len(cfg.Hosts) > 0 {
				site.Hosts = cfg.Hosts
			}
		} else if !os.IsNotExist(e) {
			return nil, e
		}
		return []Site{site}, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("routes: %s must be a directory", directory)
	}
	if _, err := os.Lstat(filepath.Join(root, "routes")); err == nil {
		return nil, fmt.Errorf("routes: %s contains both sites/ and routes/", root)
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}
	var sites []Site
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") || !entry.IsDir() {
			continue
		}
		dir := filepath.Join(directory, entry.Name())
		file := filepath.Join(dir, "site.json")
		info, err := os.Lstat(file)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("routes: %s must be a regular file", file)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		config, err := completeness.Parse(data)
		if err != nil {
			return nil, fmt.Errorf("routes: %s: %w", file, err)
		}
		if len(config.Hosts) == 0 {
			return nil, fmt.Errorf("routes: %s must declare at least one host", file)
		}
		for _, host := range config.Hosts {
			if host == "*" {
				return nil, fmt.Errorf("routes: %s must declare explicit hosts", file)
			}
		}
		site, err := scanSite(dir, entry.Name(), config.Hosts)
		if err != nil {
			return nil, err
		}
		site.Config = &config
		sites = append(sites, site)
	}
	if len(sites) == 0 {
		return nil, fmt.Errorf("routes: no sites in %s", directory)
	}
	if _, err := indexHosts(sites); err != nil {
		return nil, err
	}
	return sites, nil
}

func scanSite(dir, id string, hosts []string) (Site, error) {
	site := Site{ID: id, Hosts: hosts, Dir: dir}
	root := filepath.Join(dir, "routes")
	info, err := os.Lstat(root)
	if err != nil {
		return Site{}, err
	}
	if !info.IsDir() {
		return Site{}, fmt.Errorf("routes: %s must be a directory", root)
	}

	mux := http.NewServeMux()
	names := make(map[string]bool)
	err = filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if file != root && strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		route, ok := classify(file)
		if !ok {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("routes: %s must be a regular file", file)
		}
		parent := filepath.Dir(file)
		relative, err := filepath.Rel(root, parent)
		if err != nil {
			return err
		}
		if route.Kind == "fallback" {
			if relative != "." {
				return fmt.Errorf("routes: %s must be directly in the routes directory", file)
			}
		} else {
			route.Path, route.Name, err = routePattern(relative, route.Name)
			if err != nil {
				return fmt.Errorf("routes: %s: %w", file, err)
			}
			if err := register(mux, route.Method+" "+route.Path, http.NotFoundHandler()); err != nil {
				return fmt.Errorf("routes: %s: %w", file, err)
			}
		}
		base := route.Name
		for suffix := 2; names[route.Name]; suffix++ {
			route.Name = base + strconv.Itoa(suffix)
		}
		names[route.Name] = true
		site.Routes = append(site.Routes, route)
		return nil
	})
	return site, err
}

func classify(file string) (Route, bool) {
	name := filepath.Base(file)
	route := Route{File: file}
	switch name {
	case "+page.alela":
		route.Method, route.Kind, route.Name = http.MethodGet, "page", "Page"
	case "+404.alela":
		route.Kind, route.Name = "fallback", "Fallback"
	default:
		if !strings.HasPrefix(name, "+") || !strings.HasSuffix(name, ".go") {
			return Route{}, false
		}
		method := strings.TrimSuffix(strings.TrimPrefix(name, "+"), ".go")
		switch method {
		case "get", "head", "post", "put", "patch", "delete", "options", "connect", "trace":
			route.Method, route.Kind, route.Name = strings.ToUpper(method), "api", identifierPart(method)
		default:
			return Route{}, false
		}
	}
	return route, true
}

func routePattern(relative, name string) (string, string, error) {
	if relative == "." {
		return "/{$}", name, nil
	}
	var pattern []string
	catchAll := false
	for _, part := range strings.Split(filepath.ToSlash(relative), "/") {
		if strings.HasPrefix(part, "(") && strings.HasSuffix(part, ")") && len(part) > 2 {
			continue
		}
		if catchAll {
			return "", "", fmt.Errorf("catch-all parameter must be the last path segment")
		}
		if strings.ContainsAny(part, "[]") {
			if !strings.HasPrefix(part, "[") || !strings.HasSuffix(part, "]") {
				return "", "", fmt.Errorf("invalid parameter segment %q", part)
			}
			param := part[1 : len(part)-1]
			catchAll = strings.HasPrefix(param, "...")
			param = strings.TrimPrefix(param, "...")
			if !token.IsIdentifier(param) {
				return "", "", fmt.Errorf("invalid parameter name %q", param)
			}
			part = "{" + param + "}"
			if catchAll {
				part = "{" + param + "...}"
			}
			pattern = append(pattern, part)
			name += identifierPart(param)
			continue
		}
		pattern = append(pattern, url.PathEscape(part))
		name += identifierPart(part)
	}
	if len(pattern) == 0 {
		return "/{$}", name, nil
	}
	return "/" + strings.Join(pattern, "/"), name, nil
}

func identifierPart(value string) string {
	var result strings.Builder
	upper := true
	for _, char := range value {
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) {
			upper = true
			continue
		}
		if upper {
			char = unicode.ToUpper(char)
			upper = false
		}
		result.WriteRune(char)
	}
	return result.String()
}
