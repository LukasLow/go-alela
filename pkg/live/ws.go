package live

import (
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/LukasLow/go-alela/pkg/internal/shutdown"
	"github.com/LukasLow/go-alela/pkg/security"
)

const websocketGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

var errWebSocketHandshake = errors.New("live: invalid WebSocket handshake")

// Upgrade accepts an RFC 6455 WebSocket over HTTP/1.1. Authenticate and
// authorize the application request before upgrading. Origins are checked
// against the request, including the HTTPS context installed by security.Wrap.
// Without an Origin, the request must either present Bearer credentials or
// omit both cookies and Sec-Fetch-* metadata. The caller validates credentials.
//
// Rejected requests receive an HTTP error. Transport failures after hijacking
// close the connection. The caller owns a successful Conn and must close it.
// Upgrade offers no subprotocol or extension negotiation.
func Upgrade(w http.ResponseWriter, r *http.Request) (*Conn, error) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		return rejectWebSocket(w, http.StatusMethodNotAllowed)
	}
	if r.ProtoMajor != 1 || r.ProtoMinor != 1 || r.Host == "" ||
		r.ContentLength != 0 || len(r.TransferEncoding) != 0 ||
		!headerHasToken(r.Header, "Connection", "upgrade") ||
		!headerHasToken(r.Header, "Upgrade", "websocket") {
		return rejectWebSocket(w, http.StatusBadRequest)
	}
	versions := r.Header.Values("Sec-WebSocket-Version")
	if len(versions) != 1 {
		return rejectWebSocket(w, http.StatusBadRequest)
	}
	if strings.Trim(versions[0], " \t") != "13" {
		w.Header().Set("Sec-WebSocket-Version", "13")
		return rejectWebSocket(w, http.StatusUpgradeRequired)
	}
	keys := r.Header.Values("Sec-WebSocket-Key")
	if len(keys) != 1 {
		return rejectWebSocket(w, http.StatusBadRequest)
	}
	key := strings.Trim(keys[0], " \t")
	if len(key) != 24 || strings.ContainsAny(key, "\r\n") {
		return rejectWebSocket(w, http.StatusBadRequest)
	}
	decoded, err := base64.StdEncoding.Strict().DecodeString(key)
	if err != nil || len(decoded) != 16 {
		return rejectWebSocket(w, http.StatusBadRequest)
	}
	if len(r.Header.Values("Origin")) != 0 {
		if err := security.CheckOrigin(r); err != nil {
			security.WriteError(w, err)
			return nil, err
		}
	} else if !originlessWebSocket(r.Header) {
		return rejectWebSocket(w, http.StatusForbidden)
	}

	stopping, finish := shutdown.Register(r.Context())
	ready := false
	defer func() {
		if !ready {
			finish()
		}
	}()
	netConn, buffers, err := http.NewResponseController(w).Hijack()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return nil, fmt.Errorf("live: hijack WebSocket connection: %w", err)
	}
	defer func() {
		if !ready {
			netConn.Close()
		}
	}()
	if err := netConn.SetDeadline(time.Now().Add(wsWriteTimeout)); err != nil {
		return nil, err
	}
	// The protocol mandates this SHA-1 digest of the challenge. It authenticates
	// neither endpoint. Use TLS and the application's authentication separately.
	accept := sha1.Sum([]byte(key + websocketGUID))
	headers := w.Header().Clone()
	for _, name := range []string{"Content-Type", "Content-Length", "Transfer-Encoding", "Trailer", "Sec-WebSocket-Version", "Sec-WebSocket-Protocol", "Sec-WebSocket-Extensions"} {
		headers.Del(name)
	}
	headers.Set("Upgrade", "websocket")
	headers.Set("Connection", "Upgrade")
	headers.Set("Sec-WebSocket-Accept", base64.StdEncoding.EncodeToString(accept[:]))
	if _, err := buffers.WriteString("HTTP/1.1 101 Switching Protocols\r\n"); err != nil {
		return nil, err
	}
	if err := headers.Write(buffers); err != nil {
		return nil, err
	}
	if _, err := buffers.WriteString("\r\n"); err != nil {
		return nil, err
	}
	if err := buffers.Flush(); err != nil {
		return nil, err
	}
	if err := netConn.SetDeadline(time.Time{}); err != nil {
		return nil, err
	}
	ready = true
	conn := newWSConn(netConn, buffers.Reader)
	if stopping != nil {
		go func() {
			defer finish()
			select {
			case <-conn.done:
			case <-stopping:
				conn.Close()
				<-conn.done
			}
		}()
	}
	return conn, nil
}

func rejectWebSocket(w http.ResponseWriter, status int) (*Conn, error) {
	http.Error(w, http.StatusText(status), status)
	return nil, fmt.Errorf("%w: %s", errWebSocketHandshake, http.StatusText(status))
}

func headerHasToken(headers http.Header, name, token string) bool {
	found := false
	for _, line := range headers.Values(name) {
		for part := range strings.SplitSeq(line, ",") {
			part = strings.Trim(part, " \t")
			if part == "" {
				continue
			}
			protocol, version, hasVersion := strings.Cut(part, "/")
			if !httpToken(protocol) || hasVersion && (name != "Upgrade" || !httpToken(version)) {
				return false
			}
			found = found || strings.EqualFold(part, token)
		}
	}
	return found
}

func httpToken(value string) bool {
	if value == "" {
		return false
	}
	for i := range len(value) {
		b := value[i]
		if !(b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' ||
			strings.IndexByte("!#$%&'*+-.^`_|~", b) >= 0) {
			return false
		}
	}
	return true
}

func originlessWebSocket(headers http.Header) bool {
	if values := headers.Values("Authorization"); len(values) == 1 {
		if scheme, credentials, ok := strings.Cut(strings.TrimSpace(values[0]), " "); ok && strings.EqualFold(scheme, "Bearer") && strings.TrimSpace(credentials) != "" {
			return true
		}
	}
	if len(headers.Values("Cookie")) != 0 {
		return false
	}
	for name := range headers {
		if strings.HasPrefix(strings.ToLower(name), "sec-fetch-") {
			return false
		}
	}
	return true
}
