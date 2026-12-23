# Reconnect and state recovery

Status: Partial

Disconnected users need a clear connection state and consistent data when they resume.

## Current behavior

Store streams send an initial snapshot. Puls reconnects with a fresh monitor snapshot and supports WebSocket and SSE. EventReader parses IDs and retry delays. No durable replay log is provided.

[pkg/live/events.go](../../pkg/live/events.go) · [pkg/live/store.go](../../pkg/live/store.go) · [examples/saas/static/puls.js](../../examples/saas/static/puls.js)

## Release decision

Choose snapshot or replay semantics and define handling for out-of-order state, logout, offline actions and stale revisions.

## Verification

Drop a connection during two changes. Restore it using a different transport and compare state to GET. A revoked session must not resume.
