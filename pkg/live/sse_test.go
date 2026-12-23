package live

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestEventFraming(t *testing.T) {
	w := httptest.NewRecorder()
	if err := WriteEvent(w, "7", "snapshot", []byte("a\r\nb\rc\n")); err != nil {
		t.Fatal(err)
	}
	if !w.Flushed || w.Body.String() != "id: 7\nevent: snapshot\ndata: a\ndata: b\ndata: c\ndata: \n\n" {
		t.Fatal(w.Body.String())
	}
	if err := Heartbeat(w); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"a\nb", "x\r", "x\x00", string([]byte{255})} {
		if WriteEvent(w, bad, "", nil) == nil || WriteEvent(w, "", bad, nil) == nil {
			t.Fatal("invalid SSE metadata")
		}
	}
}
func TestEventDecoder(t *testing.T) {
	r := NewEventReader(strings.NewReader("\uFEFF: comment\rretry: 500\rid: 4\r\nevent: snapshot\ndata: a\r\ndata: b\r\rdata:\n\nid:\ndata: c\n\ndata: unfinished"))
	for _, want := range []Event{{"4", "snapshot", "a\nb"}, {"4", "message", ""}, {"", "message", "c"}} {
		got, err := r.Next()
		if err != nil || got != want {
			t.Fatal(got, err)
		}
	}
	if _, err := r.Next(); err != io.EOF || r.Retry() != 500*time.Millisecond {
		t.Fatal(err, r.Retry())
	}
}
