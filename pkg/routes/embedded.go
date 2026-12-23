package routes

import (
	"embed"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"sync"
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
	mu    sync.RWMutex
	files map[string]staticResponse
	size  int
}

type staticResponse struct {
	body         []byte
	mime, length string
}

func (s *embeddedStatic) lookup(name string) (staticResponse, bool) {
	s.mu.RLock()
	hit, ok := s.files[name]
	full := len(s.files) >= 256 || s.size >= 4<<20
	remaining := (4 << 20) - s.size
	s.mu.RUnlock()
	if ok || full || !validAssetPath(name) {
		return hit, ok
	}
	info, err := fs.Stat(s.FS, name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 64<<10 || info.Size() > int64(remaining) {
		return staticResponse{}, false
	}
	body, err := fs.ReadFile(s.FS, name)
	if err != nil {
		return staticResponse{}, false
	}
	typ := mime.TypeByExtension(path.Ext(name))
	if typ == "" {
		typ = http.DetectContentType(body)
	}
	hit = staticResponse{body, typ, strconv.Itoa(len(body))}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.files == nil {
		s.files = make(map[string]staticResponse)
	}
	if _, exists := s.files[name]; !exists && len(s.files) < 256 && s.size+len(body) <= 4<<20 {
		s.files[name] = hit
		s.size += len(body)
	}
	return hit, true
}

func (s *embeddedStatic) serve(w http.ResponseWriter, r *http.Request, name string) bool {
	for _, key := range [...]string{"Range", "If-Range", "If-Match", "If-None-Match", "If-Modified-Since", "If-Unmodified-Since"} {
		if len(r.Header[key]) != 0 {
			return false
		}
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
