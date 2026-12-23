package security

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"net/url"
	"strings"
	"testing"

	"github.com/LukasLow/go-alela/pkg/session"
)

func formRequest(contentType string, body string, token string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "https://example.test/", strings.NewReader(body))
	r.Header.Set("Origin", "https://example.test")
	r.Header.Set("Content-Type", contentType)
	r.AddCookie(&http.Cookie{Name: CSRFCookie, Value: token})
	return r
}

func TestTypedFormsAndRedaction(t *testing.T) {
	type input struct {
		email, secret string
		age           int64
		accept        bool
	}
	schema := Schema[input]{
		Rules: []Rule{
			{Name: "email", Kind: Email, Required: true, MaxRunes: 254},
			{Name: "secret", Kind: Text, Required: true, Secret: true},
			{Name: "age", Kind: Integer, Required: true},
			{Name: "accept", Kind: Checkbox, Required: true},
		},
		Decode: func(f Fields) input {
			return input{f.Text("email"), f.Text("secret"), f.Int("age"), f.Checked("accept")}
		},
	}
	token := randomToken(csrfBytes)
	values := url.Values{CSRFField: {token}, "email": {"mail@example.test"}, "secret": {"private marker"}, "age": {"27"}, "accept": {"on"}}
	r := formRequest("application/x-www-form-urlencoded", values.Encode(), token)
	got, err := ParseForm(r, schema, FormLimits{})
	if err != nil || got != (input{"mail@example.test", "private marker", 27, true}) {
		t.Fatalf("valid form did not decode, error: %v", err)
	}
	values.Set("email", "invalid")
	values.Set("age", "not an integer")
	values.Del("accept")
	_, err = ParseForm(formRequest("application/x-www-form-urlencoded", values.Encode(), token), schema, FormLimits{})
	var state *FormState
	if !errors.As(err, &state) || len(state.Errors) != 3 || state.Values["email"] != "invalid" {
		t.Fatalf("wrong validation response: %v", err)
	}
	w := httptest.NewRecorder()
	WriteValidationJSON(w, state)
	if w.Code != 422 || strings.Contains(w.Body.String(), "private marker") || !json.Valid(w.Body.Bytes()) {
		t.Fatalf("bad redacted 422: %d %s", w.Code, w.Body)
	}
}

func TestCSRFRejectsDuplicateAndInvalidTokens(t *testing.T) {
	token := randomToken(csrfBytes)
	schema := Schema[bool]{Decode: func(Fields) bool { return true }}
	for _, test := range []struct {
		name, body string
		change     func(*http.Request)
		want       int
	}{
		{name: "native", body: CSRFField + "=" + token, want: 200},
		{name: "header", change: func(r *http.Request) { r.Header.Set(CSRFHeader, token) }, want: 200},
		{name: "missing", want: 403},
		{name: "duplicate field", body: CSRFField + "=" + token + "&" + CSRFField + "=" + token, want: 403},
		{name: "duplicate cookie", body: CSRFField + "=" + token, change: func(r *http.Request) { r.AddCookie(&http.Cookie{Name: CSRFCookie, Value: token}) }, want: 403},
		{name: "duplicate header", change: func(r *http.Request) { r.Header[CSRFHeader] = []string{token, token} }, want: 403},
		{name: "header contradicts field", body: CSRFField + "=" + randomToken(csrfBytes), change: func(r *http.Request) { r.Header.Set(CSRFHeader, token) }, want: 403},
		{name: "malformed form", body: CSRFField + "=" + token + "&bad=%zz", want: 400},
		{name: "absent origin", body: CSRFField + "=" + token, change: func(r *http.Request) { r.Header.Del("Origin") }, want: 403},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := formRequest("application/x-www-form-urlencoded", test.body, token)
			if test.change != nil {
				test.change(r)
			}
			decoded, err := ParseForm(r, schema, FormLimits{})
			want := 200
			if err != nil {
				var failure *Failure
				if !errors.As(err, &failure) {
					t.Fatal(err)
				}
				want = failure.Status
			}
			if want != test.want || decoded != (test.want == 200) {
				t.Fatalf("decoded %v, status %d, want %d", decoded, want, test.want)
			}
		})
	}
}

