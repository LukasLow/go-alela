package web

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/LukasLow/go-alela/pkg/live"
)

func TestLiveShutdown(t *testing.T) {
	if os.Getenv("ALELA_TEST_SHUTDOWN") == "1" {
		os.Args = []string{"fixture"}
		Handler = func() http.Handler {
			mux := http.NewServeMux()
			mux.Handle("/events", live.New(map[string]string{"version": "ready"}))
			mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
				c, err := live.Upgrade(w, r)
				if err != nil {
					return
				}
				defer c.Close()
				_, _ = c.Read()
			})
			return mux
		}
		if err := Run(Options{Name: "shutdown"}); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Run("managed-pipe", func(t *testing.T) { checkShutdown(t, true) })
	if runtime.GOOS != "windows" {
		t.Run("interrupt", func(t *testing.T) { checkShutdown(t, false) })
	}
}

func checkShutdown(t *testing.T, pipe bool) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLiveShutdown$")
	cmd.Env = append(cmd.Environ(), "ALELA_TEST_SHUTDOWN=1", "ALELA_ADDR=127.0.0.1:0", "ALELA_MANAGED_STDIN=0")
	if pipe {
		cmd.Env = append(cmd.Env, "ALELA_MANAGED_STDIN=1")
	}
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cancel()
		if cmd.ProcessState == nil {
			cmd.Wait()
		}
	}()
	line, err := bufio.NewReader(stderr).ReadString('\n')
	_, addr, found := strings.Cut(strings.TrimSpace(line), "http://")
	if err != nil || !found {
		t.Fatalf("startup %q, %v", line, err)
	}
	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get("http://" + addr + "/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	events := bufio.NewReader(resp.Body)
	for {
		line, err := events.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(line, "ready") {
			break
		}
	}
	ws, err := net.DialTimeout("tcp", addr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	ws.SetDeadline(time.Now().Add(8 * time.Second))
	fmt.Fprintf(ws, "GET /ws HTTP/1.1\r\nHost: %s\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n\r\n", addr)
	in := bufio.NewReader(ws)
	reply, err := http.ReadResponse(in, nil)
	if err != nil || reply.StatusCode != 101 {
		t.Fatalf("upgrade %v %v", reply, err)
	}
	if pipe {
		err = input.Close()
	} else {
		err = cmd.Process.Signal(os.Interrupt)
	}
	if err != nil {
		t.Fatal(err)
	}
	var frame [4]byte
	if _, err := io.ReadFull(in, frame[:]); err != nil || !bytes.Equal(frame[:], []byte{0x88, 2, 3, 232}) {
		t.Fatalf("expected WebSocket close 1000, got %x %v", frame, err)
	}
	if _, err = ws.Write([]byte{0x88, 0x82, 1, 2, 3, 4, 2, 234}); err != nil {
		t.Fatal(err)
	}
	if _, err = io.Copy(io.Discard, events); err != nil {
		t.Fatalf("SSE did not drain: %v", err)
	}
	if err = cmd.Wait(); err != nil {
		t.Fatal(err)
	}
}

func TestShutdownFinishesActivePost(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	done := make(chan error, 1)
	go func() {
		done <- serve(ctx, listener, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			stop()
			select {
			case <-r.Context().Done():
				http.Error(w, "request canceled", 503)
			case <-time.After(100 * time.Millisecond):
				w.WriteHeader(204)
			}
		}))
	}()
	client := http.Client{Timeout: 8 * time.Second}
	response, err := client.Post("http://"+listener.Addr().String()+"/", "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 204 {
		t.Fatalf("in-flight POST returned %s during drain", response.Status)
	}
}
