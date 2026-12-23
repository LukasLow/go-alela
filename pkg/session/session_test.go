package session

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func newManager(t *testing.T, options Options) *Manager {
	t.Helper()
	manager, err := New(options)
	if err != nil {
		t.Fatal(err)
	}
	return manager
}

func request(manager *Manager, host string, cookie *http.Cookie, action func(*Session)) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "https://"+host+"/", nil)
	if cookie != nil {
		r.AddCookie(cookie)
	}
	manager.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		s, _ := From(r)
		action(s)
	})).ServeHTTP(w, r)
	return w
}

func cookieFrom(t *testing.T, response *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	cookies := response.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	return cookies[0]
}

func TestSessionCookieAndHostIsolation(t *testing.T) {
	manager := newManager(t, Options{Secure: true, SameSite: http.SameSiteStrictMode})
	cookie := cookieFrom(t, request(manager, "Atlas.Example:443", nil, func(s *Session) {
		s.Set("user", "Ada")
	}))
	if cookie.Name != "__Host-alela_session" || cookie.Domain != "" || cookie.Path != "/" ||
		!cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.MaxAge != 43200 {
		t.Fatalf("wrong cookie: %+v", cookie)
	}
	id, err := base64.RawURLEncoding.Strict().DecodeString(cookie.Value)
	if err != nil || len(id) != idBytes {
		t.Fatalf("cookie ID isn't a %d-byte token", idBytes)
	}
	request(manager, "atlas.example:8443", cookie, func(s *Session) {
		if got := s.Get("user"); got != "Ada" {
			t.Fatalf("valid session user = %q", got)
		}
	})
	for _, host := range []string{"other.example", "child.atlas.example"} {
		response := request(manager, host, cookie, func(s *Session) {
			if got := s.Get("user"); got != "" {
				t.Fatalf("foreign host read user %q", got)
			}
			s.Set("user", "Katherine")
		})
		if clone := cookieFrom(t, response); clone.Value == cookie.Value {
			t.Fatalf("foreign host reused ID")
		}
	}
	request(manager, "atlas.example", cookie, func(s *Session) {
		if got := s.Get("user"); got != "Ada" {
			t.Fatalf("foreign host overwrote session with %q", got)
		}
	})
}

func TestAnonymousRequestsAndUnknownIDs(t *testing.T) {
	manager := newManager(t, Options{})
	if _, ok := From(httptest.NewRequest(http.MethodGet, "/", nil)); ok {
		t.Fatal("request without middleware has a session")
	}
	attempt := &http.Cookie{Name: "alela_session", Value: base64.RawURLEncoding.EncodeToString(make([]byte, idBytes))}
	response := request(manager, "atlas.example", attempt, func(s *Session) {
		if s == nil || s.Get("user") != "" {
			t.Fatal("anonymous request should receive an empty handle")
		}
	})
	if len(response.Result().Cookies()) != 0 || len(manager.state) != 0 {
		t.Fatal("a read allocated session state")
	}
	cookie := cookieFrom(t, request(manager, "atlas.example", attempt, func(s *Session) {
		s.Set("user", "Ada")
	}))
	if cookie.Value == attempt.Value {
		t.Fatal("server accepted a client-chosen session ID")
	}
}

func TestExpiryAndCapacity(t *testing.T) {
	manager := newManager(t, Options{
		TTL: time.Minute, MaxSessions: 1, MaxValues: 1, MaxKeyBytes: 4, MaxValueBytes: 4,
	})
	now := time.Now().UTC().Truncate(time.Second)
	manager.now = func() time.Time { return now }
	first := cookieFrom(t, request(manager, "atlas.example", nil, func(s *Session) {
		s.Set("long key", "no")
		s.Set("key", "large")
		s.Set("key", "one")
		s.Set("next", "no")
		s.Set("key", "two")
		if s.Get("key") != "two" || s.Get("next") != "" {
			t.Fatal("value budget or overwrite behavior violated")
		}
	}))
	if !first.Expires.Equal(now.Add(time.Minute)) {
		t.Fatalf("expiry = %v", first.Expires)
	}
	rejected := request(manager, "atlas.example", nil, func(s *Session) {
		s.Set("key", "no")
		if err := s.Rotate(); err == nil {
			t.Fatal("rotation created a session at capacity")
		}
	})
	if len(rejected.Result().Cookies()) != 0 || len(manager.state) != 1 {
		t.Fatal("capacity overflow created state")
	}
	now = now.Add(time.Minute)
	next := cookieFrom(t, request(manager, "atlas.example", first, func(s *Session) {
		if s.Get("key") != "" {
			t.Fatal("session was usable at its expiration")
		}
		s.Set("key", "new")
	}))
	if next.Value == first.Value || len(manager.state) != 1 {
		t.Fatal("expiry did not reclaim the session")
	}
}

