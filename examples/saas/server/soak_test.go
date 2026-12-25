//go:build alela

package routes

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestPulsSoak is opt-in. Use a private store and a loopback listener so
// exercising authentication and mutations cannot touch an existing instance.
func TestPulsSoak(t *testing.T) {
	if os.Getenv("ALELA_SOAK") != "1" {
		t.Skip("set ALELA_SOAK=1 for the one-minute Puls test")
	}
	store := newPulsStore()
	h := testPulsRouter(store)
	server := httptest.NewServer(h)
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	tokens := map[string]string{}
	for _, name := range []string{"atelier", "nord"} {
		tokens[name] = testPulsAppLogin(t, h, name)
	}
	request := func(method, path, name, body string) *http.Request {
		req, err := http.NewRequestWithContext(ctx, method, server.URL+"/api/v1/"+path, strings.NewReader(body))
		if err != nil {
			panic(err)
		}
		req.Header.Set("Authorization", "Bearer "+tokens[name])
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		return req
	}
	stream, err := server.Client().Do(request("GET", "events", "atelier", ""))
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Body.Close()
	if stream.StatusCode != 200 {
		t.Fatal(stream.Status)
	}
	reader := bufio.NewReader(stream.Body)
	initial := readPulsEvent(t, reader)
	if initial.Workspace != "atelier" || len(initial.Monitors) != 6 {
		t.Fatal("wrong initial stream")
	}
	var reads, writes, events atomic.Int64
	eventDone := make(chan error, 1)
	go func() {
		last := initial.Revision
		sc := bufio.NewScanner(reader)
		for sc.Scan() {
			data, ok := strings.CutPrefix(sc.Text(), "data: ")
			if !ok {
				continue
			}
			var s pulsSnapshot
			if json.Unmarshal([]byte(data), &s) != nil || s.Workspace != "atelier" || s.Revision <= last {
				eventDone <- fmt.Errorf("unexpected live snapshot after %d", last)
				return
			}
			last = s.Revision
			events.Add(1)
		}
		eventDone <- sc.Err()
	}()
	client := http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: 16}}
	defer client.CloseIdleConnections()
	var wg sync.WaitGroup
	end := time.Now().Add(time.Minute)
	for i := range 8 {
		wg.Go(func() {
			workspace := []string{"atelier", "nord"}[i%2]
			var previous uint64
			for time.Now().Before(end) && ctx.Err() == nil {
				res, err := client.Do(request("GET", "monitors", workspace, ""))
				if err != nil {
					t.Error(err)
					return
				}
				var s pulsSnapshot
				err = json.NewDecoder(res.Body).Decode(&s)
				res.Body.Close()
				if err != nil || res.StatusCode != 200 || res.Header.Get("Content-Security-Policy") == "" || s.Workspace != workspace || s.Revision < previous || len(s.Monitors) != 6 {
					t.Errorf("invalid %s response: %s %v", workspace, res.Status, err)
					return
				}
				previous = s.Revision
				reads.Add(1)
			}
		})
	}
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	for now := range tick.C {
		if !now.Before(end) {
			break
		}
		status := []string{"paused", "up"}[writes.Load()%2]
		res, err := client.Do(request("PATCH", "monitors/"+initial.Monitors[0].ID, "atelier", fmt.Sprintf(`{"status":%q}`, status)))
		if err != nil {
			t.Error(err)
			break
		}
		var m pulsMonitor
		err = json.NewDecoder(res.Body).Decode(&m)
		res.Body.Close()
		if res.StatusCode != 200 || err != nil || m.Status != status {
			t.Errorf("mutation: %s %v", res.Status, err)
			break
		}
		if writes.Add(1)%20 == 0 {
			var stats runtime.MemStats
			runtime.ReadMemStats(&stats)
			t.Logf("reads=%d writes=%d events=%d heap_bytes=%d goroutines=%d", reads.Load(), writes.Load(), events.Load(), stats.HeapAlloc, runtime.NumGoroutine())
		}
	}
	wg.Wait()
	for name := range tokens {
		res, err := client.Do(request("DELETE", "session", name, ""))
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, res.Body)
		res.Body.Close()
		if res.StatusCode != 204 {
			t.Fatal(res.Status)
		}
		if got := testPulsCall(h, "GET", "/api/v1/monitors", "", tokens[name], nil); got.Code != 401 {
			t.Fatal("session survived logout")
		}
	}
	select {
	case err := <-eventDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("SSE did not close on logout")
	}
	if reads.Load() == 0 || writes.Load() == 0 || events.Load() == 0 {
		t.Fatal("missing workload")
	}
	t.Logf("reads=%d writes=%d live updates=%d", reads.Load(), writes.Load(), events.Load())
}
