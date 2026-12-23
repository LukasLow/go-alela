package live

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LukasLow/go-alela/pkg/security"
)

const sampleChallenge = "dGhlIHNhbXBsZSBub25jZQ=="
const sampleAccept = "s3pPLMBiTxaQ9kYGzzhZRbK+xOo="

func handshake(t *testing.T, server *httptest.Server, extra, pipelined string) (net.Conn, *bufio.Reader, *http.Response) {
	t.Helper()
	host := strings.TrimPrefix(server.URL, "http://")
	socket, err := net.DialTimeout("tcp", host, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { socket.Close() })
	if err := socket.SetDeadline(time.Now().Add(4 * time.Second)); err != nil {
		t.Fatal(err)
	}
	request := "GET /ws HTTP/1.1\r\nHost: " + host + "\r\nConnection: keep-alive, uPgRaDe\r\nUpgrade: WebSocket\r\n" +
		"Sec-WebSocket-Version: 13\r\nSec-WebSocket-Key: " + sampleChallenge + "\r\n" + extra + "\r\n" + pipelined
	if _, err := io.WriteString(socket, request); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(socket)
	response, err := http.ReadResponse(reader, nil)
	if err != nil {
		t.Fatal(err)
	}
	return socket, reader, response
}

func TestWebSocketHTTPHandshake(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := Upgrade(w, r)
		if err == nil {
			conn.Close()
		}
	})
	for _, test := range []struct {
		name  string
		extra func(host string) string
		proxy bool
		want  int
	}{
		{"same-origin", func(host string) string { return "Origin: http://" + host + "\r\n" }, false, 101},
		{"https-proxy", func(host string) string { return "Origin: https://" + host + "\r\n" }, true, 101},
		{"anonymous client", func(string) string { return "" }, false, 101},
		{"native Bearer", func(string) string { return "Cookie: session=opaque\r\nAuthorization: Bearer opaque\r\n" }, false, 101},
		{"session needs origin", func(string) string { return "Cookie: session=opaque\r\n" }, false, 403},
		{"Fetch metadata needs origin", func(string) string { return "Sec-Fetch-Mode: websocket\r\n" }, false, 403},
		{"different origin", func(string) string { return "Origin: https://elsewhere.test\r\n" }, false, 403},
		{"proxy scheme mismatch", func(host string) string { return "Origin: http://" + host + "\r\n" }, true, 403},
		{"multiple origins", func(host string) string { return "Origin: http://" + host + "\r\nOrigin: http://" + host + "\r\n" }, false, 403},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(security.Wrap(handler, security.Options{BehindTLSProxy: test.proxy}))
			defer server.Close()
			host := strings.TrimPrefix(server.URL, "http://")
			_, _, response := handshake(t, server, test.extra(host), "")
			defer response.Body.Close()
			if response.StatusCode != test.want {
				t.Fatalf("status %d, want %d", response.StatusCode, test.want)
			}
			if test.want == 101 && (response.Header.Get("Sec-WebSocket-Accept") != sampleAccept ||
				!headerHasToken(response.Header, "Connection", "upgrade") ||
				!headerHasToken(response.Header, "Upgrade", "websocket")) {
				t.Fatalf("invalid upgrade response: %v", response.Header)
			}
		})
	}
}

func TestWebSocketRejectsMalformedHandshake(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*http.Request)
		want   int
	}{
		{"method", func(r *http.Request) { r.Method = "POST" }, 405},
		{"protocol", func(r *http.Request) { r.ProtoMajor = 2 }, 400},
		{"body", func(r *http.Request) { r.ContentLength = 1 }, 400},
		{"chunked", func(r *http.Request) { r.TransferEncoding = []string{"chunked"} }, 400},
		{"no Upgrade", func(r *http.Request) { r.Header.Del("Upgrade") }, 400},
		{"wrong Connection token", func(r *http.Request) { r.Header.Set("Connection", "not-upgrade") }, 400},
		{"missing version", func(r *http.Request) { r.Header.Del("Sec-WebSocket-Version") }, 400},
		{"unsupported version", func(r *http.Request) { r.Header.Set("Sec-WebSocket-Version", "12") }, 426},
		{"missing key", func(r *http.Request) { r.Header.Del("Sec-WebSocket-Key") }, 400},
		{"short key", func(r *http.Request) { r.Header.Set("Sec-WebSocket-Key", "YQ==") }, 400},
		{"duplicate keys", func(r *http.Request) { r.Header.Add("Sec-WebSocket-Key", sampleChallenge) }, 400},
		{"noncanonical key", func(r *http.Request) { r.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZR==") }, 400},
		{"cannot hijack", func(*http.Request) {}, 500},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "http://localhost/ws", nil)
			request.Header.Set("Connection", "Upgrade")
			request.Header.Set("Upgrade", "websocket")
			request.Header.Set("Sec-WebSocket-Version", "13")
			request.Header.Set("Sec-WebSocket-Key", sampleChallenge)
			test.mutate(request)
			recorder := httptest.NewRecorder()
			conn, err := Upgrade(recorder, request)
			if err == nil || conn != nil || recorder.Code != test.want {
				t.Fatalf("upgrade returned %v, %v, HTTP %d", conn, err, recorder.Code)
			}
			if test.want == 426 && recorder.Header().Get("Sec-WebSocket-Version") != "13" {
				t.Fatal("version refusal omitted supported version")
			}
		})
	}
}

