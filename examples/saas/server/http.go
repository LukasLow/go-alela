//go:build alela

package routes

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

func pulsJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Cache-Control", "private, no-store")
	if body != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
	}
	w.WriteHeader(status)
	if body != nil {
		_ = json.NewEncoder(w).Encode(body)
	}
}

func pulsError(w http.ResponseWriter, status int, message string) {
	pulsJSON(w, status, struct {
		Error string `json:"error"`
	}{message})
}

func readPulsJSON(w http.ResponseWriter, r *http.Request, payload any) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" || len(r.Header.Values("Content-Type")) != 1 {
		pulsError(w, http.StatusUnsupportedMediaType, "Sende JSON mit dem Typ application/json.")
		return false
	}
	const limit = 4096
	if r.ContentLength > limit {
		pulsError(w, http.StatusRequestEntityTooLarge, "Die Anfrage ist zu groß.")
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(payload)
	if err == nil {
		if trailing := decoder.Decode(new(any)); trailing != io.EOF {
			err = trailing
			if err == nil {
				err = errors.New("trailing data")
			}
		}
	}
	if err != nil {
		var overflow *http.MaxBytesError
		if errors.As(err, &overflow) {
			pulsError(w, http.StatusRequestEntityTooLarge, "Die Anfrage ist zu groß.")
		} else {
			pulsError(w, http.StatusBadRequest, "Das JSON konnte nicht gelesen werden.")
		}
		return false
	}
	return true
}

func (s *pulsStore) postSession(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Workspace string `json:"workspace"`
	}
	if !readPulsJSON(w, r, &payload) {
		return
	}
	if payload.Workspace != "atelier" && payload.Workspace != "nord" {
		pulsError(w, http.StatusUnprocessableEntity, "Wähle einen gültigen Arbeitsbereich.")
		return
	}
	token, expires, err := s.login(r, payload.Workspace)
	if err != nil {
		pulsError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	clients := r.Header.Values("X-Puls-Client")
	forApp := len(clients) == 1 && clients[0] == "app"
	if !forApp {
		setPulsCookie(w, token, expires, int(pulsSessionTTL/time.Second))
		token = ""
	}
	pulsJSON(w, http.StatusOK, struct {
		Workspace string `json:"workspace"`
		Token     string `json:"token,omitempty"`
	}{payload.Workspace, token})
}

func (s *pulsStore) deleteSession(w http.ResponseWriter, r *http.Request) {
	s.logout(r)
	if len(r.Header.Values("Authorization")) == 0 {
		setPulsCookie(w, "", time.Unix(1, 0), -1)
	}
	pulsJSON(w, http.StatusNoContent, nil)
}

func (s *pulsStore) getMonitors(w http.ResponseWriter, r *http.Request) {
	snapshot, _, ok := s.snapshot(s.authenticate(r))
	if !ok {
		pulsError(w, http.StatusUnauthorized, errPulsUnauthorized.Error())
		return
	}
	pulsJSON(w, http.StatusOK, snapshot)
}

func monitorInput(name, address string) (string, string, bool) {
	name, address = strings.TrimSpace(name), strings.TrimSpace(address)
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 80 ||
		len(address) > 512 || strings.ContainsFunc(name, unicode.IsControl) ||
		strings.ContainsFunc(address, unicode.IsControl) || strings.Contains(address, "\\") {
		return "", "", false
	}
	parsed, err := url.Parse(address)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil || parsed.Opaque != "" ||
		(parsed.Scheme != "https" && parsed.Scheme != "http") {
		return "", "", false
	}
	return name, parsed.String(), true
}

