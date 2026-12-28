// Package audit checks authored Alela release inputs without running the site.
package audit

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/LukasLow/go-alela/pkg/routes"
)

// Options configures checks for literal environment secret values.
type Options struct {
	SecretEnv []string
}

// Finding identifies a release issue. Messages omit URL values and credentials.
type Finding struct {
	Site, File, Code, Message string
	Line                      int
}

func (f Finding) String() string {
	return fmt.Sprintf("%s:%d [%s · %s] %s", f.File, f.Line, f.Site, f.Code, f.Message)
}

type document struct {
	source   string
	tags     []element
	lines    []int
	template bool
}

func newDocument(source string, template bool) document {
	lines := []int{0}
	for i := 0; i < len(source); i++ {
		if source[i] == '\n' {
			lines = append(lines, i+1)
		}
	}
	return document{source, markup(source, template), lines, template}
}

func (d document) line(pos int) int {
	index, found := slices.BinarySearch(d.lines, pos)
	if found {
		return index + 1
	}
	return max(1, index)
}

type checker struct {
	root     string
	project  string
	ids      map[string]string
	index    inventory
	secrets  secretSet
	findings []Finding
	seen     map[Finding]bool
	docs     map[string]document
}

// Check inspects each site's source and static files against its route inventory.
func Check(ctx context.Context, root string, options Options) ([]Finding, error) {
	return check(ctx, root, "", nil, options)
}

// CheckProjectInputs audits a staged project and reports its authored paths
// and site IDs. Stage and siteIDs come from build.WithProjectInputs.
func CheckProjectInputs(ctx context.Context, stage, project string, siteIDs []string, options Options) ([]Finding, error) {
	return check(ctx, stage, project, siteIDs, options)
}

func check(ctx context.Context, root, project string, siteIDs []string, options Options) ([]Finding, error) {
	secrets, err := environment(options.SecretEnv)
	if err != nil {
		return nil, err
	}
	sites, err := routes.Scan(root)
	if err != nil {
		return nil, redact(err, secrets)
	}
	if len(siteIDs) > 0 && len(sites) != len(siteIDs) {
		return nil, fmt.Errorf("audit: inconsistent staged site inventory")
	}
	inv, err := newInventory(ctx, root, sites, len(siteIDs) > 0)
	if err != nil {
		return nil, redact(err, secrets)
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return nil, redact(err, secrets)
	}
	if secrets.matches([]byte(root)) || credential.MatchString(root) {
		return nil, fmt.Errorf("audit: a possible secret appears in the project path")
	}
	c := checker{
		root: root, project: project, ids: make(map[string]string),
		index: inv, secrets: secrets, seen: make(map[Finding]bool), docs: make(map[string]document),
	}
	if len(siteIDs) > 0 {
		for i, site := range sites {
			c.ids[site.ID] = siteIDs[i]
		}
	}
	sourceSite := routes.Site{ID: "project", Dir: root}
	if len(sites) == 1 {
		sourceSite = sites[0]
	}
	for _, dir := range []string{"pkg", "internal", "alela/external"} {
		if err := walkInputs(ctx, filepath.Join(root, dir), func(file string) error {
			if dir != "alela/external" && filepath.Ext(file) != ".go" {
				return nil
			}
			return c.scanFile(sourceSite, file, false, false)
		}); err != nil {
			return nil, redact(err, secrets)
		}
	}
	for _, site := range sites {
		if err := c.scanSite(ctx, site); err != nil {
			return nil, redact(err, secrets)
		}
	}
	slices.SortFunc(c.findings, func(a, b Finding) int {
		for _, pair := range [][2]string{{a.Site, b.Site}, {a.File, b.File}} {
			if cmp := strings.Compare(pair[0], pair[1]); cmp != 0 {
				return cmp
			}
		}
		if a.Line != b.Line {
			return a.Line - b.Line
		}
		if a.Code != b.Code {
			return strings.Compare(a.Code, b.Code)
		}
		return strings.Compare(a.Message, b.Message)
	})
	return c.findings, nil
}

func redact(err error, secrets secretSet) error {
	data := []byte(err.Error())
	if secrets.matches(data) || credential.Match(data) {
		return fmt.Errorf("audit: diagnostic redacted because it contained a possible secret")
	}
	return err
}

