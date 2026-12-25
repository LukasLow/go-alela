package main

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMultiHostStarter(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	root := filepath.Join(t.TempDir(), "team")
	src, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("ALELA_SOURCE", src)
	if err := run(ctx, []string{"init", "--multi-host", root}); err != nil {
		t.Fatal(err)
	}
	if err := run(ctx, []string{"check", "--strict", root}); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(root, "server.exe")
	if err := run(ctx, []string{"build", "-o", bin, root}); err != nil {
		t.Fatal(err)
	}
	start := func(site string) string {
		cmd := exec.CommandContext(ctx, bin, "-addr", "127.0.0.1:0")
		cmd.Dir = root
		cmd.Env = append(cmd.Environ(), "ALELA_SITE="+site)
		stderr, err := cmd.StderrPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err = cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { cancel(); cmd.Wait() })
		line, err := bufio.NewReader(stderr).ReadString('\n')
		_, url, ok := strings.Cut(strings.TrimSpace(line), " · ")
		if err != nil || !ok || !strings.HasPrefix(url, "http://127.0.0.1:") {
			t.Fatalf("startup %q %v", line, err)
		}
		return url
	}
	shared, app, api := start(""), start("app"), start("api")
	client := http.Client{Timeout: 10 * time.Second}
	for _, tc := range []struct {
		url, site, path string
		code            int
		match           string
	}{
		{shared, "www", "/", 200, "Service overview"}, {shared, "app", "/", 200, "Workspace"}, {shared, "api", "/v1/status", 200, "ok"},
		{shared, "other", "/", 421, ""}, {app, "app", "/", 200, "Workspace"}, {api, "api", "/v1/status", 200, "ok"},
		{app, "api", "/v1/status", 421, ""}, {api, "www", "/", 421, ""},
	} {
		r, err := http.NewRequestWithContext(ctx, "GET", tc.url+tc.path, nil)
		if err != nil {
			t.Fatal(err)
		}
		r.Host = tc.site + ".localhost"
		resp, err := client.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || resp.StatusCode != tc.code || !strings.Contains(string(body), tc.match) || resp.Header.Get("Content-Security-Policy") == "" {
			t.Errorf("%s %s%s: %d %.150s %v", tc.url, r.Host, tc.path, resp.StatusCode, body, err)
		}
	}
}
