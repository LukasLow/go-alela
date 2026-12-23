# Server-sent-event framing and transport

Status: Opt-in

Unescaped event fields can modify SSE framing, and proxy buffering can delay or accumulate stream data.

## Current behavior

The writer validates UTF-8, rejects control separators in IDs and event names, emits each data line as an SSE data field, and flushes with a write deadline where supported. Its defaults avoid caching and signal compatible proxies to disable buffering. [SSE writer](../../pkg/live/sse.go), [event parser](../../pkg/live/events.go)

## Release decision

Keep stream writes serialized, react to request cancellation, and configure ingress buffering and idle timeouts for the transport.

## Verification

Verify with `go test ./pkg/live -run 'TestEventFraming|TestEventDecoder'`. Open the stream through the actual proxy and check that separate events arrive as the server sends them.
