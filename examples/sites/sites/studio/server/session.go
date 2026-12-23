package routes

import (
	"github.com/LukasLow/go-alela/pkg/session"
	"net/http"
)

var visitors = func() *session.Manager {
	m, err := session.New(session.Options{})
	if err != nil {
		panic(err)
	}
	return m
}()

func Middleware(next http.Handler) http.Handler {
	return visitors.Middleware(next)
}