func (c *checker) finding(site routes.Site, file string, line int, code, message string) {
	file, _ = filepath.Rel(c.root, file)
	id := site.ID
	if authored, ok := c.ids[id]; ok {
		id = authored
		file = AuthoredPath(c.project, c.root, site, id, file)
	}
	if c.secrets.matches([]byte(file)) || credential.MatchString(file) {
		file = "[redacted file]"
	}
	if c.secrets.matches([]byte(id)) || credential.MatchString(id) {
		id = "[redacted site]"
	}
	f := Finding{id, filepath.ToSlash(file), code, message, line}
	if !c.seen[f] {
		c.seen[f] = true
		c.findings = append(c.findings, f)
	}
}

func (c *checker) scanSite(ctx context.Context, site routes.Site) error {
	for _, route := range site.Routes {
		if err := ctx.Err(); err != nil {
			return err
		}
		if route.Kind == "api" {
			continue
		}
		path := route.Path
		if path == "" {
			path = "/"
		}
		files := pageFiles(site, route)
		if err := c.page(site, files, path, route.Kind != "page" || strings.Contains(path, "{")); err != nil {
			return err
		}
	}
	dirs := []string{
		filepath.Join(site.Dir, "routes"), filepath.Join(site.Dir, "static"),
		filepath.Join(site.Dir, "server"), filepath.Join(site.Dir, "wasm"),
		filepath.Join(c.root, "components"),
	}
	if site.Dir != c.root {
		dirs = append(dirs, filepath.Join(site.Dir, "components"))
	}
	for i, dir := range dirs {
		err := walkInputs(ctx, dir, func(file string) error {
			return c.scanFile(site, file, i == 1, i >= 4)
		})
		if err != nil {
			return err
		}
	}
	for _, file := range []string{filepath.Join(c.root, "main.go"), filepath.Join(site.Dir, "site.json")} {
		if err := c.scanFile(site, file, false, false); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if cfg := site.Config; cfg != nil {
		base := siteBase(site, "/")
		for _, target := range []string{cfg.Icon, cfg.Password} {
			if message := c.index.target(site, base, target, false, http.MethodGet); message != "" {
				c.finding(site, filepath.Join(site.Dir, "site.json"), 1, "local-url", message)
			}
		}
	}
	return nil
}

func pageFiles(site routes.Site, route routes.Route) []string {
	files := []string{route.File}
	for dir := filepath.Dir(route.File); dir != site.Dir; dir = filepath.Dir(dir) {
		layout := filepath.Join(dir, "+layout.alela")
		if info, err := os.Lstat(layout); err == nil && info.Mode().IsRegular() {
			files = append(files, layout)
		}
	}
	return files
}

func walkInputs(ctx context.Context, root string, visit func(string) error) error {
	return filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			if file == root && os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() {
			return visit(file)
		}
		return nil
	})
}

func (c *checker) readDocument(file string, template bool) (document, error) {
	if cached, ok := c.docs[file]; ok {
		return cached, nil
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		return document{}, err
	}
	d := newDocument(string(raw), template)
	c.docs[file] = d
	return d, nil
}

type pageSource struct {
	file string
	doc  document
}

func (c *checker) page(site routes.Site, files []string, path string, unresolved bool) error {
	base := siteBase(site, path)
	hasLang, hasTitle := false, false
	docs := make([]pageSource, 0, len(files))
	for _, file := range slices.Backward(files) {
		doc, err := c.readDocument(file, true)
		if err != nil {
			return err
		}
		docs = append(docs, pageSource{file, doc})
	}
	base, unresolved = documentBase(docs, base, unresolved)
	for _, source := range docs {
		lang, title := c.inspect(site, source.file, source.doc, base, unresolved)
		hasLang, hasTitle = hasLang || lang, hasTitle || title
	}
	c.anchorLinks(site, docs)
	if !hasLang {
		c.finding(site, files[0], 1, "document-lang", "HTML document needs a nonempty lang attribute")
	}
	if !hasTitle {
		c.finding(site, files[0], 1, "document-title", "HTML document needs a nonempty title element")
	}
	return nil
}

