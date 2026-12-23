//go:build alela

package routes

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"time"
)

const (
	pulsCookie      = "__Host-puls_session"
	pulsSessionTTL  = 8 * time.Hour
	maxPulsSessions = 1024
)

var errPulsUnauthorized = errors.New("Bitte melde dich erneut an.")

type pulsSession struct {
	key       [32]byte
	workspace string
	expires   time.Time
	done      chan struct{}
	streams   int
}

func pulsCredentials(r *http.Request) (string, bool) {
	if headers := r.Header.Values("Authorization"); len(headers) != 0 {
		if len(headers) != 1 {
			return "", false
		}
		scheme, token, _ := strings.Cut(headers[0], " ")
		return token, strings.EqualFold(scheme, "Bearer") && token != ""
	}
	cookies := r.CookiesNamed(pulsCookie)
	if len(cookies) != 1 {
		return "", false
	}
	return cookies[0].Value, true
}

func pulsTokenKey(token string) ([32]byte, bool) {
	if len(token) != base64.RawURLEncoding.EncodedLen(32) {
		return [32]byte{}, false
	}
	bytes, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(bytes) != 32 {
		return [32]byte{}, false
	}
	return sha256.Sum256(bytes), true
}

func (s *pulsStore) authenticate(r *http.Request) *pulsSession {
	token, present := pulsCredentials(r)
	if !present {
		return nil
	}
	key, ok := pulsTokenKey(token)
	if !ok {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	session := s.sessions[key]
	if !s.validLocked(session) {
		return nil
	}
	return session
}

func (s *pulsStore) validLocked(session *pulsSession) bool {
	if session == nil || s.sessions[session.key] != session {
		return false
	}
	if !s.now().Before(session.expires) {
		s.revokeLocked(session)
		return false
	}
	return true
}

func (s *pulsStore) revokeLocked(session *pulsSession) {
	if s.sessions[session.key] == session {
		delete(s.sessions, session.key)
		close(session.done)
	}
}

func (s *pulsStore) logout(r *http.Request) {
	if session := s.authenticate(r); session != nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.revokeLocked(session)
	}
}

func (s *pulsStore) login(r *http.Request, workspace string) (string, time.Time, error) {
	prior := s.authenticate(r)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.workspaces[workspace] == nil {
		return "", time.Time{}, errors.New("Unbekannter Arbeitsbereich.")
	}
	for _, session := range s.sessions {
		s.validLocked(session)
	}
	if len(s.sessions) >= maxPulsSessions && !s.validLocked(prior) {
		return "", time.Time{}, errors.New("Zu viele aktive Sitzungen. Bitte versuche es später erneut.")
	}
	var raw [32]byte
	var key [32]byte
	for {
		if _, err := rand.Read(raw[:]); err != nil {
			return "", time.Time{}, errors.New("Die Anmeldung ist gerade nicht verfügbar.")
		}
		key = sha256.Sum256(raw[:])
		if s.sessions[key] == nil {
			break
		}
	}
	if prior != nil {
		s.revokeLocked(prior)
	}
	expires := s.now().Add(pulsSessionTTL)
	s.sessions[key] = &pulsSession{key: key, workspace: workspace, expires: expires, done: make(chan struct{})}
	return base64.RawURLEncoding.EncodeToString(raw[:]), expires, nil
}

func setPulsCookie(w http.ResponseWriter, token string, expires time.Time, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: pulsCookie, Value: token, Path: "/", MaxAge: maxAge, Expires: expires.UTC(),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
}
