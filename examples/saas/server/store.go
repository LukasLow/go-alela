//go:build alela

package routes

import (
	"errors"
	"slices"
	"strconv"
	"sync"
	"time"
)

const (
	maxPulsMonitors = 100
	pulsHistorySize = 24
)

type pulsMonitor struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	URL     string   `json:"url"`
	Status  string   `json:"status"`
	Latency int      `json:"latency"`
	Uptime  float64  `json:"uptime"`
	History []string `json:"history"`
}

type pulsSnapshot struct {
	Workspace string        `json:"workspace"`
	Revision  uint64        `json:"revision"`
	Monitors  []pulsMonitor `json:"monitors"`
}

type pulsWorkspace struct {
	id       string
	revision uint64
	nextID   int
	monitors []pulsMonitor
	changed  chan struct{}
	streams  int
}

type pulsStore struct {
	mu         sync.Mutex
	workspaces map[string]*pulsWorkspace
	sessions   map[[32]byte]*pulsSession
	streams    int
	stopTicker chan struct{}
	now        func() time.Time
}

var puls = newPulsStore()

func newPulsStore() *pulsStore {
	return &pulsStore{
		workspaces: map[string]*pulsWorkspace{
			"atelier": seedPuls("atelier", "atelier", []string{"Studio-Website", "Buchungsportal", "Kunden-API", "Asset-CDN", "Statusseite", "Newsletter"}),
			"nord":    seedPuls("nord", "nord", []string{"Nordlicht-Shop", "Zahlungsdienst", "Produkt-API", "Bilder-CDN", "Nordlicht-Status", "Versandportal"}),
		},
		sessions: make(map[[32]byte]*pulsSession),
		now:      time.Now,
	}
}

func seedPuls(id, subdomain string, names []string) *pulsWorkspace {
	w := &pulsWorkspace{id: id, revision: 1, nextID: 1, changed: make(chan struct{})}
	services := []string{"www", "portal", "api", "cdn", "status", "mail"}
	latencies := []int{124, 86, 0, 43, 61, 108}
	uptimes := []float64{99.98, 99.95, 98.42, 100, 100, 99.9}
	for i, name := range names {
		monitor := w.newMonitor(name, "https://"+services[i]+"."+subdomain+".example")
		monitor.Latency, monitor.Uptime = latencies[i], uptimes[i]
		if i == 2 {
			w.setStatus(&monitor, "down")
			monitor.History[len(monitor.History)-2] = "down"
		}
		if i == 1 || i == 5 {
			monitor.History[4+i] = "down"
		}
		w.monitors = append(w.monitors, monitor)
	}
	return w
}

func (w *pulsWorkspace) newMonitor(name, address string) pulsMonitor {
	id := w.id + "-" + strconv.Itoa(w.nextID)
	w.nextID++
	history := make([]string, pulsHistorySize)
	for i := range history {
		history[i] = "up"
	}
	return pulsMonitor{ID: id, Name: name, URL: address, Status: "up", Latency: 110, Uptime: 100, History: history}
}

func (w *pulsWorkspace) setStatus(monitor *pulsMonitor, status string) {
	monitor.Status = status
	switch status {
	case "up":
		if monitor.Latency == 0 {
			monitor.Latency = 100
		}
	default:
		monitor.Latency = 0
	}
	monitor.History[len(monitor.History)-1] = status
}

func (w *pulsWorkspace) notify() {
	w.revision++
	close(w.changed)
	w.changed = make(chan struct{})
}

func (w *pulsWorkspace) snapshot() pulsSnapshot {
	monitors := make([]pulsMonitor, len(w.monitors))
	for i, monitor := range w.monitors {
		monitor.History = slices.Clone(monitor.History)
		monitors[i] = monitor
	}
	return pulsSnapshot{Workspace: w.id, Revision: w.revision, Monitors: monitors}
}

func (s *pulsStore) snapshot(session *pulsSession) (pulsSnapshot, <-chan struct{}, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.validLocked(session) {
		return pulsSnapshot{}, nil, false
	}
	w := s.workspaces[session.workspace]
	return w.snapshot(), w.changed, true
}

func (s *pulsStore) simulate() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.streams == 0 {
		return
	}
	for _, workspace := range s.workspaces {
		if workspace.streams == 0 {
			continue
		}
		changed := false
		for i := range workspace.monitors {
			monitor := &workspace.monitors[i]
			if monitor.Status == "paused" {
				continue
			}
			copy(monitor.History, monitor.History[1:])
			monitor.History[len(monitor.History)-1] = monitor.Status
			if monitor.Status == "up" {
				nudge := int((workspace.revision+uint64(i)*13)%17) - 8
				monitor.Latency = max(20, min(160, monitor.Latency+nudge))
			}
			changed = true
		}
		if changed {
			workspace.notify()
		}
	}
}

func (s *pulsStore) subscribe(session *pulsSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.validLocked(session) {
		return errPulsUnauthorized
	}
	if session.streams >= 8 || s.streams >= 256 {
		return errors.New("Zu viele Live-Verbindungen.")
	}
	session.streams++
	s.streams++
	s.workspaces[session.workspace].streams++
	if s.stopTicker == nil {
		s.stopTicker = make(chan struct{})
		go s.runSimulation(s.stopTicker)
	}
	return nil
}

func (s *pulsStore) runSimulation(stop <-chan struct{}) {
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			s.simulate()
		}
	}
}

func (s *pulsStore) unsubscribe(session *pulsSession) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session.streams--
	s.streams--
	s.workspaces[session.workspace].streams--
	if s.streams == 0 {
		close(s.stopTicker)
		s.stopTicker = nil
	}
}
