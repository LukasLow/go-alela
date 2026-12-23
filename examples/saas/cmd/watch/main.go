// Command watch demonstrates the same Puls API from a non-browser Go app.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/LukasLow/go-alela/pkg/live"
)

func main() {
	workspace := flag.String("workspace", "atelier", "atelier or nord")
	once := flag.Bool("once", false, "print one snapshot and exit")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := watch(ctx, *workspace, *once); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}
func watch(ctx context.Context, workspace string, once bool) error {
	const root = "http://127.0.0.1:8807/api/v1/"
	var token string
	call := func(ctx context.Context, method, path, body string) (*http.Response, error) {
		r, err := http.NewRequestWithContext(ctx, method, root+path, strings.NewReader(body))
		if err != nil {
			return nil, err
		}
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		r.Header.Set("X-Puls-Client", "app")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			return nil, err
		}
		if res.StatusCode/100 != 2 {
			res.Body.Close()
			return nil, fmt.Errorf("%s: %s", path, res.Status)
		}
		return res, nil
	}
	payload, _ := json.Marshal(map[string]string{"workspace": workspace})
	login, err := call(ctx, "POST", "session", string(payload))
	if err != nil {
		return err
	}
	var session struct{ Token string }
	err = json.NewDecoder(login.Body).Decode(&session)
	login.Body.Close()
	if err != nil || session.Token == "" {
		return fmt.Errorf("session unavailable")
	}
	token = session.Token
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if res, e := call(c, "DELETE", "session", ""); e == nil {
			res.Body.Close()
		}
	}()
	for {
		stream, err := call(ctx, "GET", "events", "")
		if err != nil {
			return err
		}
		events := live.NewEventReader(stream.Body)
		for {
			event, e := events.Next()
			if e != nil {
				stream.Body.Close()
				if e != io.EOF {
					return e
				}
				break
			}
			if event.Type != "snapshot" {
				continue
			}
			var snapshot struct {
				Workspace string
				Revision  uint64
				Monitors  []struct {
					Name, Status string
					Latency      int
				}
			}
			if e = json.Unmarshal([]byte(event.Data), &snapshot); e != nil {
				stream.Body.Close()
				return e
			}
			fmt.Printf("%s · revision %d\n", snapshot.Workspace, snapshot.Revision)
			for _, m := range snapshot.Monitors {
				fmt.Printf("  %-24q %-7s %d ms\n", m.Name, m.Status, m.Latency)
			}
			if once {
				stream.Body.Close()
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(events.Retry()):
		}
	}
}
