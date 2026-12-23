// Package security supplies browser-facing HTTP guards and validated form actions.
package security

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/LukasLow/go-alela/pkg/session"
)

// Mode selects how browsers apply Content Security Policy.
type Mode uint8

const (
	// Strict enables CSP enforcement.
	Strict Mode = iota
	// ReportOnly delivers CSP in observation mode. HTTP guards still enforce.
	ReportOnly
)

// DefaultMaxBodyBytes is the largest accepted body under the default policy.
const DefaultMaxBodyBytes int64 = 64 << 10

// Options configures one HTTP trust boundary. Its zero value is strict.
type Options struct {
	Mode      Mode
	AllowWASM bool
	HSTS      bool
	// BehindTLSProxy treats the external origin as HTTPS over a trusted HTTP hop.
	BehindTLSProxy      bool
	RequireTrustedTypes bool
	// ReportURI is an optional origin-relative CSP report receiver.
	ReportURI    string
	MaxBodyBytes int64
	// Hosts lists allowed hostnames and one-label wildcard patterns.
	// An empty list delegates host validation to the wrapped router.
	Hosts []string
}

type profileKey struct{}
type requestPolicy struct {
	context.Context
	nonce string
	https bool
}

// Keep the policy and its context in one allocation. All unrelated
// values, cancellation and deadlines come from the parent request.
func (p *requestPolicy) Value(key any) any {
	if _, ok := key.(profileKey); ok {
		return p
	}
	return p.Context.Value(key)
}

// Nonce returns the cryptographically random document nonce installed by Wrap.
// Use it only on script and style elements written by trusted renderers.
func Nonce(r *http.Request) string {
	policy, _ := r.Context().Value(profileKey{}).(*requestPolicy)
	if policy == nil {
		return ""
	}
	return policy.nonce
}

// Wrap applies browser security headers, origin guards and body limits.
func Wrap(next http.Handler, opts Options) http.Handler {
	if !SafeRedirect(opts.ReportURI) || strings.ContainsAny(opts.ReportURI, ";,#") || strings.ContainsFunc(opts.ReportURI, unicode.IsSpace) {
		opts.ReportURI = ""
	}
	if opts.MaxBodyBytes <= 0 {
		opts.MaxBodyBytes = DefaultMaxBodyBytes
	}
	suffix := "'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none';" +
		" base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
	if opts.RequireTrustedTypes {
		suffix += "; require-trusted-types-for 'script'; trusted-types alela"
	}
	if opts.ReportURI != "" {
		suffix += "; report-uri " + opts.ReportURI
	}
	hosts := append([]string(nil), opts.Hosts...)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce := rand.Text()
		profile := &requestPolicy{Context: r.Context(), nonce: nonce, https: opts.HSTS || opts.BehindTLSProxy || r.TLS != nil}
		r = r.WithContext(profile)
		out := &profileWriter{ResponseWriter: w, request: r, allowWASM: opts.AllowWASM, mode: opts.Mode, hsts: opts.HSTS, suffix: suffix}
		defer func() {
			if failure := recover(); failure != nil {
				if failure == http.ErrAbortHandler || out.committed {
					panic(http.ErrAbortHandler)
				}
				incident := rand.Text()
				log.Printf("security: request panic, incident %s", incident)
				clear(w.Header())
				writeFailure(out, newFailure(http.StatusInternalServerError, "security/internal-error", "Internal error (incident "+incident+")."))
			}
		}()
		if len(hosts) > 0 && !hostAllowed(r.Host, hosts) {
			writeFailure(out, newFailure(http.StatusMisdirectedRequest, "security/unknown-host", "Unknown host."))
			return
		}
		if err := sameOrigin(r, false); err != nil {
			writeFailure(out, err)
			return
		}
		if r.ContentLength > opts.MaxBodyBytes {
			writeFailure(out, bodyTooLarge())
			return
		}
		if r.Body != nil && r.Body != http.NoBody {
			r.Body = http.MaxBytesReader(w, r.Body, opts.MaxBodyBytes)
		}
		next.ServeHTTP(out, r)
		if !out.committed {
			out.WriteHeader(http.StatusOK)
		}
	})
}

// Sessions uses a bounded session manager and rejects ambiguous cookie input.
type Sessions struct {
	manager *session.Manager
	cookie  string
}

// SecureSessions constructs a session namespace whose cookie requires HTTPS.
// Install the resulting middleware inside Wrap.
func SecureSessions(opts session.Options) (*Sessions, error) {
	opts.Secure = true
	if opts.CookieName == "" {
		opts.CookieName = "__Host-alela_session"
	}
	manager, err := session.New(opts)
	if err != nil {
		return nil, err
	}
	return &Sessions{manager: manager, cookie: opts.CookieName}, nil
}

// Middleware installs session.From for the handler.
func (s *Sessions) Middleware(next http.Handler) http.Handler {
	wrapped := s.manager.Middleware(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.CookiesNamed(s.cookie)) > 1 {
			writeFailure(w, newFailure(http.StatusBadRequest, "security/session-cookie", "Ambiguous session cookie."))
			return
		}
		wrapped.ServeHTTP(w, r)
	})
}

type profileWriter struct {
	http.ResponseWriter
	suffix          string
	mode            Mode
	hsts, allowWASM bool
	request         *http.Request
	committed       bool
}

// firstHeader is Header.Get for keys already in canonical form.
func firstHeader(h http.Header, canonicalKey string) string {
	if values := h[canonicalKey]; len(values) != 0 {
		return values[0]
	}
	return ""
}

