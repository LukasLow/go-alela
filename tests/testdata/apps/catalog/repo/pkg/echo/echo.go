package echo

import (
	"io"
	"net/http"
)

func Submit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusCreated)
	io.Copy(w, r.Body)
}
