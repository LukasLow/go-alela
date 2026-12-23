package security

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/LukasLow/go-alela/pkg/session"
)

func TestAuthorizeSessionPrincipal(t *testing.T) {
	manager, err := session.New(session.Options{})
	if err != nil {
		t.Fatal(err)
	}
	requireFailure := func(err error, status int) {
		t.Helper()
		var failure *Failure
		if !errors.As(err, &failure) || failure.Status != status {
			t.Fatalf("authorization error = %v, want HTTP %d", err, status)
		}
	}
	never := func(string) bool {
		t.Fatal("policy evaluated for an anonymous principal")
		return false
	}
	_, err = Authorize(nil, "user", never)
	requireFailure(err, http.StatusUnauthorized)
	handler := manager.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		current, _ := session.From(r)
		_, err := Authorize(current, "user", never)
		requireFailure(err, http.StatusUnauthorized)

		current.Set("user", " \u2003 ")
		_, err = Authorize(current, "user", never)
		requireFailure(err, http.StatusUnauthorized)

		current.Set("user", " alice ")
		_, err = Authorize(current, "user", nil)
		requireFailure(err, http.StatusForbidden)

		_, err = Authorize(current, "user", func(principal string) bool { return principal == "alice" })
		requireFailure(err, http.StatusForbidden)

		calls := 0
		principal, err := Authorize(current, "user", func(principal string) bool {
			calls++
			return principal == " alice "
		})
		if err != nil || principal != " alice " || calls != 1 {
			t.Fatalf("authorize = %q, %v (policy called %d times)", principal, err, calls)
		}
		current.Logout()
		_, err = Authorize(current, "user", never)
		requireFailure(err, http.StatusUnauthorized)
	}))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "http://localhost/", nil))
}