func TestBoundedMultipart(t *testing.T) {
	token := randomToken(csrfBytes)
	png := "\x89PNG\r\n\x1a\n" + strings.Repeat("x", 24)
	build := func(t *testing.T, data string, files int) *http.Request {
		t.Helper()
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		if err := writer.WriteField(CSRFField, token); err != nil {
			t.Fatal(err)
		}
		for range files {
			headers := textproto.MIMEHeader{}
			headers.Set("Content-Disposition", `form-data; name="avatar"; filename="../../picture.png"`)
			headers.Set("Content-Type", "image/png")
			part, err := writer.CreatePart(headers)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = fmt.Fprint(part, data); err != nil {
				t.Fatal(err)
			}
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		return formRequest(writer.FormDataContentType(), body.String(), token)
	}
	schema := Schema[Upload]{
		Rules:  []Rule{{Name: "avatar", Kind: File, Required: true, UploadTypes: []string{"image/png"}}},
		Decode: func(f Fields) Upload { u, _ := f.File("avatar"); return u },
	}
	u, err := ParseForm(build(t, png, 1), schema, FormLimits{Multipart: true})
	if err != nil || u.Filename() != "picture.png" || u.ContentType() != "image/png" || string(u.Bytes()) != png {
		t.Fatalf("valid upload rejected, error %v", err)
	}
	for _, test := range []struct {
		name, data string
		files      int
		limits     FormLimits
		want       int
	}{
		{"disabled", png, 1, FormLimits{}, 415},
		{"file cap", png, 1, FormLimits{Multipart: true, MaxFileBytes: 8}, 413},
		{"count cap", png, 2, FormLimits{Multipart: true, MaxFiles: 1}, 413},
		{"body cap", png, 1, FormLimits{Multipart: true, MaxBodyBytes: 64}, 413},
		{"spoofed type", "plain text", 1, FormLimits{Multipart: true}, 422},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := ParseForm(build(t, test.data, test.files), schema, test.limits)
			if err == nil {
				t.Fatal("invalid upload passed")
			}
			var state *FormState
			w := httptest.NewRecorder()
			if errors.As(err, &state) {
				WriteValidationJSON(w, state)
			} else {
				WriteError(w, err)
			}
			if w.Code != test.want {
				t.Fatalf("status %d, want %d; %s", w.Code, test.want, w.Body)
			}
		})
	}
}

func TestSecureSessionRotationAndLogout(t *testing.T) {
	manager, err := SecureSessions(session.Options{})
	if err != nil {
		t.Fatal(err)
	}
	h := Wrap(manager.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s, _ := session.From(r)
		switch r.URL.Path {
		case "/renew":
			if err := CheckCSRF(r); err != nil {
				WriteError(w, err)
				return
			}
			if err := s.Rotate(); err != nil {
				WriteError(w, err)
				return
			}
			s.Set("value", "account demo")
			RotateCSRF(w)
		case "/logout":
			if err := CheckCSRF(r); err != nil {
				WriteError(w, err)
				return
			}
			s.Logout()
			ClearCSRF(w)
		default:
			if _, err := CSRFToken(w, r); err != nil {
				WriteError(w, err)
				return
			}
			fmt.Fprint(w, s.Get("value"))
		}
	})), Options{})
	request := func(method, path string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "https://example.test"+path, nil)
		r.Header.Set("Origin", "https://example.test")
		for _, c := range cookies {
			r.AddCookie(c)
			if c.Name == CSRFCookie {
				r.Header.Set(CSRFHeader, c.Value)
			}
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	start := request("GET", "/")
	if len(start.Result().Cookies()) != 1 || !start.Result().Cookies()[0].Secure || start.Result().Cookies()[0].Name != CSRFCookie {
		t.Fatalf("anonymous cookies: %v", start.Result().Cookies())
	}
	renew := request("POST", "/renew", start.Result().Cookies()...)
	var id, csrf string
	for _, c := range renew.Result().Cookies() {
		switch c.Name {
		case "__Host-alela_session":
			id = c.Value
			if !c.HttpOnly || !c.Secure || c.Path != "/" || c.Domain != "" || c.SameSite != http.SameSiteLaxMode {
				t.Fatalf("weak cookie %v", c)
			}
		case CSRFCookie:
			csrf = c.Value
		}
	}
	if id == "" || csrf == "" || csrf == start.Result().Cookies()[0].Value {
		t.Fatal("cookies did not rotate")
	}
	old := renew.Result().Cookies()
	if read := request("GET", "/", old...); read.Body.String() != "account demo" || read.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("session did not round-trip: %s %v", read.Body, read.Header())
	}
	second := request("POST", "/renew", old...).Result().Cookies()
	if read := request("GET", "/", old...); read.Body.String() != "" {
		t.Fatal("rotated session was still valid")
	}
	logout := request("POST", "/logout", second...)
	for _, c := range logout.Result().Cookies() {
		if c.MaxAge >= 0 {
			t.Fatalf("cookie was not expired: %v", c)
		}
	}
	if read := request("GET", "/", second...); read.Body.String() != "" {
		t.Fatal("logout did not revoke the session")
	}
}

func TestSecureSessionRejectsDuplicateCookies(t *testing.T) {
	manager, err := SecureSessions(session.Options{})
	if err != nil {
		t.Fatal(err)
	}
	h := Wrap(manager.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("duplicate session cookies reached handler")
	})), Options{})
	r := httptest.NewRequest(http.MethodGet, "https://example.test/", nil)
	r.Header.Set("Cookie", "__Host-alela_session=first; __Host-alela_session=second")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("duplicate cookies got status %d", w.Code)
	}
}
