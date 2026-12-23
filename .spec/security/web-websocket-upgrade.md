# WebSocket handshake and same-origin policy

Status: Opt-in

Cross-site WebSocket initiation can attach cookies and expose a live authenticated channel if an upgrade accepts the wrong origin.

## Current behavior

`live.Upgrade` validates the HTTP/1.1 handshake and checks supplied browser origins using the security profile. An originless request needs Bearer credentials or must omit cookies and Sec-Fetch metadata. The caller must validate any credentials before the upgrade. [Handshake](../../pkg/live/ws.go), [origin policy](../../pkg/security/origin.go)

## Release decision

Use WSS publicly. Authorize the requested channel before upgrade and choose which native clients may connect.

## Verification

Verify with `go test ./pkg/live -run 'TestWebSocketHTTPHandshake|TestWebSocketRejectsMalformedHandshake'`. Repeat the accepted and rejected origin cases through the deployment proxy.
