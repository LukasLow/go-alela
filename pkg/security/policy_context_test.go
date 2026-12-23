package security

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPolicyInheritsContext(t *testing.T) {
	type key struct{}
	ctx, cancel := context.WithTimeout(context.WithValue(t.Context(), key{}, "outer"), time.Minute)
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, "GET", "https://example.test/", nil)
	if Nonce(req) != "" {
		t.Fatal("nonce before Wrap")
	}
	Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		deadline, _ := ctx.Deadline()
		got, ok := r.Context().Deadline()
		if !ok || got != deadline || r.Context().Value(key{}) != "outer" || Nonce(r) == "" {
			t.Fatal("lost request context")
		}
		cancel()
		if r.Context().Err() != context.Canceled || context.Cause(r.Context()) != context.Canceled {
			t.Fatal("lost cancellation")
		}
	}), Options{}).ServeHTTP(httptest.NewRecorder(), req)
	if Nonce(req) != "" {
		t.Fatal("changed original request")
	}
}
