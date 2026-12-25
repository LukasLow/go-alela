package tests

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/LukasLow/go-alela/pkg/build"
)

// This launches only the CLI and a signal probe. The probe never listens
// on a socket. A known watched change separates a missed edit from a slow build.
func devProbe(t *testing.T, p Project) {
	ctx, cancel := context.WithTimeout(t.Context(), 65*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, p.cli, "dev")
	cmd.Dir = p.Dir
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	log, err := os.Create(p.Path("dev.log"))
	must(t, err)
	defer log.Close()
	cmd.Stdout = log
	cmd.Stderr = log
	must(t, cmd.Start())
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	defer func() {
		_ = os.WriteFile(p.Path("stop"), nil, 0600)
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			cancel()
			<-done
		}
	}()
	wait := func(name string, limit time.Duration) bool {
		deadline := time.NewTimer(limit)
		defer deadline.Stop()
		tick := time.NewTicker(40 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-done:
				t.Fatalf("dev exited unexpectedly: %s", p.Read(t, "dev.log"))
			case <-deadline.C:
				return false
			case <-tick.C:
				if _, err := os.Stat(p.Path(name)); err == nil {
					return true
				}
			}
		}
	}
	if !wait("ready-one", 15*time.Second) {
		t.Fatalf("startup: %s", p.Read(t, "dev.log"))
	}
	p.Write(t, "helper.go", strings.Replace(p.Read(t, "helper.go"), "one", "second", 1))
	if !wait("ready-second", 15*time.Second) {
		// Change a different input and version to identify the fallback rebuild.
		p.Write(t, "helper.go", "package main\nconst version = \"fallback\"\n")
		p.Write(t, "main.go", p.Read(t, "main.go")+"\n")
		if !wait("ready-fallback", 15*time.Second) {
			t.Fatalf("control rebuild failed: %s", p.Read(t, "dev.log"))
		}
	}
	t.Run("root-edit", func(t *testing.T) {
		if _, err := os.Stat(p.Path("ready-second")); err != nil {
			t.Errorf("helper.go edit ignored until main.go changed: %v", err)
		}
	})
	t.Run("graceful-drain", func(t *testing.T) {
		if _, err := os.Stat(p.Path("drained-one")); err != nil {
			t.Errorf("replacement started without draining the previous process: %v", err)
		}
	})

	t.Run("edit-during-bundle", func(t *testing.T) {
		must(t, build.WithCheckedBundle(t.Context(), p.Dir, func() error {
			p.Write(t, "helper.go", "package main\nconst version = \"retried\"\n")
			limit := time.Now().Add(8 * time.Second)
			for !strings.Contains(p.Read(t, "dev.log"), "bundle in progress") {
				if time.Now().After(limit) {
					t.Fatalf("dev did not encounter held lock: %s", p.Read(t, "dev.log"))
				}
				time.Sleep(40 * time.Millisecond)
			}
			return nil
		}))
		if !wait("ready-retried", 15*time.Second) {
			t.Fatalf("edit was lost after lock release: %s", p.Read(t, "dev.log"))
		}
	})
}
