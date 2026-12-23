package audit

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"

	"github.com/LukasLow/go-alela/pkg/routes"
)

// AuthoredPath maps a staged site path relative to stage to its authored
// counterpart relative to root.
func AuthoredPath(root, stage string, site routes.Site, id, file string) string {
	staged := filepath.Join(stage, file)
	rel, err := filepath.Rel(site.Dir, staged)
	if err != nil || !filepath.IsLocal(rel) {
		return file
	}
	if rel == "site.json" {
		return filepath.Join("alela", "sites", id+".json")
	}
	kind, tail, ok := strings.Cut(rel, string(filepath.Separator))
	if !ok {
		return file
	}
	switch kind {
	case "routes":
		if filepath.Ext(tail) == ".go" {
			original := filepath.Join(root, "alela", kind, id, tail)
			if _, err := os.Lstat(original); os.IsNotExist(err) {
				header, err := os.ReadFile(staged)
				if err == nil && bytes.HasPrefix(header, []byte("// Code generated from an Alela API declaration. DO NOT EDIT.\n")) {
					tail = filepath.Join(filepath.Dir(tail), "+api.alela")
				}
			}
		}
	case "static", "components":
		if id == "www" || id == "app" {
			local := filepath.Join(root, "alela", kind, id, tail)
			shared := filepath.Join(root, "alela", kind, "+shared", tail)
			if _, err := os.Lstat(local); os.IsNotExist(err) {
				if info, err := os.Lstat(shared); err == nil && info.Mode().IsRegular() {
					id = "+shared"
				}
			}
		}
	case "wasm":
	default:
		return file
	}
	return filepath.Join("alela", kind, id, tail)
}
