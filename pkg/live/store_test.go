package live

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestStore(t *testing.T) {
	s := New(map[string]string{"label": "<html>", "count": "0"})
	ts := httptest.NewServer(s)
	defer ts.Close()
	client := &http.Client{Timeout: 4 * time.Second}
	response, err := client.Get(ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	scan := bufio.NewScanner(response.Body)
	event := func() string {
		t.Helper()
		for scan.Scan() {
			if line, ok := strings.CutPrefix(scan.Text(), "data: "); ok {
				return line
			}
		}
		t.Fatalf("missing SSE: %v", scan.Err())
		return ""
	}
	if got := event(); got != `{"count":"0","label":"\u003chtml\u003e"}` {
		t.Fatal(got)
	}
	s.Set("count", "1")
	if got := event(); got != `{"count":"1"}` {
		t.Fatal(got)
	}
	var wg sync.WaitGroup
	for range 40 {
		wg.Go(func() {
			s.Update("count", func(v string) string { n, _ := strconv.Atoi(v); return strconv.Itoa(n + 1) })
		})
	}
	wg.Wait()
	if got := s.Get("count"); got != "41" {
		t.Fatal(got)
	}
}
func TestLayoutOrderAndAtomicFailure(t *testing.T) {
	wrap := func(s string) Renderer {
		return func(w io.Writer, r *http.Request, p map[string]any) error {
			fmt.Fprint(w, s)
			return p["children"].(func(io.Writer) error)(w)
		}
	}
	r := httptest.NewRequest("GET", "/", nil)
	for _, fail := range []bool{false, true} {
		view := func(w io.Writer, r *http.Request, p map[string]any) error {
			fmt.Fprint(w, "child")
			if fail {
				return fmt.Errorf("error")
			}
			return nil
		}
		w := httptest.NewRecorder()
		Page(view, wrap("inner"), wrap("outer")).ServeHTTP(w, r)
		if fail && (w.Code != 500 || strings.Contains(w.Body.String(), "child")) {
			t.Fatal(w)
		}
		if !fail && w.Body.String() != "outerinnerchild" {
			t.Fatal(w.Body.String())
		}
	}
}
