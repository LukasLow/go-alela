package tests

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/LukasLow/go-alela/pkg/build"
)

// Hold a real CLI writer inside an external build before it can publish.
// A second writer must not build the same module or replace the registry.
func TestConcurrentBundle(t *testing.T) {
	if testing.Short() || runtime.GOOS == "windows" {
		t.Skip("requires POSIX make fixture")
	}
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("requires make")
	}
	p := NewSuite(t).Project(t, "")
	before := p.Read(t, "alela/zz_output/router.go")
	p.Write(t, page, `<script type="module" src="/_alela/external/demo.mjs"></script>`)
	const dir = "alela/external/demo/"
	p.Write(t, dir+"input", "\x00asm\x01\x00\x00\x00")
	p.Write(t, dir+"Makefile", `wasm:
	@mkdir -p .out
	@cp input .out/demo.wasm
	@if mkdir entered 2>/dev/null; then for i in 1 2 3 4 5 6 7 8 9 10; do test -f release && exit 0; sleep 1; done; exit 1; else echo overlap > collided; fi
`)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, p.cli, "bundle", p.Dir)
	cmd.Dir = p.Dir
	var log strings.Builder
	cmd.Stdout = &log
	cmd.Stderr = &log
	must(t, cmd.Start())
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	for {
		if _, err := os.Stat(p.Path(dir + "entered")); err == nil {
			break
		}
		select {
		case err := <-done:
			t.Fatalf("first writer exited early: %v %s", err, log.String())
		case <-time.After(20 * time.Millisecond):
		}
	}
	err := build.Bundle(ctx, p.Dir)
	_, collided := os.Stat(p.Path(dir + "collided"))
	data, readErr := os.ReadFile(filepath.Join(p.Dir, "alela/zz_output/router.go"))
	p.Write(t, dir+"release", "")
	if first := <-done; first != nil {
		t.Fatalf("first writer: %v %s", first, log.String())
	}
	if err == nil || !strings.Contains(err.Error(), "bundle in progress") || !os.IsNotExist(collided) || readErr != nil || string(data) != before {
		t.Fatalf("overlapping build: err=%v collision=%v read=%v", err, collided, readErr)
	}
	must(t, p.Bundle(t))
}

func TestBundleConsumerLock(t *testing.T) {
	p := NewSuite(t).Project(t, "")
	for _, fn := range []func(context.Context, string, func() error) error{new(build.ViewCache).WithBundle, build.WithCheckedBundle} {
		called := false
		err := fn(t.Context(), p.Dir, func() error {
			called = true
			if err := p.Bundle(t); err == nil || !strings.Contains(err.Error(), "bundle in progress") {
				t.Fatalf("consumer lost lock: %v", err)
			}
			return os.ErrInvalid
		})
		if !called || err != os.ErrInvalid {
			t.Fatalf("consumer error: %v", err)
		}
		must(t, p.Bundle(t))
	}
}
