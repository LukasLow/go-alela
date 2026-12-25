//go:build alela

package routes

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/LukasLow/go-alela/pkg/live"
)

const pulsHeartbeat = 15 * time.Second

func (s *pulsStore) streamSession(w http.ResponseWriter, r *http.Request) *pulsSession {
	if values := r.URL.Query(); values.Has("token") || values.Has("access_token") {
		pulsError(w, http.StatusBadRequest, "Sende Sitzungstokens ausschließlich im Header.")
		return nil
	}
	session := s.authenticate(r)
	switch err := s.subscribe(session); {
	case errors.Is(err, errPulsUnauthorized):
		pulsError(w, http.StatusUnauthorized, err.Error())
		return nil
	case err != nil:
		pulsError(w, http.StatusTooManyRequests, err.Error())
		return nil
	default:
		return session
	}
}

func (s *pulsStore) events(w http.ResponseWriter, r *http.Request) {
	session := s.streamSession(w, r)
	if session == nil {
		return
	}
	defer s.unsubscribe(session)
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	heartbeat := time.NewTicker(pulsHeartbeat)
	defer heartbeat.Stop()
	expiry := time.NewTimer(session.expires.Sub(s.now()))
	defer expiry.Stop()
	var sent uint64
	for {
		snapshot, change, ok := s.snapshot(session)
		if !ok {
			return
		}
		if snapshot.Revision != sent {
			data, err := json.Marshal(snapshot)
			if err != nil || live.WriteEvent(w, strconv.FormatUint(snapshot.Revision, 10), "snapshot", data) != nil {
				return
			}
			sent = snapshot.Revision
		}
		select {
		case <-live.ServerStopping(r.Context()):
			return
		case <-r.Context().Done():
			return
		case <-session.done:
			return
		case <-expiry.C:
			return
		case <-change:
		case <-heartbeat.C:
			if live.Heartbeat(w) != nil {
				return
			}
		}
	}
}

func (s *pulsStore) websocket(w http.ResponseWriter, r *http.Request) {
	session := s.streamSession(w, r)
	if session == nil {
		return
	}
	defer s.unsubscribe(session)
	conn, err := live.Upgrade(w, r)
	if err != nil {
		return
	}
	defer conn.Close()
	refresh := make(chan struct{}, 1)
	readerDone := make(chan struct{})
	go readPulsRefresh(conn, refresh, readerDone)

	heartbeat := time.NewTicker(pulsHeartbeat)
	defer heartbeat.Stop()
	expiry := time.NewTimer(session.expires.Sub(s.now()))
	defer expiry.Stop()
	var sent uint64
	repeat := false
	for {
		snapshot, change, ok := s.snapshot(session)
		if !ok {
			return
		}
		if repeat || snapshot.Revision != sent {
			data, err := json.Marshal(snapshot)
			if err != nil || conn.Write(data) != nil {
				return
			}
			sent, repeat = snapshot.Revision, false
		}
		select {
		case <-live.ServerStopping(r.Context()):
			return
		case <-r.Context().Done():
			return
		case <-session.done:
			return
		case <-expiry.C:
			return
		case <-readerDone:
			return
		case <-change:
		case <-heartbeat.C:
			if conn.Ping() != nil {
				return
			}
		case <-refresh:
			repeat = true
		}
	}
}

func readPulsRefresh(conn *live.Conn, refresh chan<- struct{}, done chan<- struct{}) {
	defer close(done)
	defer conn.Close()
	var last time.Time
	for {
		data, err := conn.Read()
		if err != nil || len(data) > 64 || time.Since(last) < 300*time.Millisecond {
			return
		}
		var message struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(data, &message) != nil || message.Type != "refresh" {
			return
		}
		last = time.Now()
		select {
		case refresh <- struct{}{}:
		default:
		}
	}
}
