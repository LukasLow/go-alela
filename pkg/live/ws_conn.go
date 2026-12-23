package live

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

// MaxMessageBytes is the largest WebSocket message, including all fragments.
const MaxMessageBytes = 1 << 20

const (
	wsWriteTimeout = 5 * time.Second
	wsCloseTimeout = time.Second

	wsContinuation = 0
	wsClose        = 8
	wsPing         = 9
	wsPong         = 10
)

// MessageType identifies a WebSocket data message.
type MessageType byte

const (
	// TextMessage contains UTF-8 data.
	TextMessage MessageType = 1
	// BinaryMessage contains arbitrary bytes.
	BinaryMessage MessageType = 2
)

var (
	// ErrWSClosed indicates that the connection is closing or closed.
	ErrWSClosed = errors.New("live: WebSocket closed")
	// ErrWSProtocol indicates malformed WebSocket framing.
	ErrWSProtocol = errors.New("live: WebSocket protocol error")
	// ErrWSInvalidText indicates invalid UTF-8 in text or a close reason.
	ErrWSInvalidText = errors.New("live: WebSocket invalid UTF-8")
	// ErrWSMessageTooLarge indicates that the message exceeds MaxMessageBytes.
	ErrWSMessageTooLarge = errors.New("live: WebSocket message exceeds the limit")
	// ErrWSBinaryMessage indicates that Read encountered a binary message.
	ErrWSBinaryMessage = errors.New("live: WebSocket expected a text message")
)

// CloseError reports a valid WebSocket close received from the peer. Code is
// zero if the peer omitted a status code.
type CloseError struct {
	Code   uint16
	Reason string
}

func (e *CloseError) Error() string {
	return fmt.Sprintf("live: WebSocket peer closed (code %d)", e.Code)
}

func (e *CloseError) Unwrap() error { return ErrWSClosed }

// Conn is an upgraded server WebSocket. Use ReadMessage to handle binary
// messages. Writes can run concurrently with reads and with other writes.
// Keep reading while connected to handle control frames, including peer Pings.
type Conn struct {
	socket  net.Conn
	input   *bufio.Reader
	readMu  sync.Mutex
	writeMu sync.Mutex
	closing atomic.Bool
	stopped sync.Once
	done    chan struct{}
}

func newWSConn(socket net.Conn, input *bufio.Reader) *Conn {
	return &Conn{socket: socket, input: input, done: make(chan struct{})}
}

// SetReadDeadline sets the deadline for current and future reads. A zero
// deadline clears it. Read errors, including expiration of this deadline, end
// the connection. Close applies a separate deadline for the closing handshake.
func (c *Conn) SetReadDeadline(deadline time.Time) error {
	return c.socket.SetReadDeadline(deadline)
}

// Read returns the next UTF-8 text message. A binary message is consumed and
// reported as ErrWSBinaryMessage. Controls are handled while reading.
func (c *Conn) Read() ([]byte, error) {
	kind, data, err := c.ReadMessage()
	if err != nil {
		return nil, err
	}
	if kind != TextMessage {
		return nil, ErrWSBinaryMessage
	}
	return data, nil
}

// ReadMessage returns the next complete text or binary message. It responds
// to Ping and Close frames and discards Pong frames along the way.
func (c *Conn) ReadMessage() (MessageType, []byte, error) {
	c.readMu.Lock()
	defer c.readMu.Unlock()
	return c.readMessage()
}

func (c *Conn) readMessage() (MessageType, []byte, error) {
	var kind MessageType
	var message []byte
	for {
		select {
		case <-c.done:
			return 0, nil, ErrWSClosed
		default:
		}
		f, err := c.readFrame(kind != 0, MaxMessageBytes-len(message))
		if err != nil {
			switch {
			case errors.Is(err, ErrWSProtocol):
				c.fail(1002)
			case errors.Is(err, ErrWSMessageTooLarge):
				c.fail(1009)
			default:
				c.stop()
			}
			return 0, nil, err
		}
		switch f.op {
		case wsClose:
			return 0, nil, c.receiveClose(f.data)
		case wsPing:
			if err := c.writeFrame(wsPong, f.data); err != nil && !errors.Is(err, ErrWSClosed) {
				return 0, nil, err
			}
			continue
		case wsPong:
			continue
		case wsContinuation:
			message = append(message, f.data...)
		default:
			kind, message = MessageType(f.op), f.data
		}
		if f.final {
			if kind == TextMessage && !utf8.Valid(message) {
				c.fail(1007)
				return 0, nil, ErrWSInvalidText
			}
			if !c.closing.Load() {
				return kind, message, nil
			}
			kind, message = 0, nil
		}
	}
}

