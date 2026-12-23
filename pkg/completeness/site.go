// Package completeness derives public metadata from an explicit site inventory.
package completeness

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/LukasLow/go-alela/pkg/security"
	"html"
	"io"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
	"time"
)

type Page struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}
type Config struct {
	Icon     string          `json:"icon"`
	JSONLD   bool            `json:"json_ld"`
	Hosts    []string        `json:"hosts"`
	Origin   string          `json:"canonical_url"`
	Name     string          `json:"name"`
	Public   map[string]Page `json:"public"`
	Contact  string          `json:"security_contact"`
	Expires  string          `json:"security_expires"`
	Password string          `json:"change_password"`
	Manifest bool            `json:"manifest"`
	Health   bool            `json:"health"`
}

func local(p string) bool {
	return strings.HasPrefix(p, "/") && path.Clean(p) == p && !strings.ContainsAny(p, "?#%\\\r\n\t ") && (&url.URL{Path: p}).EscapedPath() == p
}

func Parse(data []byte) (Config, error) {
	var c Config
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&c); err != nil {
		return c, err
	}
	if d.Decode(new(any)) != io.EOF {
		return c, fmt.Errorf("trailing site configuration")
	}
	if c.Origin != "" || len(c.Public) > 0 {
		u, e := url.Parse(c.Origin)
		if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || c.Origin != "https://"+u.Host || (len(c.Hosts) > 0 && !slices.Contains(c.Hosts, u.Hostname())) {
			return c, fmt.Errorf("canonical_url must be an HTTPS origin for this site")
		}
	}
	for p, v := range c.Public {
		if !local(p) || strings.TrimSpace(v.Title) == "" || strings.ContainsAny(v.Title, "\r\n") {
			return c, fmt.Errorf("invalid public page %q", p)
		}
	}
	if c.Icon != "" && (!local(c.Icon) || !strings.HasPrefix(c.Icon, "/static/")) {
		return c, fmt.Errorf("icon must be a local static asset")
	}
	if c.Password != "" && !local(c.Password) {
		return c, fmt.Errorf("invalid change_password")
	}
	if c.Contact != "" || c.Expires != "" {
		u, e := url.Parse(c.Contact)
		_, te := time.Parse(time.RFC3339, c.Expires)
		if e != nil || te != nil || !(u.Scheme == "mailto" && u.Opaque != "" || u.Scheme == "https" && u.Host != "") {
			return c, fmt.Errorf("invalid security contact or expiry")
		}
	}
	if c.Manifest && (c.Name == "" || c.Public["/"].Title == "") {
		return c, fmt.Errorf("manifest requires name and public root")
	}
	return c, nil
}

type key struct{}
type resource struct{ kind, body string }

// Wrap lets explicit GET routes override discovery documents.
func (c Config) Wrap(next http.Handler, mux *http.ServeMux) http.Handler {
	docs := map[string]resource{}
	robots := "User-agent: *\nDisallow: /\n"
	if len(c.Public) > 0 {
		robots = "User-agent: *\nAllow: /\nSitemap: " + c.Origin + "/sitemap.xml\n"
		var paths []string
		for p := range c.Public {
			paths = append(paths, p)
		}
		slices.Sort(paths)
		var xml, llms strings.Builder
		xml.WriteString(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
		fmt.Fprintf(&llms, "# %s\n\n", c.Name)
		for _, p := range paths {
			fmt.Fprintf(&xml, "<url><loc>%s</loc></url>", html.EscapeString(c.Origin+p))
			fmt.Fprintf(&llms, "- [%s](%s)\n", html.EscapeString(c.Public[p].Title), c.Origin+p)
		}
		docs["/sitemap.xml"] = resource{"application/xml", xml.String() + "</urlset>"}
		docs["/llms.txt"] = resource{"text/plain", llms.String()}
	}
	docs["/robots.txt"] = resource{"text/plain", robots}
	if c.Contact != "" {
		docs["/.well-known/security.txt"] = resource{"text/plain", "Contact: " + c.Contact + "\nExpires: " + c.Expires + "\n"}
	}
	if c.Health {
		docs["/healthz"] = resource{"application/json", `{"status":"ok"}`}
	}
	if c.Manifest {
		manifest := map[string]any{"name": c.Name, "start_url": "/", "scope": "/", "display": "standalone", "id": "/"}
		if c.Icon != "" {
			manifest["icons"] = []map[string]string{{"src": c.Icon, "sizes": "any"}}
		}
		b, _ := json.Marshal(manifest)
		docs["/manifest.webmanifest"] = resource{"application/manifest+json", string(b)}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if r.Method == "GET" || r.Method == "HEAD" {
			doc, found := docs[p]
			redirect := p == "/.well-known/change-password" && c.Password != ""
			if found || redirect {
				if _, pattern := mux.Handler(r); pattern == "" {
					if redirect {
						http.Redirect(w, r, c.Password, http.StatusFound)
						return
					}
					w.Header().Set("Content-Type", doc.kind+"; charset=utf-8")
					if r.Method == "GET" {
						io.WriteString(w, doc.body)
					}
					return
				}
			}
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), key{}, &c)))
	})
}

// Document decorates successful rendered pages only. No request authority enters a URL.
func Document(w http.ResponseWriter, r *http.Request, body []byte, i int) []byte {
	c, _ := r.Context().Value(key{}).(*Config)
	if c == nil {
		return body
	}
	meta, public := c.Public[r.URL.Path]
	if !public {
		w.Header().Set("X-Robots-Tag", "noindex")
	}
	if i < 0 || i > len(body) {
		return body
	}
	head := body[:i]
	var b bytes.Buffer
	b.Grow(len(body) + 512)
	b.Write(head)
	add := func(marker, markup string, args ...any) {
		if !bytes.Contains(head, []byte(marker)) {
			fmt.Fprintf(&b, markup, args...)
		}
	}
	if c.Icon != "" {
		add(`rel="icon"`, `<link rel="icon" href="%s">`, html.EscapeString(c.Icon))
	}
	if public {
		canonical := html.EscapeString(c.Origin + r.URL.Path)
		add(`rel="canonical"`, `<link rel="canonical" href="%s">`, canonical)
		add(`property="og:url"`, `<meta property="og:url" content="%s">`, canonical)
		add(`property="og:title"`, `<meta property="og:title" content="%s">`, html.EscapeString(meta.Title))
		if meta.Description != "" {
			add(`name="description"`, `<meta name="description" content="%s">`, html.EscapeString(meta.Description))
			add(`property="og:description"`, `<meta property="og:description" content="%s">`, html.EscapeString(meta.Description))
		}
		if c.JSONLD {
			blob, _ := json.Marshal(map[string]string{"@context": "https://schema.org", "@type": "WebPage", "url": c.Origin + r.URL.Path, "name": meta.Title})
			add(`type="application/ld+json"`, `<script type="application/ld+json" nonce="%s">%s</script>`, security.Nonce(r), blob)
		}
		if c.Manifest {
			add(`rel="manifest"`, `<link rel="manifest" href="/manifest.webmanifest">`)
		}
	}
	b.Write(body[i:])
	return b.Bytes()
}
