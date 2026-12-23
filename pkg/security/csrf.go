package security

import (
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"time"
)

const (
	// CSRFCookie is the HTTPS-only host-scoped double-submit cookie.
	CSRFCookie = "__Host-alela_csrf"
	// CSRFHeader is the token header for same-origin fetch requests.
	CSRFHeader = "X-Alela-CSRF"
	// CSRFField is the token field for native HTML forms.
	CSRFField = "_csrf"
)

const csrfBytes = 32

func csrfError() *Failure {
	return newFailure(http.StatusForbidden, "security/csrf", "Missing or invalid CSRF token.")
}

func validToken(token string) bool {
	if len(token) != base64.RawURLEncoding.EncodedLen(csrfBytes) {
		return false
	}
	var decoded [csrfBytes]byte
	n, err := base64.RawURLEncoding.Strict().Decode(decoded[:], []byte(token))
	return err == nil && n == csrfBytes
}

func csrfCookie(r *http.Request) (string, bool) {
	cookies := r.CookiesNamed(CSRFCookie)
	if len(cookies) == 1 && validToken(cookies[0].Value) {
		return cookies[0].Value, true
	}
	return "", false
}

// CSRFToken returns the existing token or issues one. Escape its value in a form
// field. Call before committing response headers.
func CSRFToken(w http.ResponseWriter, r *http.Request) (string, error) {
	if token, ok := csrfCookie(r); ok {
		return token, nil
	}
	if len(r.CookiesNamed(CSRFCookie)) > 1 {
		return "", csrfError()
	}
	return RotateCSRF(w), nil
}

// RotateCSRF replaces the token after a privilege change.
func RotateCSRF(w http.ResponseWriter) string {
	token := randomToken(csrfBytes)
	setCSRFCookie(w, token, 0)
	return token
}

// ClearCSRF expires the token after logout.
func ClearCSRF(w http.ResponseWriter) { setCSRFCookie(w, "", -1) }

func setCSRFCookie(w http.ResponseWriter, token string, maxAge int) {
	cookie := &http.Cookie{Name: CSRFCookie, Value: token, Path: "/", Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: maxAge}
	if maxAge < 0 {
		cookie.Expires = time.Unix(1, 0)
	}
	http.SetCookie(w, cookie)
	w.Header().Set("Cache-Control", "private, no-store")
}

func csrfCookieAndHeader(r *http.Request) (cookie string, header bool, err *Failure) {
	token, ok := csrfCookie(r)
	if !ok {
		return "", false, csrfError()
	}
	headers := r.Header.Values(CSRFHeader)
	if len(headers) == 0 {
		return token, false, nil
	}
	if len(headers) != 1 || !validToken(headers[0]) || subtle.ConstantTimeCompare([]byte(token), []byte(headers[0])) != 1 {
		return "", false, csrfError()
	}
	return token, true, nil
}

func verifyCSRFField(cookie string, header bool, values []string) *Failure {
	if len(values) == 0 && header {
		return nil
	}
	if len(values) != 1 || !validToken(values[0]) || subtle.ConstantTimeCompare([]byte(cookie), []byte(values[0])) != 1 {
		return csrfError()
	}
	return nil
}

// CheckCSRF verifies the token header and cookie of a fetch-based action.
// For a native form use ParseForm, which accepts the escaped token field.
func CheckCSRF(r *http.Request) error {
	if err := sameOrigin(r, true); err != nil {
		return err
	}
	_, header, err := csrfCookieAndHeader(r)
	if err != nil {
		return err
	}
	if !header {
		return csrfError()
	}
	return nil
}