// Write sends a complete UTF-8 text message.
func (c *Conn) Write(data []byte) error {
	return c.WriteMessage(TextMessage, data)
}

// WriteMessage sends a complete text or binary message.
func (c *Conn) WriteMessage(kind MessageType, data []byte) error {
	if kind != TextMessage && kind != BinaryMessage {
		return ErrWSProtocol
	}
	if len(data) > MaxMessageBytes {
		return ErrWSMessageTooLarge
	}
	if kind == TextMessage && !utf8.Valid(data) {
		return ErrWSInvalidText
	}
	return c.writeFrame(byte(kind), data)
}

// Ping sends a Ping with no application data.
func (c *Conn) Ping() error {
	return c.writeFrame(wsPing, nil)
}

// Close initiates a normal closing handshake. The connection closes when the
// peer acknowledges or the close deadline elapses. It is safe to call twice.
func (c *Conn) Close() error {
	var payload [2]byte
	binary.BigEndian.PutUint16(payload[:], 1000)
	sent, err := c.sendClose(payload[:])
	if err != nil || !sent {
		return err
	}
	// A timer closes the underlying socket even if no application is reading,
	// or if a caller changes a read deadline while closure is in progress.
	c.socket.SetReadDeadline(time.Now().Add(wsCloseTimeout))
	timer := time.AfterFunc(wsCloseTimeout, c.stop)
	go func() {
		defer timer.Stop()
		defer c.stop()
		c.ReadMessage()
	}()
	return nil
}

func (c *Conn) receiveClose(payload []byte) error {
	peer := &CloseError{}
	if len(payload) == 1 {
		c.fail(1002)
		return ErrWSProtocol
	}
	if len(payload) >= 2 {
		peer.Code = binary.BigEndian.Uint16(payload[:2])
		if !validCloseCode(peer.Code) {
			c.fail(1002)
			return ErrWSProtocol
		}
		if !utf8.Valid(payload[2:]) {
			c.fail(1007)
			return ErrWSInvalidText
		}
		peer.Reason = string(payload[2:])
	}
	c.sendClose(payload)
	c.stop()
	return peer
}

func validCloseCode(code uint16) bool {
	switch code {
	case 1000, 1001, 1002, 1003, 1007, 1008, 1009, 1010, 1011, 1012, 1013, 1014:
		return true
	}
	return code >= 3000 && code <= 4999
}

func (c *Conn) fail(code uint16) {
	var payload [2]byte
	binary.BigEndian.PutUint16(payload[:], code)
	c.sendClose(payload[:])
	c.stop()
}

func (c *Conn) stop() {
	c.stopped.Do(func() {
		close(c.done)
		c.socket.Close()
	})
}

func (c *Conn) sendClose(data []byte) (bool, error) {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	select {
	case <-c.done:
		return false, nil
	default:
	}
	if c.closing.Swap(true) {
		return false, nil
	}
	return true, c.writeLocked(wsClose, data, wsCloseTimeout)
}

func (c *Conn) writeFrame(op byte, data []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	select {
	case <-c.done:
		return ErrWSClosed
	default:
	}
	if c.closing.Load() && op != wsPong {
		return ErrWSClosed
	}
	return c.writeLocked(op, data, wsWriteTimeout)
}

func (c *Conn) writeLocked(op byte, data []byte, timeout time.Duration) error {
	if err := c.socket.SetWriteDeadline(time.Now().Add(timeout)); err != nil {
		c.stop()
		return err
	}
	defer c.socket.SetWriteDeadline(time.Time{})

	var header [10]byte
	header[0] = 0x80 | op
	size := len(data)
	n := 2
	switch {
	case size < 126:
		header[1] = byte(size)
	case size <= 65535:
		header[1] = 126
		binary.BigEndian.PutUint16(header[2:4], uint16(size))
		n = 4
	default:
		header[1] = 127
		binary.BigEndian.PutUint64(header[2:10], uint64(size))
		n = 10
	}
	buffers := net.Buffers{header[:n], data}
	written, err := buffers.WriteTo(c.socket)
	if err == nil && written != int64(n+size) {
		err = io.ErrShortWrite
	}
	if err != nil {
		c.stop()
	}
	return err
}
