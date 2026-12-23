package routes

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

func assets(embedded fs.FS, siteDir string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("asset")
		if !fs.ValidPath(name) || name == "." || strings.ContainsAny(name, "\\\x00") {
			http.NotFound(w, r)
			return
		}
		for part := range strings.SplitSeq(name, "/") {
			if strings.HasPrefix(part, ".") {
				http.NotFound(w, r)
				return
			}
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		files := embedded
		if files == nil && siteDir != "" {
			directory := filepath.Join(siteDir, "static")
			info, err := os.Lstat(directory)
			if err != nil || !info.IsDir() {
				http.NotFound(w, r)
				return
			}
			root, err := os.OpenRoot(directory)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			defer root.Close()
			info, err = root.Stat(name)
			if err != nil || !info.Mode().IsRegular() {
				http.NotFound(w, r)
				return
			}
			files = root.FS()
		}
		if files == nil {
			http.NotFound(w, r)
			return
		}
		if embedded != nil && siteDir == "" && strings.HasSuffix(name, ".wasm") {
			if file, err := files.Open(name + ".gz"); err == nil {
				defer file.Close()
				if info, err := file.Stat(); err == nil && info.Mode().IsRegular() {
					serveCompressedWASM(w, r, file, info.Size())
					return
				}
			}
		}
		file, err := files.Open(name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		content, ok := file.(io.ReadSeeker)
		if !ok {
			data, err := io.ReadAll(file)
			if err != nil {
				if errors.Is(err, fs.ErrNotExist) {
					http.NotFound(w, r)
				} else {
					http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				}
				return
			}
			content = bytes.NewReader(data)
		}
		http.ServeContent(w, r, path.Base(name), info.ModTime(), content)
	})
}

// Stream the embedded representation without allocating a copy of the whole module.
func serveCompressedWASM(w http.ResponseWriter, r *http.Request, file io.Reader, size int64) {
	w.Header().Set("Vary", "Accept-Encoding")
	w.Header().Set("Content-Type", "application/wasm")
	for part := range strings.SplitSeq(r.Header.Get("Accept-Encoding"), ",") {
		if strings.TrimSpace(part) == "gzip" {
			w.Header().Set("Content-Encoding", "gzip")
			w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
			if r.Method == "GET" {
				io.Copy(w, file)
			}
			return
		}
	}
	reader, err := gzip.NewReader(file)
	if err != nil {
		http.Error(w, "Invalid WASM asset", 500)
		return
	}
	defer reader.Close()
	if r.Method == "GET" {
		io.Copy(w, reader)
	}
}
