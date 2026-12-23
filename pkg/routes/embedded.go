package routes

import (
	"embed"
	"io/fs"
	"maps"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// EmbeddedStatic exposes an immutable directory from the application binary.
// Only ordinary requests for small files are cached. Mutable file systems
// passed directly to Site.Static retain their normal open-on-request behavior.
func EmbeddedStatic(files embed.FS, dir string) fs.FS {
	sub, err := fs.Sub(files, dir)
	if err != nil {
		panic(err)
	}
	return &embeddedStatic{FS: sub}
}

type embeddedStatic struct {
	fs.FS
	mu    sync.Mutex
	cache atomic.Pointer[staticSnapshot]
}

// Published snapshots are immutable. Writers copy only the map, sharing
// response bodies with any readers still using the previous snapshot.
type staticSnapshot struct {
	files map[string]staticResponse
	size  int
}

type staticResponse struct {
	body         []byte
	mime, length string
}

const (
	staticMaxEntries = 256
	staticMaxBytes   = 4 << 20
	staticMaxFile    = 64 << 10
)

func (s *embeddedStatic) lookup(name string) (staticResponse, bool) {
	snapshot := s.cache.Load()
	if snapshot != nil {
		if hit, ok := snapshot.files[name]; ok {
			return hit, true
		}
		if len(snapshot.files) >= staticMaxEntries || snapshot.size >= staticMaxBytes {
			return staticResponse{}, false
		}
	}

	// WASM uses the asset handler's representation negotiation.
	if !validAssetPath(name) || strings.HasSuffix(name, ".wasm") {
		return staticResponse{}, false
	}
	info, err := fs.Stat(s.FS, name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > staticMaxFile {
		return staticResponse{}, false
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	var current staticSnapshot
	if snapshot := s.cache.Load(); snapshot != nil {
		current = *snapshot
		if hit, ok := current.files[name]; ok {
			return hit, true
		}
	}
	remaining := staticMaxBytes - current.size
	if len(current.files) >= staticMaxEntries || info.Size() > int64(remaining) {
		return staticResponse{}, false
	}

	body, err := fs.ReadFile(s.FS, name)
	if err != nil || len(body) > staticMaxFile || len(body) > remaining {
		return staticResponse{}, false
	}
	typ := mime.TypeByExtension(path.Ext(name))
	if typ == "" {
		typ = http.DetectContentType(body)
	}
	hit := staticResponse{body, typ, strconv.Itoa(len(body))}
	files := maps.Clone(current.files)
	if files == nil {
		files = make(map[string]staticResponse)
	}
	files[name] = hit
	s.cache.Store(&staticSnapshot{files: files, size: current.size + len(body)})
	return hit, true
}

func (s *embeddedStatic) serve(w http.ResponseWriter, r *http.Request, name string) bool {
	header := r.Header
	if len(header) != 0 && (len(header["Range"]) != 0 ||
		len(header["If-Range"]) != 0 ||
		len(header["If-Match"]) != 0 ||
		len(header["If-None-Match"]) != 0 ||
		len(header["If-Modified-Since"]) != 0 ||
		len(header["If-Unmodified-Since"]) != 0) {
		return false
	}
	h := w.Header()
	if len(h["Content-Encoding"]) != 0 {
		return false
	}
	file, ok := s.lookup(name)
	if !ok {
		return false
	}
	// One request-local backing array. Bound capacities so Header.Add
	// on one key never overwrites a neighboring value.
	values := [...]string{file.mime, "bytes", file.length}
	if _, set := h["Content-Type"]; !set {
		h["Content-Type"] = values[:1:1]
	}
	h["Accept-Ranges"] = values[1:2:2]
	h["Content-Length"] = values[2:3:3]
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write(file.body)
	}
	return true
}
