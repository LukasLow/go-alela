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

func validAssetPath(name string) bool {
	return fs.ValidPath(name) && !strings.HasPrefix(name, ".") && !strings.Contains(name, "/.") && !strings.ContainsAny(name, "\\\x00")
}

func assets(embedded fs.FS, siteDir string) http.Handler {
	static, _ := embedded.(*embeddedStatic)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("asset")
		// Cache keys come exclusively from validated paths. A hit can reuse
		// this decision, including for a nested asset.
		if static != nil && (r.Method == http.MethodGet || r.Method == http.MethodHead) && static.serve(w, r, name) {
			return
		}
		if !validAssetPath(name) {
			http.NotFound(w, r)
			return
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
	w.Header().Add("Vary", "Accept-Encoding")
	w.Header().Set("Content-Type", "application/wasm")
	gzipQuality, identityQuality := wasmEncodingQualities(r.Header.Values("Accept-Encoding"))
	if gzipQuality > 0 && identityQuality <= gzipQuality {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
		if r.Method == http.MethodGet {
			io.Copy(w, file)
		}
		return
	}
	if identityQuality == 0 {
		http.Error(w, http.StatusText(http.StatusNotAcceptable), http.StatusNotAcceptable)
		return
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

// Absent identity is acceptable, but only an explicit preference outranks gzip.
func wasmEncodingQualities(values []string) (gzipQuality, identityQuality int) {
	gzipQuality, identityQuality, wildcard := -1, -1, -1
	for _, value := range values {
		for part := range strings.SplitSeq(value, ",") {
			name, params, hasParams := strings.Cut(part, ";")
			var quality *int
			switch name := strings.TrimSpace(name); {
			case strings.EqualFold(name, "gzip"):
				quality = &gzipQuality
			case strings.EqualFold(name, "identity"):
				quality = &identityQuality
			case name == "*":
				quality = &wildcard
			default:
				continue
			}
			q := 1000
			if hasParams {
				q = encodingQuality(params)
			}
			// Honor exclusions even if another field repeats the coding.
			if *quality < 0 || q < *quality {
				*quality = q
			}
		}
	}
	if gzipQuality < 0 {
		gzipQuality = wildcard
	}
	if identityQuality < 0 && wildcard == 0 {
		identityQuality = 0
	}
	return gzipQuality, identityQuality
}

func encodingQuality(params string) int {
	key, value, ok := strings.Cut(params, "=")
	if !ok || !strings.EqualFold(strings.TrimSpace(key), "q") {
		return 0
	}
	whole, fraction, _ := strings.Cut(strings.TrimSpace(value), ".")
	if (whole != "0" && whole != "1") || len(fraction) > 3 {
		return 0
	}
	q := int(whole[0]-'0') * 1000
	place := 100
	for i := range len(fraction) {
		digit := fraction[i]
		if digit < '0' || digit > '9' || whole == "1" && digit != '0' {
			return 0
		}
		q += int(digit-'0') * place
		place /= 10
	}
	return q
}