func (s *pulsStore) postMonitor(w http.ResponseWriter, r *http.Request) {
	session := s.authenticate(r)
	if session == nil {
		pulsError(w, http.StatusUnauthorized, errPulsUnauthorized.Error())
		return
	}
	var payload struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	}
	if !readPulsJSON(w, r, &payload) {
		return
	}
	name, address, ok := monitorInput(payload.Name, payload.URL)
	if !ok {
		pulsError(w, http.StatusUnprocessableEntity, "Gib einen Namen und eine gültige HTTP- oder HTTPS-Adresse ein.")
		return
	}
	monitor, status := s.createMonitor(session, name, address)
	switch status {
	case http.StatusUnauthorized:
		pulsError(w, status, errPulsUnauthorized.Error())
	case http.StatusConflict:
		pulsError(w, status, "Dieser Arbeitsbereich hat das Monitor-Limit erreicht.")
	default:
		pulsJSON(w, http.StatusCreated, monitor)
	}
}

func (s *pulsStore) createMonitor(session *pulsSession, name, address string) (pulsMonitor, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.validLocked(session) {
		return pulsMonitor{}, http.StatusUnauthorized
	}
	space := s.workspaces[session.workspace]
	if len(space.monitors) >= maxPulsMonitors {
		return pulsMonitor{}, http.StatusConflict
	}
	monitor := space.newMonitor(name, address)
	space.monitors = append(space.monitors, monitor)
	space.notify()
	return copyPulsMonitor(monitor), http.StatusCreated
}

func (s *pulsStore) patchMonitor(w http.ResponseWriter, r *http.Request) {
	session := s.authenticate(r)
	if session == nil {
		pulsError(w, http.StatusUnauthorized, errPulsUnauthorized.Error())
		return
	}
	var payload struct {
		Status string `json:"status"`
	}
	if !readPulsJSON(w, r, &payload) {
		return
	}
	if payload.Status != "up" && payload.Status != "down" && payload.Status != "paused" {
		pulsError(w, http.StatusUnprocessableEntity, "Ungültiger Monitor-Status.")
		return
	}
	s.respondMutation(w, session, r.PathValue("id"), payload.Status)
}

func (s *pulsStore) deleteMonitor(w http.ResponseWriter, r *http.Request) {
	s.respondMutation(w, s.authenticate(r), r.PathValue("id"), "")
}

func (s *pulsStore) respondMutation(w http.ResponseWriter, session *pulsSession, id, status string) {
	updated, result := s.changeMonitor(session, id, status)
	switch result {
	case http.StatusUnauthorized:
		pulsError(w, result, errPulsUnauthorized.Error())
	case http.StatusNotFound:
		pulsError(w, result, "Monitor nicht gefunden.")
	case http.StatusNoContent:
		pulsJSON(w, result, nil)
	default:
		pulsJSON(w, result, updated)
	}
}

func (s *pulsStore) changeMonitor(session *pulsSession, id, status string) (pulsMonitor, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.validLocked(session) {
		return pulsMonitor{}, http.StatusUnauthorized
	}
	space := s.workspaces[session.workspace]
	for i := range space.monitors {
		monitor := &space.monitors[i]
		if monitor.ID != id {
			continue
		}
		if status == "" {
			copy(space.monitors[i:], space.monitors[i+1:])
			space.monitors[len(space.monitors)-1] = pulsMonitor{}
			space.monitors = space.monitors[:len(space.monitors)-1]
			space.notify()
			return pulsMonitor{}, http.StatusNoContent
		}
		if monitor.Status != status {
			space.setStatus(monitor, status)
			space.notify()
		}
		return copyPulsMonitor(*monitor), http.StatusOK
	}
	return pulsMonitor{}, http.StatusNotFound
}

func copyPulsMonitor(monitor pulsMonitor) pulsMonitor {
	monitor.History = append([]string(nil), monitor.History...)
	return monitor
}

func (s *pulsStore) getSession(w http.ResponseWriter, r *http.Request) {
	workspace := ""
	if session := s.authenticate(r); session != nil {
		workspace = session.workspace
	}
	pulsJSON(w, http.StatusOK, struct {
		Workspace string `json:"workspace"`
	}{workspace})
}
