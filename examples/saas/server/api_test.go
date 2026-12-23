//go:build alela

package routes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/LukasLow/go-alela/pkg/security"
)

func testPulsRouter(s *pulsStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/session", s.getSession)
	mux.HandleFunc("POST /api/v1/session", s.postSession)
	mux.HandleFunc("DELETE /api/v1/session", s.deleteSession)
	mux.HandleFunc("GET /api/v1/monitors", s.getMonitors)
	mux.HandleFunc("POST /api/v1/monitors", s.postMonitor)
	mux.HandleFunc("PATCH /api/v1/monitors/{id}", s.patchMonitor)
	mux.HandleFunc("DELETE /api/v1/monitors/{id}", s.deleteMonitor)
	mux.HandleFunc("GET /api/v1/events", s.events)
	mux.HandleFunc("GET /api/v1/ws", s.websocket)
	return security.Wrap(mux, security.Options{})
}

func testPulsCall(h http.Handler, method, path, body, token string, change func(*http.Request)) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, "https://puls.example"+path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if change != nil {
		change(r)
	}
	h.ServeHTTP(w, r)
	return w
}

func testPulsAppLogin(t *testing.T, h http.Handler, workspace string) string {
	t.Helper()
	w := testPulsCall(h, http.MethodPost, "/api/v1/session", fmt.Sprintf(`{"workspace":%q}`, workspace), "", func(r *http.Request) {
		r.Header.Set("X-Puls-Client", "app")
	})
	var result struct{ Token, Workspace string }
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != 200 ||
		result.Token == "" || result.Workspace != workspace || len(w.Result().Cookies()) != 0 {
		t.Fatalf("app login failed: %d %v %s", w.Code, err, w.Body)
	}
	return result.Token
}

func testPulsSnapshot(t *testing.T, w *httptest.ResponseRecorder) pulsSnapshot {
	t.Helper()
	var result pulsSnapshot
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != 200 {
		t.Fatalf("failed snapshot: %d %v %s", w.Code, err, w.Body)
	}
	return result
}

func TestPulsBrowserSessionAndOrigin(t *testing.T) {
	h := testPulsRouter(newPulsStore())
	w := testPulsCall(h, "POST", "/api/v1/session", `{"workspace":"atelier"}`, "", nil)
	cookies := w.Result().Cookies()
	if w.Code != 200 || bytes.Contains(w.Body.Bytes(), []byte("token")) || len(cookies) != 1 {
		t.Fatalf("browser login failed: %d %s", w.Code, w.Body)
	}
	cookie := cookies[0]
	if cookie.Name != pulsCookie || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" {
		t.Fatalf("cookie missing protections: %v", cookie)
	}
	attach := func(r *http.Request) { r.AddCookie(cookie) }
	first := testPulsSnapshot(t, testPulsCall(h, "GET", "/api/v1/monitors", "", "", attach))
	if first.Workspace != "atelier" || len(first.Monitors) != 6 || first.Monitors[2].Status != "down" {
		t.Fatalf("wrong snapshot: %+v", first)
	}
	w = testPulsCall(h, "POST", "/api/v1/monitors", `{"name":"Other","url":"https://other.example"}`, "", func(r *http.Request) {
		attach(r)
		r.Header.Set("Origin", "https://other.example")
	})
	if w.Code != 403 {
		t.Fatalf("cross-origin write got %d", w.Code)
	}
	w = testPulsCall(h, "DELETE", "/api/v1/session", "", "", attach)
	if w.Code != 204 || len(w.Result().Cookies()) != 1 || w.Result().Cookies()[0].MaxAge != -1 {
		t.Fatalf("logout failed: %d %v", w.Code, w.Header())
	}
	if w := testPulsCall(h, "GET", "/api/v1/monitors", "", "", attach); w.Code != 401 {
		t.Fatalf("logged out token accepted: %d", w.Code)
	}
}

func TestPulsMonitorCRUDAndIsolation(t *testing.T) {
	h := testPulsRouter(newPulsStore())
	atelier := testPulsAppLogin(t, h, "atelier")
	nord := testPulsAppLogin(t, h, "nord")
	before := testPulsSnapshot(t, testPulsCall(h, "GET", "/api/v1/monitors", "", nord, nil))
	w := testPulsCall(h, "POST", "/api/v1/monitors", `{"name":"  Hilfe  ","url":"https://help.example"}`, atelier, nil)
	var monitor pulsMonitor
	if err := json.Unmarshal(w.Body.Bytes(), &monitor); w.Code != 201 || err != nil || monitor.Name != "Hilfe" || !strings.HasPrefix(monitor.ID, "atelier-") {
		t.Fatalf("monitor creation failed: %d %s", w.Code, w.Body)
	}
	path := "/api/v1/monitors/" + monitor.ID
	if w := testPulsCall(h, "PATCH", path, `{"status":"paused"}`, nord, nil); w.Code != 404 {
		t.Fatalf("cross-workspace change returned %d", w.Code)
	}
	if w := testPulsCall(h, "DELETE", path, "", nord, nil); w.Code != 404 {
		t.Fatalf("cross-workspace delete returned %d", w.Code)
	}
	w = testPulsCall(h, "PATCH", path, `{"status":"paused"}`, atelier, nil)
	if err := json.Unmarshal(w.Body.Bytes(), &monitor); w.Code != 200 || err != nil || monitor.Status != "paused" || monitor.History[len(monitor.History)-1] != "paused" {
		t.Fatalf("monitor update failed: %d %s", w.Code, w.Body)
	}
	if w = testPulsCall(h, "DELETE", path, "", atelier, nil); w.Code != 204 {
		t.Fatalf("monitor deletion failed: %d", w.Code)
	}
	after := testPulsSnapshot(t, testPulsCall(h, "GET", "/api/v1/monitors", "", nord, nil))
	if before.Revision != after.Revision || len(after.Monitors) != 6 {
		t.Fatal("foreign workspace revision/data changed")
	}
	for _, request := range []struct {
		body   string
		status int
	}{
		{`{"name":"No","url":"javascript:alert(1)"}`, 422},
		{`{"name":"No","url":"https://user:password@other.example"}`, 422},
		{`{"name":"No","url":"https://other.example","status":"up"}`, 400},
		{`{"name":"No","url":"https://other.example"} {}`, 400},
		{strings.Repeat("x", 5000), 413},
	} {
		if w := testPulsCall(h, "POST", "/api/v1/monitors", request.body, atelier, nil); w.Code != request.status {
			t.Errorf("invalid input got %d, want %d", w.Code, request.status)
		}
	}
}

func TestPulsExpiryAndURLCredentials(t *testing.T) {
	s := newPulsStore()
	now := time.Now()
	s.now = func() time.Time { return now }
	h := testPulsRouter(s)
	token := testPulsAppLogin(t, h, "nord")
	if w := testPulsCall(h, "GET", "/api/v1/events?token="+token, "", "", nil); w.Code != 400 {
		t.Fatalf("URL credential was accepted, HTTP %d", w.Code)
	}
	r := httptest.NewRequest("GET", "https://puls.example/", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	session := s.authenticate(r)
	now = now.Add(pulsSessionTTL)
	if w := testPulsCall(h, "GET", "/api/v1/monitors", "", token, nil); w.Code != 401 {
		t.Fatalf("expired session accepted: %d", w.Code)
	}
	select {
	case <-session.done:
	default:
		t.Fatal("expiry left stream authorization open")
	}
}
