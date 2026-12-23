//go:build alela

package routes

import "net/http"

func Handle(w http.ResponseWriter, r *http.Request) { counts.ServeHTTP(w, r) }
