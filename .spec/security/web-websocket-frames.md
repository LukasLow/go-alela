# WebSocket framing and connection lifetime

Status: Opt-in

Invalid, oversized, or stalled WebSocket messages can consume memory and leave long-lived connections open.

## Current behavior

The connection validates client masking, frame encoding, fragments, controls, and text UTF-8. It bounds complete messages at 1 MiB, serializes writes, and uses a timeout for a closing handshake. Applications can set read deadlines. [Frame parsing](../../pkg/live/ws_frame.go), [connection implementation](../../pkg/live/ws_conn.go)

## Release decision

Configure protocol-specific timeouts and keep reading to process control frames. Validate business message schemas and permissions independently.

## Verification

Verify with `go test -race ./pkg/live -run 'TestWebSocketFragmentationControlAndBinary|TestWebSocketRejectsBadFrames|TestWebSocketConcurrentWritesAndCloseDeadline'`.