func TestRotateLogoutAndStaleHandle(t *testing.T) {
	manager := newManager(t, Options{MaxSessions: 1})
	first := cookieFrom(t, request(manager, "atlas.example", nil, func(s *Session) {
		s.Set("user", "Ada")
	}))
	var rotated *http.Cookie
	request(manager, "atlas.example", first, func(stale *Session) {
		rotated = cookieFrom(t, request(manager, "atlas.example", first, func(current *Session) {
			if err := current.Rotate(); err != nil {
				t.Fatal(err)
			}
			if current.Get("user") != "Ada" {
				t.Fatal("rotation discarded values")
			}
		}))
		if stale.Get("user") != "" || stale.Rotate() == nil {
			t.Fatal("an in-flight request reused a rotated ID")
		}
		stale.Set("user", "Katherine")
	})
	if rotated.Value == first.Value {
		t.Fatal("rotation reused the old ID")
	}
	deleted := cookieFrom(t, request(manager, "atlas.example", rotated, func(s *Session) {
		if s.Get("user") != "Ada" {
			t.Fatal("stale handle changed the new session")
		}
		s.Logout()
		if s.Get("user") != "" {
			t.Fatal("logout didn't clear the request session")
		}
	}))
	if deleted.Value != "" || deleted.MaxAge != -1 || deleted.Name != rotated.Name || deleted.Path != rotated.Path {
		t.Fatalf("wrong deletion cookie: %+v", deleted)
	}
	request(manager, "atlas.example", rotated, func(s *Session) {
		if s.Get("user") != "" {
			t.Fatal("replaying a logged out ID recovered a value")
		}
	})
}

func TestConcurrentRequests(t *testing.T) {
	manager := newManager(t, Options{MaxValues: 32})
	cookie := cookieFrom(t, request(manager, "atlas.example", nil, func(s *Session) {
		s.Set("initial", "1")
	}))
	var wg sync.WaitGroup
	for i := 0; i < 24; i++ {
		wg.Go(func() {
			request(manager, "atlas.example", cookie, func(s *Session) {
				key := fmt.Sprintf("key_%d", i)
				s.Set(key, "value")
				if s.Get(key) != "value" {
					t.Errorf("concurrent write lost at %s", key)
				}
			})
		})
	}
	wg.Wait()
	request(manager, "atlas.example", cookie, func(s *Session) {
		for i := 0; i < 24; i++ {
			if key := fmt.Sprintf("key_%d", i); s.Get(key) != "value" {
				t.Errorf("missing stored value at %s", key)
			}
		}
	})
}

func TestInvalidOptions(t *testing.T) {
	for _, options := range []Options{
		{CookieName: "bad name"}, {CookieName: "__Host-session"}, {SameSite: http.SameSiteNoneMode},
		{SameSite: http.SameSite(9)}, {TTL: -1}, {MaxSessions: -1}, {MaxValues: -1},
		{MaxKeyBytes: -1}, {MaxValueBytes: -1},
	} {
		if _, err := New(options); err == nil {
			t.Errorf("New(%+v) returned no error", options)
		}
	}
}

func TestAmbiguousCookie(t *testing.T) {
	m := newManager(t, Options{CookieName: "sid"})
	r := httptest.NewRequest("GET", "https://example.test/", nil)
	r.Header.Set("Cookie", "sid=a; sid=b")
	w := httptest.NewRecorder()
	m.Middleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("ambiguous request reached application") })).ServeHTTP(w, r)
	if w.Code != 400 {
		t.Fatal(w.Code)
	}
}
