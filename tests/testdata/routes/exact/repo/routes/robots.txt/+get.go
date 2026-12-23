package example

import "net/http"

func Handle(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte("User-agent: *\n"))
}
