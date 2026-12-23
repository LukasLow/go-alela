// Package session provides bounded HTTP sessions.
package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const idBytes = 32

// Options configures one session namespace. Zero limits select the defaults.
type Options struct {
	// CookieName defaults to alela_session or __Host-alela_session when Secure is true.
	CookieName string
	// TTL is the fixed lifetime of an ID. It defaults to 12 hours.
	TTL time.Duration
	// Secure marks the host-only cookie HTTPS-only. Enable it behind TLS proxies too.
	Secure bool
	// SameSite defaults to Lax. None requires Secure.
	SameSite http.SameSite
	// MaxSessions defaults to 1024 and is shared by all hosts using the manager.
	MaxSessions int
	// MaxValues defaults to 16 distinct keys per session.
	MaxValues int
	// MaxKeyBytes and MaxValueBytes default to 128 and 1024, respectively.
	MaxKeyBytes, MaxValueBytes int
}

type sessionKey struct{ host, id string }

type record struct {
	until  time.Time
	values map[string]string
}

// Manager owns sessions for one middleware configuration. Its zero value is
// uninitialized. Create one with New and share it across requests.
type Manager struct {
	mu        sync.Mutex
	options   Options
	state     map[sessionKey]record
	now       func() time.Time
	nextSweep time.Time
	disk      *diskStore
	fault     error
}

// Session represents the session associated with a request. Call methods that
// write cookies before sending headers and while the request handler is active.
type Session struct {
	manager *Manager
	writer  http.ResponseWriter
	key     sessionKey
}

type contextKey struct{}

// New constructs a Manager with validated cookie settings and storage limits.
func New(options Options) (*Manager, error) {
	if options.CookieName == "" {
		options.CookieName = "alela_session"
		if options.Secure {
			options.CookieName = "__Host-alela_session"
		}
	}
	if options.TTL == 0 {
		options.TTL = 12 * time.Hour
	}
	if options.SameSite == 0 || options.SameSite == http.SameSiteDefaultMode {
		options.SameSite = http.SameSiteLaxMode
	}
	if options.MaxSessions == 0 {
		options.MaxSessions = 1024
	}
	if options.MaxValues == 0 {
		options.MaxValues = 16
	}
	if options.MaxKeyBytes == 0 {
		options.MaxKeyBytes = 128
	}
	if options.MaxValueBytes == 0 {
		options.MaxValueBytes = 1024
	}
	if options.TTL < 0 || options.MaxSessions < 0 || options.MaxValues < 0 ||
		options.MaxKeyBytes < 0 || options.MaxValueBytes < 0 {
		return nil, errors.New("session: TTL and capacity limits must be positive")
	}
	switch options.SameSite {
	case http.SameSiteLaxMode, http.SameSiteStrictMode:
	case http.SameSiteNoneMode:
		if !options.Secure {
			return nil, errors.New("session: SameSite=None requires Secure")
		}
	default:
		return nil, errors.New("session: invalid SameSite mode")
	}
	lower := strings.ToLower(options.CookieName)
	if !options.Secure && (strings.HasPrefix(lower, "__host-") || strings.HasPrefix(lower, "__secure-")) {
		return nil, errors.New("session: cookie name prefix requires Secure")
	}
	if err := (&http.Cookie{Name: options.CookieName}).Valid(); err != nil {
		return nil, fmt.Errorf("session: cookie name: %w", err)
	}
	return &Manager{options: options, state: make(map[sessionKey]record), now: time.Now}, nil
}

// Middleware makes a request-scoped handle available through From. It creates
// server state and sends a cookie only when a handler first stores a value or
// explicitly rotates its ID.
func (m *Manager) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.CookiesNamed(m.options.CookieName)) > 1 {
			http.Error(w, "Ambiguous session cookie.", http.StatusBadRequest)
			return
		}
		key := sessionKey{host: canonicalHost(r.Host)}
		m.mu.Lock()
		failed := m.fault != nil
		if cookie, err := r.Cookie(m.options.CookieName); err == nil && key.host != "" &&
			len(cookie.Value) == base64.RawURLEncoding.EncodedLen(idBytes) {
			raw, err := base64.RawURLEncoding.Strict().DecodeString(cookie.Value)
			if err == nil {
				key.id = digestID(raw)
				if _, ok := m.lookup(key, m.now()); !ok {
					key.id = ""
				}
			}
		}
		m.mu.Unlock()
		if failed {
			unavailable(w)
			return
		}
		var durable *durableResponse
		if m.disk != nil {
			durable = &durableResponse{ResponseWriter: w, manager: m}
			w = durable
		}
		current := &Session{manager: m, writer: w, key: key}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, current)))
		if durable != nil && !durable.committed {
			durable.WriteHeader(http.StatusOK)
		}
	})
}

// From returns the session handle installed by Middleware.
func From(r *http.Request) (*Session, bool) {
	current, ok := r.Context().Value(contextKey{}).(*Session)
	return current, ok
}

// Get returns the stored value, or an empty string if the key is absent or the
// session has expired or been revoked.
func (s *Session) Get(key string) string {
	m := s.manager
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fault != nil {
		return ""
	}
	state, ok := m.lookup(s.key, m.now())
	if !ok {
		return ""
	}
	return state.values[key]
}

