package live

import (
	"encoding/binary"
	"io"
)

type wsFrame struct {
	op    byte
	final bool
	data  []byte
}

func (c *Conn) readFrame(fragmented bool, remaining int) (wsFrame, error) {
	var header [8]byte
	if _, err := io.ReadFull(c.input, header[:2]); err != nil {
		return wsFrame{}, err
	}
	frame := wsFrame{op: header[0] & 15, final: header[0]&0x80 != 0}
	if header[0]&0x70 != 0 || header[1]&0x80 == 0 {
		return wsFrame{}, ErrWSProtocol
	}
	length := uint64(header[1] & 127)
	switch frame.op {
	case wsClose, wsPing, wsPong:
		if !frame.final || length > 125 {
			return wsFrame{}, ErrWSProtocol
		}
	case wsContinuation:
		if !fragmented {
			return wsFrame{}, ErrWSProtocol
		}
	case byte(TextMessage), byte(BinaryMessage):
		if fragmented {
			return wsFrame{}, ErrWSProtocol
		}
	default:
		return wsFrame{}, ErrWSProtocol
	}
	switch length {
	case 126:
		if _, err := io.ReadFull(c.input, header[:2]); err != nil {
			return wsFrame{}, err
		}
		length = uint64(binary.BigEndian.Uint16(header[:2]))
		if length < 126 {
			return wsFrame{}, ErrWSProtocol
		}
	case 127:
		if _, err := io.ReadFull(c.input, header[:8]); err != nil {
			return wsFrame{}, err
		}
		length = binary.BigEndian.Uint64(header[:8])
		if length <= 65535 || length>>63 != 0 {
			return wsFrame{}, ErrWSProtocol
		}
	}
	if frame.op < wsClose && length > uint64(remaining) {
		return wsFrame{}, ErrWSMessageTooLarge
	}
	var mask [4]byte
	if _, err := io.ReadFull(c.input, mask[:]); err != nil {
		return wsFrame{}, err
	}
	frame.data = make([]byte, int(length))
	if _, err := io.ReadFull(c.input, frame.data); err != nil {
		return wsFrame{}, err
	}
	for i := range frame.data {
		frame.data[i] ^= mask[i&3]
	}
	return frame, nil
}
