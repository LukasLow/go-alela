//go:build alela

package routes

import (
	"io/fs"
	"net/http"
)

func Load(r *http.Request) (map[string]any, error) {
	note := lookup(r.PathValue("slug"))
	if note == nil {
		return nil, fs.ErrNotExist
	}
	return map[string]any{"note": note}, nil
}
