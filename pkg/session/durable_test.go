//go:build darwin || linux

package session

import (
	"bytes"
	"encoding/base64"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func durablePath(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "private")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "sessions.json")
}

func openDurable(t *testing.T, path string, opts Options) *Manager {
	t.Helper()
	m, err := OpenDisk(path, opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := m.Close(); err != nil {
			t.Error(err)
		}
	})
	return m
}

func TestDurableLifecycle(t *testing.T) {
	path := durablePath(t)
	opts := Options{Secure: true, MaxSessions: 1}
	if err := ProvisionDisk(path, opts); err != nil {
		t.Fatal(err)
	}
	if err := ProvisionDisk(path, opts); !errors.Is(err, os.ErrExist) {
		t.Fatalf("re-provision error: %v", err)
	}
	first := openDurable(t, path, opts)
	if surprise, err := OpenDisk(path, opts); err == nil {
		surprise.Close()
		t.Fatal("second manager acquired the active store")
	}
	cookie := cookieFrom(t, request(first, "example.test", nil, func(s *Session) {
		if err := s.SetChecked("user", "Adele"); err != nil {
			t.Fatal(err)
		}
	}))
	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(onDisk, []byte(cookie.Value)) || bytes.Contains(onDisk, raw) ||
		!bytes.Contains(onDisk, []byte(digestID(raw))) {
		t.Fatalf("unexpected durable session ID encoding")
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("snapshot permission error: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second := openDurable(t, path, opts)
	if w := request(first, "example.test", cookie, func(*Session) { t.Error("closed manager served a request") }); w.Code != 503 {
		t.Fatalf("closed manager status %d", w.Code)
	}
	rotated := cookieFrom(t, request(second, "example.test", cookie, func(s *Session) {
		if s.Get("user") != "Adele" {
			t.Fatal("session was lost on restart")
		}
		request(second, "foreign.test", cookie, func(foreign *Session) {
			if foreign.Get("user") != "" {
				t.Fatal("session crossed hosts")
			}
		})
		if err := s.Rotate(); err != nil {
			t.Fatal(err)
		}
		if s.Get("user") != "Adele" {
			t.Fatal("rotation lost data")
		}
	}))
	if rotated.Value == cookie.Value {
		t.Fatal("rotation reused bearer token")
	}
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}
	third := openDurable(t, path, opts)
	request(third, "example.test", cookie, func(s *Session) {
		if s.Get("user") != "" {
			t.Fatal("rotation did not persist revocation")
		}
	})
	cleared := cookieFrom(t, request(third, "example.test", rotated, func(s *Session) {
		if s.Get("user") != "Adele" {
			t.Fatal("replacement session was lost")
		}
		if err := s.LogoutChecked(); err != nil {
			t.Fatal(err)
		}
	}))
	if cleared.MaxAge != -1 || cleared.Value != "" {
		t.Fatalf("invalid expiry cookie")
	}
	if err := third.Close(); err != nil {
		t.Fatal(err)
	}
	last := openDurable(t, path, opts)
	request(last, "example.test", rotated, func(s *Session) {
		if s.Get("user") != "" {
			t.Fatal("logout did not persist revocation")
		}
	})
}

func TestDurableExpiresAcrossRestart(t *testing.T) {
	opts := Options{TTL: time.Minute, MaxSessions: 1}
	path := durablePath(t)
	if err := ProvisionDisk(path, opts); err != nil {
		t.Fatal(err)
	}
	m := openDurable(t, path, opts)
	m.now = func() time.Time { return time.Now().Add(-2 * time.Minute) }
	first := cookieFrom(t, request(m, "example.test", nil, func(s *Session) { s.Set("role", "admin") }))
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	m = openDurable(t, path, opts)
	next := cookieFrom(t, request(m, "example.test", first, func(s *Session) {
		if s.Get("role") != "" {
			t.Fatal("expired session accepted")
		}
		if err := s.SetChecked("role", "visitor"); err != nil {
			t.Fatal(err)
		}
	}))
	if first.Value == next.Value {
		t.Fatal("expired ID reused")
	}
}

func TestDurableStoreFailurePoisonsManager(t *testing.T) {
	path := durablePath(t)
	if err := ProvisionDisk(path, Options{}); err != nil {
		t.Fatal(err)
	}
	m := openDurable(t, path, Options{})
	first := cookieFrom(t, request(m, "example.test", nil, func(s *Session) { s.Set("user", "river") }))
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	w := request(m, "example.test", first, func(s *Session) {
		if err := s.LogoutChecked(); err == nil {
			t.Fatal("unsafe snapshot replacement reported success")
		}
		if got := s.Get("user"); got != "" {
			t.Fatalf("poisoned handle exposed %q", got)
		}
	})
	if w.Code != http.StatusServiceUnavailable || len(w.Result().Cookies()) != 0 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("failed logout returned %d and %v", w.Code, w.Header())
	}
	if w := request(m, "example.test", first, func(*Session) { t.Error("poisoned manager dispatched a request") }); w.Code != 503 {
		t.Fatalf("poisoned status %d", w.Code)
	}
}

func TestDurableRejectsUnsafeStore(t *testing.T) {
	path := durablePath(t)
	if m, err := OpenDisk(path, Options{}); err == nil {
		m.Close()
		t.Fatal("absent file auto-provisioned")
	}
	if err := ProvisionDisk(path, Options{}); err != nil {
		t.Fatal(err)
	}
	if m, err := OpenDisk(path, Options{TTL: time.Minute}); err == nil {
		m.Close()
		t.Fatal("policy mismatch accepted")
	}
	db, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Link(path, path+".backup"); err != nil {
		t.Fatal(err)
	}
	if m, err := OpenDisk(path, Options{}); err == nil {
		m.Close()
		t.Fatal("hard linked database accepted")
	}
	if err := os.Remove(path + ".backup"); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+".hidden"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path+".hidden", path); err != nil {
		t.Fatal(err)
	}
	if m, err := OpenDisk(path, Options{}); err == nil {
		m.Close()
		t.Fatal("symlink database accepted")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(db, []byte(" invalid suffix")...), 0600); err != nil {
		t.Fatal(err)
	}
	if m, err := OpenDisk(path, Options{}); err == nil || !strings.Contains(err.Error(), "trailing") {
		if m != nil {
			m.Close()
		}
		t.Fatalf("malformed file error: %v", err)
	}
}

func TestDurableStaleHandleCannotOverwriteOrClearRotatedCookie(t *testing.T) {
	path := durablePath(t)
	if err := ProvisionDisk(path, Options{}); err != nil {
		t.Fatal(err)
	}
	m := openDurable(t, path, Options{})
	first := cookieFrom(t, request(m, "example.test", nil, func(s *Session) { s.Set("role", "member") }))
	var rotated *http.Cookie
	stale := request(m, "example.test", first, func(stale *Session) {
		rotated = cookieFrom(t, request(m, "example.test", first, func(current *Session) {
			if err := current.Rotate(); err != nil {
				t.Fatal(err)
			}
		}))
		if err := stale.SetChecked("role", "other"); err == nil {
			t.Fatal("stale handle changed the session")
		}
		if err := stale.LogoutChecked(); err == nil {
			t.Fatal("stale handle cleared the newer cookie")
		}
	})
	if len(stale.Result().Cookies()) != 0 || stale.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("stale response emitted unexpected headers %v", stale.Header())
	}
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	m = openDurable(t, path, Options{})
	request(m, "example.test", rotated, func(s *Session) {
		if s.Get("role") != "member" {
			t.Fatal("stale request changed durable data")
		}
	})
}