type testFrame struct {
	op   byte
	data []byte
}

func maskedFrame(op byte, final bool, data []byte) []byte {
	frame := []byte{op}
	if final {
		frame[0] |= 0x80
	}
	switch {
	case len(data) < 126:
		frame = append(frame, 0x80|byte(len(data)))
	case len(data) <= 65535:
		frame = append(frame, 0x80|126)
		frame = binary.BigEndian.AppendUint16(frame, uint16(len(data)))
	default:
		frame = append(frame, 0x80|127)
		frame = binary.BigEndian.AppendUint64(frame, uint64(len(data)))
	}
	mask := [4]byte{0x19, 0x42, 0x75, 0xa2}
	frame = append(frame, mask[:]...)
	for i, b := range data {
		frame = append(frame, b^mask[i&3])
	}
	return frame
}

func readServerFrame(t *testing.T, reader io.Reader) testFrame {
	t.Helper()
	var raw [8]byte
	if _, err := io.ReadFull(reader, raw[:2]); err != nil {
		t.Fatal(err)
	}
	if raw[0]&0xf0 != 0x80 || raw[1]&0x80 != 0 {
		t.Fatalf("unexpected server frame header: %x", raw[:2])
	}
	opcode, length := raw[0]&15, int(raw[1])
	sizeBytes := 0
	if length == 126 {
		sizeBytes = 2
	} else if length == 127 {
		sizeBytes = 8
	}
	if sizeBytes != 0 {
		if _, err := io.ReadFull(reader, raw[:sizeBytes]); err != nil {
			t.Fatal(err)
		}
		if sizeBytes == 2 {
			length = int(binary.BigEndian.Uint16(raw[:2]))
		} else {
			length = int(binary.BigEndian.Uint64(raw[:8]))
		}
	}
	data := make([]byte, length)
	if _, err := io.ReadFull(reader, data); err != nil {
		t.Fatal(err)
	}
	return testFrame{opcode, data}
}

func TestWebSocketFragmentationControlAndBinary(t *testing.T) {
	errorsCh := make(chan error, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := Upgrade(w, r)
		if err == nil {
			payload, readErr := conn.Read()
			switch {
			case readErr != nil:
				err = readErr
			case string(payload) != "banané":
				err = fmt.Errorf("unexpected payload %q", payload)
			default:
				err = conn.Write(payload)
			}
			if err == nil {
				kind, data, readErr := conn.ReadMessage()
				if readErr != nil {
					err = readErr
				} else if kind != BinaryMessage || len(data) != 65536 || data[len(data)-1] != 255 {
					err = errors.New("invalid binary message")
				} else {
					err = conn.WriteMessage(BinaryMessage, data)
				}
			}
			if err == nil {
				err = conn.Ping()
			}
			if err == nil {
				var closed *CloseError
				if _, readErr := conn.Read(); !errors.As(readErr, &closed) || closed.Code != 1000 || closed.Reason != "bye" {
					err = fmt.Errorf("invalid close: %v", readErr)
				}
			}
			conn.Close()
		}
		errorsCh <- err
	}))
	defer server.Close()
	socket, reader, response := handshake(t, server, "", string(maskedFrame(byte(TextMessage), false, []byte("banan\xc3"))))
	if response.StatusCode != 101 {
		t.Fatalf("status %d", response.StatusCode)
	}
	send := func(frame []byte) {
		t.Helper()
		if _, err := socket.Write(frame); err != nil {
			t.Fatal(err)
		}
	}
	send(maskedFrame(wsPing, true, []byte("pulse")))
	if got := readServerFrame(t, reader); got.op != wsPong || string(got.data) != "pulse" {
		t.Fatalf("pong = %+v", got)
	}
	send(maskedFrame(wsContinuation, true, []byte("\xa9")))
	if got := readServerFrame(t, reader); got.op != byte(TextMessage) || string(got.data) != "banané" {
		t.Fatalf("echo = %+v", got)
	}
	binaryPayload := bytes.Repeat([]byte{255}, 65536)
	send(maskedFrame(byte(BinaryMessage), true, binaryPayload))
	if got := readServerFrame(t, reader); got.op != byte(BinaryMessage) || !bytes.Equal(got.data, binaryPayload) {
		t.Fatal("binary reply differed")
	}
	if got := readServerFrame(t, reader); got.op != wsPing || len(got.data) != 0 {
		t.Fatalf("unexpected ping: %+v", got)
	}
	send(maskedFrame(wsPong, true, nil))
	closePayload := append(binary.BigEndian.AppendUint16(nil, 1000), "bye"...)
	send(maskedFrame(wsClose, true, closePayload))
	if got := readServerFrame(t, reader); got.op != wsClose || !bytes.Equal(got.data, closePayload) {
		t.Fatalf("close echo = %+v", got)
	}
	if err := <-errorsCh; err != nil {
		t.Fatal(err)
	}
}