func documentBase(docs []pageSource, original *url.URL, unresolved bool) (*url.URL, bool) {
	for _, source := range docs {
		for _, tag := range source.doc.tags {
			if tag.closing || !strings.EqualFold(tag.name, "base") {
				continue
			}
			if a, ok := tag.attrs["href"]; ok {
				if loc, err := url.Parse(a.value); err == nil && !a.dynamic {
					return original.ResolveReference(loc), unresolved
				}
				return original, true
			}
		}
	}
	return original, unresolved
}

func (c *checker) scanFile(site routes.Site, file string, static, component bool) error {
	raw, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	relativeName, _ := filepath.Rel(c.root, file)
	if c.secrets.matches([]byte(relativeName)) || credential.MatchString(relativeName) {
		c.finding(site, file, 1, "secret", "possible credential in a release filename")
	}
	if pos := credential.FindIndex(raw); pos != nil {
		c.finding(site, file, 1+bytes.Count(raw[:pos[0]], []byte{'\n'}), "secret", "possible credential in a release input")
	}
	for _, secret := range c.secrets {
		if pos := bytes.Index(raw, secret); pos >= 0 {
			c.finding(site, file, 1+bytes.Count(raw[:pos], []byte{'\n'}), "secret", "configured environment secret in a release input")
		}
	}
	extension := strings.ToLower(filepath.Ext(file))
	switch {
	case static && extension == ".css":
		d := newDocument(string(raw), false)
		relative, _ := filepath.Rel(filepath.Join(site.Dir, "static"), file)
		base := siteBase(site, "/static/"+filepath.ToSlash(relative))
		for _, link := range cssLinks(d.source, 0) {
			c.link(site, file, d, base, link, false)
		}
	case static && (extension == ".html" || extension == ".htm" || extension == ".svg"):
		d := newDocument(string(raw), false)
		relative, _ := filepath.Rel(filepath.Join(site.Dir, "static"), file)
		base := siteBase(site, "/static/"+filepath.ToSlash(relative))
		docs := []pageSource{{file, d}}
		base, unresolved := documentBase(docs, base, false)
		lang, title := c.inspect(site, file, d, base, unresolved)
		c.anchorLinks(site, docs)
		if extension != ".svg" && !lang {
			c.finding(site, file, 1, "document-lang", "HTML document needs a nonempty lang attribute")
		}
		if extension != ".svg" && !title {
			c.finding(site, file, 1, "document-title", "HTML document needs a nonempty title element")
		}
	case component && extension == ".alela":
		d, err := c.readDocument(file, true)
		if err != nil {
			return err
		}
		c.inspect(site, file, d, siteBase(site, "/"), true)
	}
	return nil
}

func (c *checker) link(site routes.Site, file string, d document, base *url.URL, link attribute, unresolved bool) {
	if !link.dynamic {
		if message := c.index.target(site, base, link.value, unresolved, http.MethodGet); message != "" {
			c.finding(site, file, d.line(link.pos), "local-url", message)
		}
	}
}

func componentTag(name string) bool {
	return name != "" && (name[0] >= 'A' && name[0] <= 'Z' || strings.Contains(name, "."))
}

func (c *checker) anchorLinks(site routes.Site, docs []pageSource) {
	anchors := make(map[string]bool)
	for _, source := range docs {
		doc := source.doc
		for _, tag := range doc.tags {
			if tag.closing {
				continue
			}
			switch strings.ToLower(tag.name) {
			case "script", "base", "raw":
				return // Runtime-created anchors or a different URL base are possible.
			}
			if doc.template && componentTag(tag.name) {
				return
			}
			id := tag.attrs["id"]
			if id.dynamic {
				return
			}
			anchors[id.value] = true
			if tag.name == "a" {
				a := tag.attrs["name"]
				if a.dynamic {
					return
				}
				anchors[a.value] = true
			}
		}
	}
	for _, source := range docs {
		doc := source.doc
		for _, tag := range doc.tags {
			a := tag.attrs["href"]
			if tag.name != "a" || a.dynamic || !strings.HasPrefix(a.value, "#") {
				continue
			}
			ref, err := url.Parse(a.value)
			if err == nil && ref.Fragment != "" && ref.Fragment != "top" &&
				!strings.Contains(ref.Fragment, ":~:") && !anchors[ref.Fragment] {
				c.finding(site, source.file, doc.line(a.pos), "local-anchor", "local fragment has no matching anchor")
			}
		}
	}
}

