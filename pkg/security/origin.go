package security

import (
	"net"
	"net/http"
	"net/url"
	"strings"
	"unicode"
)

func deniedOrigin() *Failure {
	return newFailure(http.StatusForbidden, "security/cross-origin", "The request origin is not allowed.")
}

func sameOrigin(r *http.Request, require bool) *Failure {
	if !require && (r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions) &&
		!webSocketUpgrade(r.Header["Upgrade"]) {
		return nil
	}
	fetch := r.Header.Values("Sec-Fetch-Site")
	if len(fetch) > 1 || len(fetch) == 1 && fetch[0] != "same-origin" && fetch[0] != "none" {
		return deniedOrigin()
	}
	origins := r.Header.Values("Origin")
	if len(origins) == 0 && !require {
		return nil
	}
	if len(origins) != 1 {
		return deniedOrigin()
	}
	origin, err := url.Parse(origins[0])
	if err != nil || origin.User != nil || origin.Hostname() == "" || origin.Path != "" ||
		origin.RawQuery != "" || origin.ForceQuery || strings.Contains(origins[0], "#") {
		return deniedOrigin()
	}
	scheme := "http"
	policy, _ := r.Context().Value(profileKey{}).(*requestPolicy)
	if r.TLS != nil || policy != nil && policy.https {
		scheme = "https"
	}
	source := authority(origin.Host, scheme)
	if origin.Scheme != scheme || source == "" || !strings.EqualFold(source, authority(r.Host, scheme)) {
		return deniedOrigin()
	}
	return nil
}

func webSocketUpgrade(values []string) bool {
	for _, value := range values {
		for part := range strings.SplitSeq(value, ",") {
			if strings.EqualFold(strings.Trim(part, " \t"), "websocket") {
				return true
			}
		}
	}
	return false
}

func authority(host, scheme string) string {
	if name, port, err := net.SplitHostPort(host); err == nil {
		if p, ok := decimalPort(port); ok && (p == 80 && scheme == "http" || p == 443 && scheme == "https") {
			return strings.TrimSuffix(host, ":"+port)
		} else if name == "" || !ok {
			return ""
		}
	}
	return host
}

func normalizedHost(host string) string {
	if hostname, _, err := net.SplitHostPort(host); err == nil {
		host = hostname
	}
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	return strings.TrimSuffix(strings.ToLower(host), ".")
}

func hostAllowed(host string, hosts []string) bool {
	host = normalizedHost(host)
	if host == "" {
		return false
	}
	for _, pattern := range hosts {
		pattern = normalizedHost(pattern)
		if pattern == host {
			return true
		}
		if after, ok := strings.CutPrefix(pattern, "*."); ok {
			label, match := strings.CutSuffix(host, "."+after)
			if match && label != "" && !strings.Contains(label, ".") {
				return true
			}
		}
	}
	return false
}

// SafeRedirect permits origin-relative paths and HTTPS destinations whose
// complete authority is explicitly allowed. Validate user-controlled redirect
// targets before passing them to http.Redirect.
func SafeRedirect(target string, authorities ...string) bool {
	if strings.ContainsRune(target, '\\') || strings.IndexFunc(target, unicode.IsControl) >= 0 {
		return false
	}
	parsed, err := url.Parse(target)
	if err != nil || parsed.User != nil || parsed.Opaque != "" {
		return false
	}
	if strings.ContainsRune(parsed.Path, '\\') || strings.IndexFunc(parsed.Path, unicode.IsControl) >= 0 {
		return false
	}
	if parsed.Host == "" && parsed.Scheme == "" {
		return strings.HasPrefix(target, "/") && !strings.HasPrefix(parsed.Path, "//") && !strings.HasPrefix(target, "//")
	}
	if parsed.Scheme != "https" || parsed.Hostname() == "" {
		return false
	}
	for _, allowed := range authorities {
		if strings.EqualFold(parsed.Host, allowed) {
			return true
		}
	}
	return false
}

// CheckOrigin requires an explicit matching Origin, including behind a trusted
// TLS terminator configured through Options.BehindTLSProxy.
func CheckOrigin(r *http.Request) error {
	if err := sameOrigin(r, true); err != nil {
		return err
	}
	return nil
}