// Set stores a value. Use SetChecked when the caller must observe rejection.
func (s *Session) Set(key, value string) { _ = s.SetChecked(key, value) }

// SetChecked stores a value or returns an error when it cannot be committed.
func (s *Session) SetChecked(key, value string) error {
	m := s.manager
	if key == "" || len(key) > m.options.MaxKeyBytes || len(value) > m.options.MaxValueBytes ||
		m.disk != nil && (!utf8.ValidString(key) || !utf8.ValidString(value)) {
		return errors.New("session: invalid value or key")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fault != nil {
		return m.fault
	}
	now := m.now()
	state, ok := m.lookup(s.key, now)
	if !ok && s.key.id != "" {
		return errors.New("session: current ID is expired or revoked")
	}
	if _, exists := state.values[key]; !exists && len(state.values) >= m.options.MaxValues {
		return errors.New("session: value capacity reached")
	}
	if !ok || m.disk != nil {
		state.values = maps.Clone(state.values)
		if state.values == nil {
			state.values = make(map[string]string)
		}
	}
	// Avoid retaining arbitrarily large backing strings through substrings.
	state.values[strings.Clone(key)] = strings.Clone(value)
	if !ok {
		return s.issue(now, state, false)
	}
	if m.disk != nil {
		next := maps.Clone(m.state)
		next[s.key] = state
		return m.publish(next)
	}
	return nil
}

// Rotate issues a new ID with a fresh lifetime, preserves current values and
// revokes the previous ID. Applications should rotate before elevating privileges.
func (s *Session) Rotate() error {
	m := s.manager
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fault != nil {
		return m.fault
	}
	now := m.now()
	state, ok := m.lookup(s.key, now)
	if !ok && s.key.id != "" {
		return errors.New("session: current ID is expired or revoked")
	}
	return s.issue(now, state, ok)
}

// Logout revokes all values for the current ID and removes the browser cookie.
// Use LogoutChecked when the caller must observe a storage failure.
func (s *Session) Logout() { _ = s.LogoutChecked() }

// LogoutChecked revokes the current ID before removing the browser cookie.
func (s *Session) LogoutChecked() error {
	m := s.manager
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fault != nil {
		return m.fault
	}
	_, exists := m.lookup(s.key, m.now())
	if m.disk != nil && s.key.id != "" && !exists {
		return errors.New("session: current ID is expired or revoked")
	}
	if exists {
		next := m.state
		if m.disk != nil {
			next = maps.Clone(next)
		}
		delete(next, s.key)
		if err := m.publish(next); err != nil {
			return err
		}
	}
	s.key.id = ""
	s.sendCookie("", time.Unix(1, 0), -1)
	return nil
}

func (m *Manager) lookup(key sessionKey, now time.Time) (record, bool) {
	state, ok := m.state[key]
	if ok && !now.Before(state.until) {
		delete(m.state, key)
		return record{}, false
	}
	return state, ok
}

// issue runs under the manager lock. It commits before publishing the new cookie.
func (s *Session) issue(now time.Time, prior record, replacing bool) error {
	m := s.manager
	if s.key.host == "" || m.disk != nil && !utf8.ValidString(s.key.host) {
		return errors.New("session: request host is required")
	}
	if !now.Before(m.nextSweep) {
		for key, existing := range m.state {
			if !now.Before(existing.until) {
				delete(m.state, key)
			}
		}
		m.nextSweep = now.Add(min(m.options.TTL, time.Second))
	}
	if !replacing && len(m.state) >= m.options.MaxSessions {
		return errors.New("session: capacity reached")
	}
	var raw [idBytes]byte
	var next sessionKey
	for {
		if _, err := rand.Read(raw[:]); err != nil {
			return fmt.Errorf("session: ID generation: %w", err)
		}
		next = sessionKey{host: strings.Clone(s.key.host), id: digestID(raw[:])}
		if _, exists := m.state[next]; !exists {
			break
		}
	}
	if prior.values == nil {
		prior.values = make(map[string]string)
	}
	prior.until = now.Add(m.options.TTL)
	rows := m.state
	if m.disk != nil {
		rows = maps.Clone(rows)
	}
	delete(rows, s.key)
	rows[next] = prior
	if err := m.publish(rows); err != nil {
		return err
	}
	s.key = next
	seconds := int(min((m.options.TTL-1)/time.Second+1, 1<<31-1))
	s.sendCookie(base64.RawURLEncoding.EncodeToString(raw[:]), prior.until, seconds)
	return nil
}

func digestID(raw []byte) string {
	digest := sha256.Sum256(raw)
	return hex.EncodeToString(digest[:])
}

func (s *Session) sendCookie(value string, expiry time.Time, seconds int) {
	options := s.manager.options
	http.SetCookie(s.writer, &http.Cookie{
		Name: options.CookieName, Value: value, Path: "/",
		Expires: expiry.UTC(), MaxAge: seconds,
		HttpOnly: true, Secure: options.Secure, SameSite: options.SameSite,
	})
}

func canonicalHost(host string) string {
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	host = strings.TrimSuffix(strings.Trim(host, "[]"), ".")
	if len(host) > 253 {
		return ""
	}
	return strings.ToLower(host)
}