var inlineEvent = regexp.MustCompile(`^on(?:abort|afterprint|animationcancel|animationend|animationiteration|animationstart|auxclick|beforeinput|beforematch|beforeprint|beforetoggle|beforeunload|blur|cancel|canplay|canplaythrough|change|click|close|command|compositionend|compositionstart|compositionupdate|contextmenu|copy|cuechange|cut|dblclick|drag|dragend|dragenter|dragleave|dragover|dragstart|drop|durationchange|emptied|ended|error|focus|focusin|focusout|formdata|fullscreenchange|fullscreenerror|gotpointercapture|hashchange|input|invalid|keydown|keypress|keyup|load|loadeddata|loadedmetadata|loadstart|lostpointercapture|message|messageerror|mousedown|mouseenter|mouseleave|mousemove|mouseout|mouseover|mouseup|offline|online|pagehide|pagereveal|pageshow|pageswap|paste|pause|play|playing|pointercancel|pointerdown|pointerenter|pointerleave|pointermove|pointerout|pointerover|pointerrawupdate|pointerup|popstate|progress|ratechange|rejectionhandled|reset|resize|scroll|scrollend|securitypolicyviolation|seeked|seeking|select|selectionchange|selectstart|slotchange|stalled|storage|submit|suspend|timeupdate|toggle|touchcancel|touchend|touchmove|touchstart|transitioncancel|transitionend|transitionrun|transitionstart|unhandledrejection|unload|volumechange|waiting|wheel|webkitanimationend|webkittransitionend|begin|end|repeat)$`)

func (c *checker) inspect(site routes.Site, file string, d document, base *url.URL, unresolved bool) (lang, title bool) {
	svgDepth := 0
	for _, tag := range d.tags {
		name := strings.ToLower(tag.name)
		if tag.closing {
			if name == "svg" {
				svgDepth = max(0, svgDepth-1)
			}
			continue
		}
		if name == "svg" {
			svgDepth++
		}
		if name == "html" {
			lang = lang || tag.nonempty("lang")
		}
		if name == "title" && svgDepth == 0 {
			title = title || strings.TrimSpace(html.UnescapeString(tag.content)) != ""
		}
		hidden := strings.EqualFold(tag.attrs["aria-hidden"].value, "true")
		role := strings.ToLower(tag.attrs["role"].value)
		if name == "img" && !hidden && role != "presentation" && role != "none" {
			if _, ok := tag.attrs["alt"]; !ok && !tag.nonempty("aria-label") && !tag.nonempty("aria-labelledby") {
				c.finding(site, file, d.line(tag.pos), "image-alt", "image needs alternative text or an explicit decorative marker")
			}
		}
		if name == "canvas" && !hidden && role != "presentation" && role != "none" &&
			!tag.nonempty("aria-label") && !tag.nonempty("aria-labelledby") && !tag.nonempty("title") {
			c.finding(site, file, d.line(tag.pos), "canvas-label", "canvas needs an accessible label")
		}
		// Component attributes are props. Their rendered HTML is audited at the definition.
		if d.template && componentTag(tag.name) {
			continue
		}
		for key, attr := range tag.attrs {
			switch {
			case inlineEvent.MatchString(key):
				c.finding(site, file, d.line(attr.pos), "inline-event", "inline event handler is blocked by the site's script policy")
			case key == "src" || key == "poster" || key == "xlink:href" || key == "href" && name != "base":
				c.link(site, file, d, base, attr, unresolved)
			case key == "srcset" && !attr.dynamic:
				for _, value := range srcset(attr.value) {
					c.link(site, file, d, base, attribute{value: value, pos: attr.pos}, unresolved)
				}
			case key == "data-wasm" && !attr.dynamic:
				if !c.index.wasm[site.ID][attr.value] {
					c.finding(site, file, d.line(attr.pos), "wasm-module", "data-wasm names a module missing from this site")
				}
			case key == "style" && !attr.dynamic:
				for _, link := range cssLinks(attr.value, attr.pos) {
					c.link(site, file, d, base, link, unresolved)
				}
			}
		}
		if name == "style" {
			for _, link := range cssLinks(tag.content, tag.contentPos) {
				c.link(site, file, d, base, link, unresolved)
			}
		}
	}
	return lang, title
}
