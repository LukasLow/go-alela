// Package live provides server-owned text signals and SSE subscriptions.
// A Store is shared by its subscribers. Create a separate Store for each privacy boundary.
package live

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/LukasLow/go-alela/pkg/internal/shutdown"
)

// Store coalesces updates for slow readers without blocking writers.
type Store struct {
	mu      sync.Mutex
	values  map[string]string
	version uint64
	changed chan struct{}
}

// New copies initial values. Keys identify text slots in the browser.
func New(initial map[string]string) *Store {
	s := &Store{values: make(map[string]string), changed: make(chan struct{})}
	for k, v := range initial {
		s.values[k] = v
	}
	return s
}

// Get reads a slot. Missing slots return the empty string.
func (s *Store) Get(key string) string { s.mu.Lock(); defer s.mu.Unlock(); return s.values[key] }

// Set replaces a slot and wakes subscribers when it changed.
func (s *Store) Set(key, value string) { s.Update(key, func(string) string { return value }) }

// Update transforms one slot atomically. The callback must not re-enter the store.
func (s *Store) Update(key string, f func(string) string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	prev, ok := s.values[key]
	next := f(prev)
	if !ok || prev != next {
		s.values[key] = next
		s.version++
		close(s.changed)
		s.changed = make(chan struct{})
	}
	return next
}

func (s *Store) delta(seen map[string]string) (map[string]string, uint64, <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]string{}
	for k, v := range s.values {
		if old, ok := seen[k]; !ok || v != old {
			out[k] = v
			seen[k] = v
		}
	}
	return out, s.version, s.changed
}

// ServeHTTP streams the current snapshot followed by coalesced field changes.
func (s *Store) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.Header().Set("Allow", "GET")
		http.Error(w, "GET required", 405)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	seen := map[string]string{}

	for {
		patch, id, changed := s.delta(seen)
		data, _ := json.Marshal(patch)
		if err := WriteEvent(w, strconv.FormatUint(id, 10), "", data); err != nil {
			return
		}
		if wait(r.Context(), changed) != nil {
			return
		}
	}
}

// ServerStopping closes when web.Run begins shutdown. Custom SSE handlers
// should select on both this channel and the request context. The channel
// is nil when an application supplies its own server.
func ServerStopping(ctx context.Context) <-chan struct{} { return shutdown.Stopping(ctx) }

func wait(ctx context.Context, changed <-chan struct{}) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-ServerStopping(ctx):
		return context.Canceled
	case <-changed:
	case <-time.After(20 * time.Second):
	}
	return nil
}
