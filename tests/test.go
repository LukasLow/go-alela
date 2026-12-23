// Package tests provides project fixtures and in-process HTTP expectations
// for the Alela framework's contract tests.
package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LukasLow/go-alela/pkg/build"
	"github.com/LukasLow/go-alela/pkg/routes"
)

// Exchange compares selected response fields. Empty fields are ignored.
// Body distinguishes an explicitly empty body from an unchecked body.
type Exchange struct {
	Name        string
	Method      string
	URL         string
	Headers     map[string]string
	RequestBody string
	Status      int
	WantHeaders map[string]string
	Body        *string
	Contains    string
}

func (x Exchange) Check(t *testing.T, h http.Handler) {
	t.Helper()
	r := httptest.NewRequest(x.Method, x.URL, strings.NewReader(x.RequestBody))
	for k, v := range x.Headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	resp := w.Result()
	defer resp.Body.Close()
	if resp.StatusCode != x.Status {
		t.Errorf("%s status = %d, want %d", x.URL, resp.StatusCode, x.Status)
	}
	for name, want := range x.WantHeaders {
		if got := resp.Header.Get(name); got != want {
			t.Errorf("%s %s = %q, want %q", x.URL, name, got, want)
		}
	}
	if x.Body != nil && w.Body.String() != *x.Body {
		t.Errorf("%s body = %.300q, want %.300q", x.URL, w.Body.String(), *x.Body)
	}
	if x.Contains != "" && !strings.Contains(w.Body.String(), x.Contains) {
		t.Errorf("%s body %.300q lacks %q", x.URL, w.Body.String(), x.Contains)
	}
}

// RouterCase exercises discovery and real dispatch with marker handlers.
// This deliberately isolates route selection from template compilation.
func RouterCase(t *testing.T, dir string) {
	t.Helper()
	sites, e := routes.Scan(filepath.Join(dir, "repo"))
	must(t, e)
	handler, e := routes.New(sites, func(s routes.Site, r routes.Route) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			fmt.Fprintf(w, "%s %s %s", s.ID, r.Method, r.Path)
		})
	})
	must(t, e)
	CheckFile(t, handler, filepath.Join(dir, "want.json"))
}

// CheckFile compares a sequence of requests against an existing handler.
func CheckFile(t *testing.T, handler http.Handler, path string) {
	t.Helper()
	f, e := os.Open(path)
	must(t, e)
	defer f.Close()
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	var checks []Exchange
	must(t, dec.Decode(&checks))
	if dec.Decode(new(any)) != io.EOF || len(checks) == 0 {
		t.Fatal("expected one nonempty JSON array")
	}
	for _, x := range checks {
		if x.Name == "" || x.URL == "" || x.Status == 0 {
			t.Fatal("each exchange needs Name, URL and Status")
		}
		t.Run(x.Name, func(t *testing.T) { x.Check(t, handler) })
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Suite owns a single lazily built CLI and an immutable initialized starter.
// Create it on a parent test before starting parallel child tests.
type Suite struct {
	root, work   string
	cli, starter func() (string, error)
}

func NewSuite(t *testing.T) *Suite {
	t.Helper()
	root, e := filepath.Abs("..")
	must(t, e)
	s := &Suite{root: root, work: t.TempDir()}
	s.cli = sync.OnceValues(func() (string, error) {
		path := filepath.Join(s.work, "alela.exe")
		out, err := command(t.Context(), root, "go", "build", "-trimpath", "-o", path, "./cmd/alela")
		if err != nil {
			return "", fmt.Errorf("build CLI: %w\n%s", err, out)
		}
		return path, nil
	})
	s.starter = sync.OnceValues(func() (string, error) {
		bin, err := s.cli()
		if err != nil {
			return "", err
		}
		dir := filepath.Join(s.work, "starter")
		out, err := command(t.Context(), s.root, bin, "init", dir)
		if err != nil {
			return "", fmt.Errorf("init starter: %w\n%s", err, out)
		}
		return dir, nil
	})
	return s
}

// Project is an isolated copy of the starter, optionally overlaid with a
// fixture tree. Only files local to the temporary copy may be changed.
type Project struct {
	Dir string
	cli string
}

func (s *Suite) Project(t *testing.T, overlay string) Project {
	t.Helper()
	base, e := s.starter()
	must(t, e)
	bin, e := s.cli()
	must(t, e)
	p := Project{t.TempDir(), bin}
	must(t, os.CopyFS(p.Dir, os.DirFS(base)))
	if overlay != "" {
		p.overlay(t, overlay)
	}
	return p
}

func (p Project) overlay(t *testing.T, overlay string) {
	t.Helper()
	must(t, fs.WalkDir(os.DirFS(overlay), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unsupported fixture %s", path)
		}
		b, err := os.ReadFile(filepath.Join(overlay, path))
		if err != nil {
			return err
		}
		p.Write(t, path, string(b))
		return nil
	}))
}

// Path returns a path inside the test copy.
func (p Project) Path(name string) string {
	if !filepath.IsLocal(name) {
		panic("fixture path must be relative to project")
	}
	return filepath.Join(p.Dir, name)
}

// Write creates or replaces one input in the test copy.
func (p Project) Write(t *testing.T, name, body string) {
	t.Helper()
	file := p.Path(name)
	must(t, os.MkdirAll(filepath.Dir(file), 0755))
	must(t, os.WriteFile(file, []byte(body), 0644))
}

// Read loads one file and fails the current test on errors.
func (p Project) Read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(p.Path(name))
	must(t, err)
	return string(b)
}

// Bundle runs the real project generator in process.
func (p Project) Bundle(t *testing.T) error { return build.Bundle(t.Context(), p.Dir) }
func command(parent context.Context, dir, bin string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(parent, 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GOWORK=off", "ALELA_SOURCE=", "ALELA_ADDR=")
	var log bytes.Buffer
	cmd.Stdout = &log
	cmd.Stderr = &log
	err := cmd.Run()
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return log.String(), err
}

// CLI runs the shared test executable in this project.
func (p Project) CLI(t *testing.T, args ...string) (string, error) {
	return command(t.Context(), p.Dir, p.cli, args...)
}

// OK requires a successful CLI invocation.
func (p Project) OK(t *testing.T, args ...string) string {
	t.Helper()
	out, err := p.CLI(t, args...)
	if err != nil {
		t.Fatalf("alela %v: %v\n%s", args, err, out)
	}
	return out
}
