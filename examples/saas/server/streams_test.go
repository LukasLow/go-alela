//go:build alela

package routes

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPulsLiveMutationRefreshAndRevocation(t *testing.T) {
	h := testPulsRouter(newPulsStore())
	token := testPulsAppLogin(t, h, "atelier")
	server := httptest.NewServer(h)
	defer server.Close()
	client := &http.Client{Timeout: 4 * time.Second}

	r, err := http.NewRequest(http.MethodGet, server.URL+"/api/v1/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Authorization", "Bearer "+token)
	events, err := client.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer events.Body.Close()
	eventInput := bufio.NewReader(events.Body)
	sseInitial := readPulsEvent(t, eventInput)
	if events.StatusCode != 200 || sseInitial.Workspace != "atelier" || len(sseInitial.Monitors) != 6 {
		t.Fatal("wrong initial SSE snapshot")
	}

	host := strings.TrimPrefix(server.URL, "http://")
	socket, err := net.DialTimeout("tcp", host, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	if err := socket.SetDeadline(time.Now().Add(4 * time.Second)); err != nil {
		t.Fatal(err)
	}
	_, err = fmt.Fprintf(socket, "GET /api/v1/ws HTTP/1.1\r\nHost: %s\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\nAuthorization: Bearer %s\r\n\r\n", host, token)
	if err != nil {
		t.Fatal(err)
	}
	input := bufio.NewReader(socket)
	handshake, err := http.ReadResponse(input, &http.Request{Method: http.MethodGet})
	if err != nil || handshake.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("WebSocket upgrade failed: %v %v", handshake, err)
	}
	wsInitial := readPulsWS(t, input)
	if wsInitial.Revision != sseInitial.Revision || wsInitial.Workspace != sseInitial.Workspace {
		t.Fatal("initial transports disagree")
	}
	writePulsRefresh(t, socket)
	if refreshed := readPulsWS(t, input); refreshed.Revision != wsInitial.Revision {
		t.Fatal("refresh did not repeat the current snapshot")
	}

	w := testPulsCall(h, "POST", "/api/v1/monitors", `{"name":"Live probe","url":"https://live.example"}`, token, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("mutation failed: %d %s", w.Code, w.Body)
	}
	sseUpdated := readPulsEvent(t, eventInput)
	wsUpdated := readPulsWS(t, input)
	if sseUpdated.Revision <= sseInitial.Revision || sseUpdated.Revision != wsUpdated.Revision ||
		len(sseUpdated.Monitors) != 7 || wsUpdated.Monitors[6].Name != "Live probe" {
		t.Fatalf("transports missed shared update: %+v %+v", sseUpdated, wsUpdated)
	}
	if w := testPulsCall(h, "DELETE", "/api/v1/session", "", token, nil); w.Code != 204 {
		t.Fatalf("logout failed: %d", w.Code)
	}
	if _, err := eventInput.ReadByte(); err != io.EOF {
		t.Errorf("SSE did not close after logout: %v", err)
	}
	if opcode, _ := readPulsFrame(t, input); opcode != 8 {
		t.Fatalf("WebSocket did not send Close after logout: opcode %d", opcode)
	}
}

func readPulsEvent(t *testing.T, input *bufio.Reader) pulsSnapshot {
	t.Helper()
	var event string
	var snapshot pulsSnapshot
	for {
		line, err := input.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		line = strings.TrimSuffix(line, "\n")
		if line == "" && event == "snapshot" && snapshot.Workspace != "" {
			return snapshot
		}
		if value, ok := strings.CutPrefix(line, "event: "); ok {
			event = value
		}
		if value, ok := strings.CutPrefix(line, "data: "); ok && event == "snapshot" {
			if err := json.Unmarshal([]byte(value), &snapshot); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func readPulsFrame(t *testing.T, input *bufio.Reader) (byte, []byte) {
	t.Helper()
	var header [2]byte
	if _, err := io.ReadFull(input, header[:]); err != nil {
		t.Fatal(err)
	}
	if header[0]&128 == 0 || header[1]&128 != 0 {
		t.Fatalf("unexpected server frame header %v", header)
	}
	size := uint64(header[1])
	switch size {
	case 126:
		var extension [2]byte
		if _, err := io.ReadFull(input, extension[:]); err != nil {
			t.Fatal(err)
		}
		size = uint64(binary.BigEndian.Uint16(extension[:]))
	case 127:
		var extension [8]byte
		if _, err := io.ReadFull(input, extension[:]); err != nil {
			t.Fatal(err)
		}
		size = binary.BigEndian.Uint64(extension[:])
	}
	if size > 1<<20 {
		t.Fatalf("unexpected live frame size %d", size)
	}
	body := make([]byte, int(size))
	if _, err := io.ReadFull(input, body); err != nil {
		t.Fatal(err)
	}
	return header[0] & 15, body
}

func readPulsWS(t *testing.T, input *bufio.Reader) pulsSnapshot {
	t.Helper()
	code, body := readPulsFrame(t, input)
	var snapshot pulsSnapshot
	if err := json.Unmarshal(body, &snapshot); err != nil || code != 1 {
		t.Fatalf("invalid WS snapshot: %d %s", code, body)
	}
	return snapshot
}

func writePulsRefresh(t *testing.T, socket net.Conn) {
	t.Helper()
	message := []byte(`{"type":"refresh"}`)
	mask := []byte{7, 9, 8, 2}
	for i := range message {
		message[i] ^= mask[i%4]
	}
	frame := append([]byte{129, 128 | byte(len(message))}, mask...)
	if _, err := socket.Write(append(frame, message...)); err != nil {
		t.Fatal(err)
	}
}
