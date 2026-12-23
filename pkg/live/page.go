package live

import (
	"bytes"
	"errors"
	"github.com/LukasLow/go-alela/pkg/completeness"
	"github.com/LukasLow/go-alela/pkg/security"
	"io"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"sync"
)

var documents = sync.Pool{New: func() any { return new(document) }}

type document struct {
	bytes.Buffer
	head int
	wasm bool
}

func (d *document) AlelaHead() { d.head = d.Len() }
func (d *document) AlelaWASM() { d.wasm = true }

// Renderer writes trusted template output into w.
type Renderer func(w io.Writer, r *http.Request, props map[string]any) error

// Page renders an inner view surrounded by zero or more layouts, inside out.
func Page(page Renderer, layouts ...Renderer) http.Handler {
	return LoadedPage(nil, page, layouts...)
}

// Loader prepares props before any layout or component renders.
// Return fs.ErrNotExist to respond with HTTP 404.
type Loader func(*http.Request) (map[string]any, error)

// LoadedPage shares loader values with the page and its surrounding layouts.
func LoadedPage(load Loader, page Renderer, layouts ...Renderer) http.Handler {
	for _, layout := range layouts {
		child := page
		page = func(w io.Writer, r *http.Request, props map[string]any) error {
			outer := maps.Clone(props)
			outer["children"] = func(out io.Writer) error { return child(out, r, props) }
			return layout(w, r, outer)
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := documents.Get().(*document)
		body.Reset()
		body.head = -1
		body.wasm = false
		defer func() {
			if body.Cap() <= 65536 {
				documents.Put(body)
			}
		}()
		var props map[string]any
		var err error
		if load != nil {
			props, err = load(r)
		}
		if props == nil {
			props = map[string]any{}
		}
		if err == nil {
			err = page(body, r, props)
		}
		if errors.Is(err, fs.ErrNotExist) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			log.Printf("render %s: %v", r.URL.Path, err)
			http.Error(w, "Rendering failed", 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if body.wasm {
			security.EnableWASM(w)
		}
		w.Write(completeness.Document(w, r, body.Bytes(), body.head))
	})
}
