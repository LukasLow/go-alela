package benchmarks

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/LukasLow/go-alela/pkg/routes"
	"github.com/LukasLow/go-alela/pkg/security"
)

// Observe writes made by the installed net/http implementation. A net.Conn
// write need not be a TCP packet, TLS record or system call.
type measuredConn struct {
	net.Conn
	mu     sync.Mutex
	writes []int
}

func (c *measuredConn) Write(data []byte) (int, error) {
	c.mu.Lock()
	c.writes = append(c.writes, len(data))
	c.mu.Unlock()
	return c.Conn.Write(data)
}

type oneConnection struct {
	net.Conn
	once   sync.Once
	closed chan struct{}
}

func (l *oneConnection) Accept() (net.Conn, error) {
	var c net.Conn
	l.once.Do(func() { c = l.Conn })
	if c != nil {
		return c, nil
	}
	<-l.closed
	return nil, net.ErrClosed
}

func (l *oneConnection) Close() error   { close(l.closed); return nil }
func (l *oneConnection) Addr() net.Addr { return l.LocalAddr() }

func TestHTTP1Writes(t *testing.T) {
	h, err := routes.New([]routes.Site{{ID: "www", Hosts: []string{"*"}, Static: routes.EmbeddedStatic(public, "ssr/go/static")}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	css, err := public.ReadFile("ssr/go/static/theme.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"static", "small", "html", "html-with-length"} {
		t.Run(name, func(t *testing.T) {
			handler := h
			size := len(css)
			if name != "static" {
				size = 5598
				if name == "small" {
					size = 1024
				}
				payload := make([]byte, size)
				handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					if name == "html-with-length" {
						w.Header().Set("Content-Length", fmt.Sprint(len(payload)))
					}
					_, _ = w.Write(payload)
				})
			}
			client, server := net.Pipe()
			defer client.Close()
			defer server.Close()
			if err := client.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
				t.Fatal(err)
			}
			measured := &measuredConn{Conn: server}
			listener := &oneConnection{Conn: measured, closed: make(chan struct{})}
			srv := &http.Server{Handler: security.Wrap(handler, security.Options{})}
			done := make(chan error, 1)
			go func() { done <- srv.Serve(listener) }()
			defer func() {
				_ = client.Close()
				_ = srv.Close()
				if err := <-done; err != http.ErrServerClosed {
					t.Errorf("server: %v", err)
				}
			}()
			if _, err := io.WriteString(client, "GET /static/theme.css HTTP/1.1\r\nHost: example.test\r\n\r\n"); err != nil {
				t.Fatal(err)
			}
			resp, err := http.ReadResponse(bufio.NewReader(client), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			n, err := io.Copy(io.Discard, resp.Body)
			if err != nil || n != int64(size) || resp.StatusCode != 200 {
				t.Fatalf("status %d size %d: %v", resp.StatusCode, n, err)
			}
			measured.mu.Lock()
			defer measured.mu.Unlock()
			t.Logf("body=%d encoding=%v conn.Write sizes=%v", n, resp.TransferEncoding, measured.writes)
		})
	}
}
