package live

import (
	"bufio"
	"bytes"
	"io"
	"strconv"
	"strings"
	"time"
)

// Event is a dispatched SSE data message. ID persists across consecutive
// messages until replaced by an id field, including an explicit empty ID.
type Event struct{ ID, Type, Data string }

// EventReader reads an event stream, including comments, CR/LF boundaries,
// multiline data, Last-Event-ID and server-provided reconnect intervals.
type EventReader struct {
	lines *bufio.Scanner
	first bool
	id    string
	retry time.Duration
}

// NewEventReader parses a UTF-8 event stream. Messages are limited to 1 MiB.
func NewEventReader(src io.Reader) *EventReader {
	s := bufio.NewScanner(src)
	s.Buffer(make([]byte, 4096), 1<<20)
	s.Split(eventLine)
	return &EventReader{lines: s, first: true, retry: 3 * time.Second}
}

func eventLine(b []byte, eof bool) (int, []byte, error) {
	if i := bytes.IndexAny(b, "\r\n"); i >= 0 {
		n := i + 1
		if b[i] == '\r' {
			if n == len(b) && !eof {
				return 0, nil, nil
			}
			if n < len(b) && b[n] == '\n' {
				n++
			}
		}
		return n, b[:i], nil
	}
	if eof && len(b) > 0 {
		return len(b), b, nil
	}
	return 0, nil, nil
}

// Retry reports the most recently announced reconnection delay.
func (r *EventReader) Retry() time.Duration { return r.retry }

// Next skips heartbeats and returns a complete event. An incomplete final
// message is discarded at EOF. Cancel the request context to interrupt a read.
func (r *EventReader) Next() (Event, error) {
	var data strings.Builder
	typ := ""
	for r.lines.Scan() {
		line := strings.ToValidUTF8(r.lines.Text(), "\uFFFD")
		if r.first {
			line = strings.TrimPrefix(line, "\uFEFF")
			r.first = false
		}
		if line == "" {
			if data.Len() == 0 {
				typ = ""
				continue
			}
			if typ == "" {
				typ = "message"
			}
			return Event{r.id, typ, strings.TrimSuffix(data.String(), "\n")}, nil
		}
		k, v, _ := strings.Cut(line, ":")
		v = strings.TrimPrefix(v, " ")
		switch k {
		case "id":
			if !strings.ContainsRune(v, 0) {
				r.id = v
			}
		case "event":
			typ = v
		case "data":
			if data.Len()+len(v)+1 > 1<<20 {
				return Event{}, bufio.ErrTooLong
			}
			data.WriteString(v)
			data.WriteByte('\n')
		case "retry":
			if ms, e := strconv.ParseUint(v, 10, 43); e == nil {
				r.retry = time.Duration(ms) * time.Millisecond
			}
		}
	}
	if err := r.lines.Err(); err != nil {
		return Event{}, err
	}
	return Event{}, io.EOF
}
