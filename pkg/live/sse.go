package live

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

// WriteEvent emits and flushes one UTF-8 SSE message. An empty event name
// uses the browser's message event. Reconnects should send a fresh snapshot
// or replay events after Last-Event-ID. Serialize writes per connection.
func WriteEvent(w http.ResponseWriter, id, event string, data []byte) error {
	if !utf8.Valid(data) || !utf8.ValidString(id) || !utf8.ValidString(event) || strings.ContainsAny(id, "\x00\r\n") || strings.ContainsAny(event, "\x00\r\n") {
		return errors.New("invalid SSE event")
	}
	var b strings.Builder
	if id != "" {
		b.WriteString("id: " + id + "\n")
	}
	if event != "" {
		b.WriteString("event: " + event + "\n")
	}
	s := strings.ReplaceAll(strings.ReplaceAll(string(data), "\r\n", "\n"), "\r", "\n")
	for line := range strings.SplitSeq(s, "\n") {
		b.WriteString("data: " + line + "\n")
	}
	b.WriteByte('\n')
	return flushSSE(w, b.String())
}

// Heartbeat keeps an SSE connection alive without dispatching a DOM event.
func Heartbeat(w http.ResponseWriter) error { return flushSSE(w, ": keep-alive\n\n") }
func flushSSE(w http.ResponseWriter, packet string) error {
	h := w.Header()
	if h.Get("Content-Type") == "" {
		h.Set("Content-Type", "text/event-stream; charset=utf-8")
	}
	if h.Get("Cache-Control") == "" {
		h.Set("Cache-Control", "no-store")
	}
	if h.Get("X-Accel-Buffering") == "" {
		h.Set("X-Accel-Buffering", "no")
	}
	ctrl := http.NewResponseController(w)
	if ctrl.SetWriteDeadline(time.Now().Add(10*time.Second)) == nil {
		defer ctrl.SetWriteDeadline(time.Time{})
	}
	if _, err := io.WriteString(w, packet); err != nil {
		return err
	}
	return ctrl.Flush()
}
