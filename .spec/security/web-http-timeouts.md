# HTTP read deadlines and slow requests

Status: Partial

Slow request headers, slow bodies, or blocked response writes can tie up connection resources.

## Current behavior

The generated server sets read-header, request-read, and idle timeouts. The profile bounds request bodies, including streams read by application handlers. SSE and WebSocket writers set their own deadlines. General write timeouts are an application or ingress setting. [Server timeouts](../../pkg/web/server.go), [request limit](../../pkg/security/profile.go), [SSE writes](../../pkg/live/sse.go), [WebSocket writes](../../pkg/live/ws_conn.go)

## Release decision

Set ingress limits and connection budgets appropriate to the deployment. Set deadlines for custom streams and keep intended long-lived connections working.

## Verification

Verify oversized-body rejection with `go test ./pkg/security -run TestOriginHostAndBodyGuards`. In staging, confirm a deliberately slow benign request times out without affecting a legitimate stream.
