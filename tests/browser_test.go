package tests

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Run a real generated project in a private headless Chromium profile.
func TestBrowserLifecycle(t *testing.T) {
	chrome := os.Getenv("ALELA_BROWSER")
	if chrome == "" || testing.Short() {
		t.Skip("set ALELA_BROWSER to a Chromium executable")
	}
	p := NewSuite(t).Project(t, "testdata/browser")
	server := p.Path("probe.exe")
	p.OK(t, "build", "-o", server)
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	app := exec.CommandContext(ctx, server, "-addr", "127.0.0.1:0")
	app.Dir = p.Dir
	stderr, err := app.StderrPipe()
	must(t, err)
	must(t, app.Start())
	defer func() { cancel(); app.Wait() }()
	line, err := bufio.NewReader(stderr).ReadString('\n')
	must(t, err)
	_, url, found := strings.Cut(strings.TrimSpace(line), " · ")
	if !found || !strings.HasPrefix(url, "http://127.0.0.1:") {
		t.Fatalf("startup: %s", line)
	}
	profile := filepath.Join(t.TempDir(), "profile")
	browser := exec.CommandContext(ctx, chrome, "--headless", "--disable-background-networking", "--no-first-run", "--no-default-browser-check", "--user-data-dir="+profile, url+"/?0")
	log, err := os.Create(p.Path("chrome.log"))
	must(t, err)
	defer log.Close()
	browser.Stderr = log
	must(t, browser.Start())
	done := make(chan struct{})
	var waitErr error
	go func() { waitErr = browser.Wait(); close(done) }()
	defer func() { cancel(); <-done }()
	for {
		select {
		case <-ctx.Done():
			t.Fatalf("browser timeout: %s", p.Read(t, "chrome.log"))
		case <-done:
			t.Fatalf("browser exited: %v %s", waitErr, p.Read(t, "chrome.log"))
		case <-time.After(100 * time.Millisecond):
			data, err := os.ReadFile(p.Path("browser-result"))
			if err == nil && len(data) > 0 {
				if string(data) != "ok" {
					t.Fatalf("browser: %s", data)
				}
				return
			}
		}
	}
}
