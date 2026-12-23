# Puls

Start the demo from the repository root with `go run ./examples/saas`. Open
[the dashboard](http://127.0.0.1:8807/) in a browser. Use the top-right
connection control to choose WebSocket or SSE. Automatic mode tries a WebSocket
and falls back to SSE when that connection closes. Press a monitor row to
pause, resume or delete it. The two workspaces have independent stores.

Start a second client with `go run ./examples/saas/cmd/watch -workspace atelier`.
This Go app signs in, listens to SSE and revokes its bearer session on exit.
Use `-once` for one snapshot. Create a monitor in the browser and watch it
appear in the app. No account credentials or secrets are needed.

## Shared contract

All paths below start with `/api/v1`. POST and PATCH use application/json.
For login, send `{"workspace":"atelier"}` or `{"workspace":"nord"}`.
Browsers receive a Secure, HttpOnly cookie. An app adds `X-Puls-Client: app`
on login to receive a token instead. Send `Authorization: Bearer <token>`
on subsequent requests, including the SSE GET or WS upgrade. Keep tokens out
of URLs. Use HTTPS and WSS off loopback.

| Method | Path | Purpose |
| --- | --- | --- |
| POST | /session | Enter a demo workspace |
| GET | /session | Read the workspace slug or an empty string |
| DELETE | /session | Revoke this session and close its live subscriptions |
| GET | /monitors | Read the current snapshot |
| POST | /monitors | Create with `{"name":"Shop","url":"https://shop.example"}` |
| PATCH | /monitors/{id} | Set status to up, down or paused |
| DELETE | /monitors/{id} | Remove the workspace's monitor |
| GET | /events | SSE event named snapshot, revision as event ID |
| GET | /ws | HTTP/1.1 WebSocket upgrade, JSON text messages |

Each transport receives the same `{workspace,revision,monitors}` document.
Reconnecting returns a current snapshot. Intermediate revisions may be
coalesced. The WS client may request an immediate update using
`{"type":"refresh"}`. Writes always use the authenticated HTTP endpoints.
The in-process channel is local to one server. Configure proxies to pass
WebSocket upgrades, disable SSE buffering and allow idle time for heartbeats.

**Demo limits.** Anyone can enter either sample workspace. The service uses
synthetic history and checks, and never fetches submitted URLs. Restarting
clears all changes. For real deployments replace demo login with identity
verification and workspace membership checks, add persistent storage and
rate limits, and operate monitoring jobs with restricted network access.