func TestWebSocketRejectsBadFrames(t *testing.T) {
	first := maskedFrame(byte(TextMessage), false, bytes.Repeat([]byte{'a'}, MaxMessageBytes))
	lengthOverLimit := binary.BigEndian.AppendUint64([]byte{0x82, 0xff}, MaxMessageBytes+1)
	for _, test := range []struct {
		name string
		wire []byte
		code uint16
		err  error
	}{
		{"unmasked", []byte{0x81, 0x00}, 1002, ErrWSProtocol},
		{"reserved bits", []byte{0xc1, 0x80}, 1002, ErrWSProtocol},
		{"reserved opcode", []byte{0x83, 0x80}, 1002, ErrWSProtocol},
		{"nonminimal length", []byte{0x81, 0xfe, 0, 7}, 1002, ErrWSProtocol},
		{"high bit of 64-bit length", binary.BigEndian.AppendUint64([]byte{0x82, 0xff}, 1<<63), 1002, ErrWSProtocol},
		{"stray continuation", maskedFrame(wsContinuation, true, nil), 1002, ErrWSProtocol},
		{"fragmented control", maskedFrame(wsPing, false, nil), 1002, ErrWSProtocol},
		{"oversized control", maskedFrame(wsPing, true, make([]byte, 126)), 1002, ErrWSProtocol},
		{"oversized frame", lengthOverLimit, 1009, ErrWSMessageTooLarge},
		{"oversized message", append(first, maskedFrame(wsContinuation, true, []byte{'b'})...), 1009, ErrWSMessageTooLarge},
		{"invalid text", maskedFrame(byte(TextMessage), true, []byte{0xff}), 1007, ErrWSInvalidText},
		{"close status truncated", maskedFrame(wsClose, true, []byte{0xff}), 1002, ErrWSProtocol},
		{"reserved close status", maskedFrame(wsClose, true, binary.BigEndian.AppendUint16(nil, 1006)), 1002, ErrWSProtocol},
		{"invalid close text", maskedFrame(wsClose, true, append(binary.BigEndian.AppendUint16(nil, 1000), 0xff)), 1007, ErrWSInvalidText},
	} {
		t.Run(test.name, func(t *testing.T) {
			result := make(chan error, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := Upgrade(w, r)
				if err == nil {
					_, err = conn.Read()
				}
				result <- err
			}))
			defer server.Close()
			socket, reader, _ := handshake(t, server, "", "")
			if _, err := socket.Write(test.wire); err != nil {
				t.Fatal(err)
			}
			got := readServerFrame(t, reader)
			if got.op != wsClose || len(got.data) != 2 || binary.BigEndian.Uint16(got.data) != test.code {
				t.Fatalf("close = %+v, want %d", got, test.code)
			}
			if err := <-result; !errors.Is(err, test.err) {
				t.Fatalf("read returned %v, want %v", err, test.err)
			}
		})
	}
}

func TestWebSocketConcurrentWritesAndCloseDeadline(t *testing.T) {
	results := make(chan error, 12)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := Upgrade(w, r)
		if err != nil {
			results <- err
			return
		}
		var workers sync.WaitGroup
		for i := range 12 {
			workers.Go(func() {
				results <- conn.Write([]byte(fmt.Sprintf("%02d:%s", i, strings.Repeat(string(byte('a'+i)), 200))))
			})
		}
		workers.Wait()
		conn.Close()
		conn.Close()
	}))
	defer server.Close()
	_, reader, _ := handshake(t, server, "", "")
	seen := map[string]bool{}
	for range 12 {
		frame := readServerFrame(t, reader)
		id, content, ok := strings.Cut(string(frame.data), ":")
		if frame.op != byte(TextMessage) || !ok || seen[id] || len(content) != 200 || strings.Repeat(content[:1], 200) != content {
			t.Fatalf("invalid concurrent frame: %q", frame.data)
		}
		seen[id] = true
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	closed := readServerFrame(t, reader)
	if closed.op != wsClose || len(closed.data) != 2 || binary.BigEndian.Uint16(closed.data) != 1000 {
		t.Fatalf("normal close = %+v", closed)
	}
	// Deliberately omit a close acknowledgment. The server must force close.
	if _, err := reader.ReadByte(); !errors.Is(err, io.EOF) {
		t.Fatalf("connection stayed open: %v", err)
	}
}
