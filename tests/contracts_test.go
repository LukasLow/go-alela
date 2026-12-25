package tests

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"

	"github.com/LukasLow/go-alela/pkg/compiler"
	"github.com/LukasLow/go-alela/pkg/live"
	"github.com/LukasLow/go-alela/pkg/security"
)

func TestCompiler(t *testing.T) {
	for _, c := range []struct{ name, src, marker, module string }{
		{"media-space", `<p>hello</p><style>@media (max-width:600px){ p { color:red } }</style>`, "p[data-a-", ""},
		{"media-compact", `<p>hello</p><style>@media(max-width:600px){ p { color:red } }</style>`, "p[data-a-", ""},
		{"script", `<script>run()</script>`, ".Nonce(r)", ""},
		{"mixed-script", `<sCRIPT>run()</sCRIPT>`, ".Nonce(r)", ""},
		{"mixed-style", `<sTYLE>p {color:red}</sTYLE>`, ".Nonce(r)", ""},
		{"wasm-src", `<script SRC="/_alela/wasm.js"></script>`, "AlelaWASM()", ""},
		{"external", `<script type="module" src="/_alela/external/digest.mjs"></script>`, "AlelaWASM()", "digest"},
		{"external-uppercase", `<script type="module" SRC="/_alela/external/digest.mjs"></script>`, "AlelaWASM()", "digest"},
	} {
		t.Run(c.name, func(t *testing.T) {
			modules := map[string]bool{}
			b, err := compiler.CompileWebModules("page.alela", []byte(c.src), "pages", "Page", modules)
			must(t, err)
			if !bytes.Contains(b, []byte(c.marker)) {
				t.Errorf("generated renderer lacks %q for %s", c.marker, c.src)
			}
			if c.module != "" && !modules[c.module] {
				t.Errorf("modules = %v, want %s", modules, c.module)
			}
		})
	}
}

func TestOriginPolicy(t *testing.T) {
	h := security.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }), security.Options{})
	for _, tc := range []struct {
		name    string
		upgrade []string
		origin  string
		status  int
	}{
		{"ordinary-get", nil, "https://other.test", 204},
		{"same-origin", []string{"websocket"}, "https://example.test", 204},
		{"foreign", []string{"websocket"}, "https://other.test", 403},
		{"combined", []string{"h2c, websocket"}, "https://other.test", 403},
		{"repeated", []string{"h2c", "websocket"}, "https://other.test", 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "https://example.test/live", nil)
			r.Header.Set("Origin", tc.origin)
			if len(tc.upgrade) > 0 {
				r.Header.Set("Connection", "Upgrade")
			}
			for _, v := range tc.upgrade {
				r.Header.Add("Upgrade", v)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Errorf("origin policy status %d, want %d", w.Code, tc.status)
			}
		})
	}
}

func TestLiveEvent(t *testing.T) {
	w := httptest.NewRecorder()
	must(t, live.WriteEvent(w, "7", "notice", []byte("first\r\nsecond")))
	if !w.Flushed || w.Body.String() != "id: 7\nevent: notice\ndata: first\ndata: second\n\n" {
		t.Errorf("unexpected frame %q (flushed=%t)", w.Body.String(), w.Flushed)
	}
	before := w.Body.String()
	if live.WriteEvent(w, "invalid\nid", "notice", nil) == nil || before != w.Body.String() {
		t.Error("invalid id must fail before writing")
	}
}

// Run the real submission listener with an intercepted fetch. Node's Request
// serializes the payload. Pass its bytes straight through Go's form decoder.
func TestLiveForm(t *testing.T) {
	if _, e := exec.LookPath("node"); e != nil {
		t.Skip("requires Node 22+ for the client runtime")
	}
	t.Run("browser-encoding", func(t *testing.T) {
		if out, err := command(t.Context(), ".", "node", "--test", "../pkg/client/live.test.mjs"); err != nil {
			t.Fatalf("client form cases: %v\n%s", err, out)
		}
	})
	token := security.RotateCSRF(httptest.NewRecorder())
	out, err := command(t.Context(), ".", "node", "testdata/live-form/submit.mjs", token)
	if err != nil {
		t.Fatalf("client: %v %s", err, out)
	}
	var payload struct{ ContentType, Body string }
	must(t, json.Unmarshal([]byte(out), &payload))
	b, err := base64.StdEncoding.DecodeString(payload.Body)
	must(t, err)
	for _, tc := range []struct {
		name      string
		multipart bool
	}{{"explicit-multipart", true}, {"default-text-form", false}} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "https://example.test/", bytes.NewReader(b))
			r.Header.Set("Content-Type", payload.ContentType)
			r.Header.Set("Origin", "https://example.test")
			r.AddCookie(&http.Cookie{Name: security.CSRFCookie, Value: token})
			value, err := security.ParseForm(r, security.Schema[string]{Rules: []security.Rule{{Name: "title", Kind: security.Text, Required: true}}, Decode: func(f security.Fields) string { return f.Text("title") }}, security.FormLimits{Multipart: tc.multipart})
			if err != nil || value != "A & B" {
				t.Errorf("client %s -> ParseForm = %q, %v; want A & B", payload.ContentType, value, err)
			}
		})
	}
}

func TestSecurityHeaders(t *testing.T) {
	h := security.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(security.Nonce(r)))
	}), security.Options{})
	prev := ""
	for range 2 {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "https://example.test/", nil))
		nonce := w.Body.String()
		if nonce == "" || nonce == prev || !strings.Contains(w.Header().Get("Content-Security-Policy"), "'nonce-"+nonce+"'") {
			t.Error("expected a fresh response-bound nonce")
		}
		if !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
			t.Error("HTML must not be shared")
		}
		prev = nonce
	}
}