func (w *profileWriter) securityHeaders() {
	headers := w.Header()
	nonce := Nonce(w.request)
	wasm := ""
	if w.allowWASM {
		wasm = " 'wasm-unsafe-eval'"
	}
	csp := "default-src 'self'; script-src 'self' 'nonce-" + nonce + "'" + wasm +
		"; script-src-attr 'none'; style-src 'self' 'nonce-" + nonce + w.suffix
	header := "Content-Security-Policy"
	if w.mode == ReportOnly {
		delete(headers, "Content-Security-Policy")
		header = "Content-Security-Policy-Report-Only"
	} else {
		delete(headers, "Content-Security-Policy-Report-Only")
	}
	// Keep one backing array per response. Full slice expressions prevent
	// Header.Add on one key from overwriting another key or another request.
	values := [...]string{csp, "nosniff", "DENY", "strict-origin-when-cross-origin", "same-origin", "same-origin", "camera=(), microphone=(), geolocation=(), payment=(), usb=()"}
	headers[header] = values[0:1:1]
	headers["X-Content-Type-Options"] = values[1:2:2]
	headers["X-Frame-Options"] = values[2:3:3]
	headers["Referrer-Policy"] = values[3:4:4]
	headers["Cross-Origin-Opener-Policy"] = values[4:5:5]
	headers["Cross-Origin-Resource-Policy"] = values[5:6:6]
	headers["Permissions-Policy"] = values[6:7:7]
	if w.hsts {
		headers.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
	} else {
		delete(headers, "Strict-Transport-Security")
	}
	contentType := strings.ToLower(firstHeader(headers, "Content-Type"))
	cookies := len(headers["Set-Cookie"]) != 0 || firstHeader(w.request.Header, "Cookie") != ""
	if strings.HasPrefix(contentType, "text/html") ||
		strings.HasPrefix(contentType, "application/xhtml+xml") ||
		cookies || firstHeader(w.request.Header, "Authorization") != "" {
		headers.Set("Cache-Control", "private, no-store")
		if cookies {
			headers.Add("Vary", "Cookie")
		}
	}
}

func (w *profileWriter) WriteHeader(status int) {
	if w.committed {
		return
	}
	w.securityHeaders()
	w.committed = status >= 200 || status == http.StatusSwitchingProtocols
	w.ResponseWriter.WriteHeader(status)
}

func (w *profileWriter) Write(p []byte) (int, error) {
	if !w.committed {
		headers := w.Header()
		if firstHeader(headers, "Content-Type") == "" && firstHeader(headers, "Content-Encoding") == "" && len(p) > 0 {
			headers.Set("Content-Type", http.DetectContentType(p))
		}
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(p)
}

func (w *profileWriter) FlushError() error {
	if !w.committed {
		w.WriteHeader(http.StatusOK)
	}
	return http.NewResponseController(w.ResponseWriter).Flush()
}

func (w *profileWriter) Flush()                      { _ = w.FlushError() }
func (w *profileWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// Failure is a safe HTTP error. Its detail never includes request data.
type Failure struct {
	Status int
	Code   string
	Detail string
}

func (f *Failure) Error() string { return f.Code + ": " + f.Detail }

func newFailure(status int, code, detail string) *Failure {
	return &Failure{Status: status, Code: code, Detail: detail}
}

func bodyTooLarge() *Failure {
	return newFailure(http.StatusRequestEntityTooLarge, "security/body-too-large", "Request body exceeds the allowed size.")
}

func writeFailure(w http.ResponseWriter, f *Failure) {
	w.Header().Set("Cache-Control", "no-store")
	http.Error(w, f.Error(), f.Status)
}

// WriteError returns the public HTTP error produced by this package. Unknown
// errors and their details remain server-side.
func WriteError(w http.ResponseWriter, err error) {
	var failure *Failure
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &failure):
		writeFailure(w, failure)
	case errors.As(err, &tooLarge):
		writeFailure(w, bodyTooLarge())
	default:
		writeFailure(w, newFailure(http.StatusInternalServerError, "security/internal-error", "Internal error."))
	}
}

func readLimited(reader io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, min(limit, math.MaxInt64-1)+1))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) || int64(len(data)) > limit {
		return nil, bodyTooLarge()
	}
	if err != nil {
		return nil, newFailure(http.StatusBadRequest, "form/bad-request", "Could not read the request body.")
	}
	return data, nil
}

func decimalPort(port string) (int, bool) {
	v, err := strconv.Atoi(port)
	return v, err == nil && v >= 1 && v <= 65535
}

func randomToken(size int) string {
	buf := make([]byte, size)
	// crypto/rand.Read fills the buffer or terminates the process on Go 1.27.
	_, _ = rand.Read(buf)
	return base64.RawURLEncoding.EncodeToString(buf)
}

// EnableWASM allows WASM compilation for this response when called before
// headers are committed. This leaves other responses under their own policy.
func EnableWASM(w http.ResponseWriter) {
	for w != nil {
		if profile, ok := w.(*profileWriter); ok {
			if !profile.committed {
				profile.allowWASM = true
			}
			return
		}
		wrapper, ok := w.(interface{ Unwrap() http.ResponseWriter })
		if !ok {
			return
		}
		w = wrapper.Unwrap()
	}
}

// Hijack transfers ownership to a validated HTTP/1 upgrade. The caller
// writes the protocol handshake and must close the connection.
func (w *profileWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if w.committed {
		return nil, nil, errors.New("response already committed")
	}
	conn, rw, err := http.NewResponseController(w.ResponseWriter).Hijack()
	if err == nil {
		w.securityHeaders()
		w.committed = true
	}
	return conn, rw, err
}
