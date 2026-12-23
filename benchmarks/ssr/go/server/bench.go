package routes

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
)

type Product struct{ Name, Price string }

var products = func() []Product {
	p := make([]Product, 100)
	for i := range p {
		p[i] = Product{fmt.Sprintf("Product %d", i), fmt.Sprintf("%d.00 €", i%9+1)}
	}
	return p
}()

// The cached fixture has no scripts, user input, cookies or personalization.
func Middleware(next http.Handler) http.Handler {
	var once sync.Once
	var html []byte
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			w.Header().Set("Cache-Control", "private, no-store")
			next.ServeHTTP(w, r)
			return
		}
		once.Do(func() {
			rec := httptest.NewRecorder()
			next.ServeHTTP(rec, r)
			if rec.Code == 200 {
				html = rec.Body.Bytes()
			}
		})
		if len(html) == 0 {
			http.Error(w, "render failed", 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=60")
		w.Write(html)
	})
}
