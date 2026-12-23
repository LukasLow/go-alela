# Origin checks on state-changing requests

Status: Default

A browser can attach ambient credentials when another website submits a request to the application.

## Current behavior

The HTTP wrapper checks supplied Origin and Sec-Fetch-Site metadata for unsafe methods and WebSocket requests. It compares the effective scheme and authority, including configured TLS termination. Absent browser origin metadata can pass this generic wrapper. `CheckOrigin` is available when an endpoint must require an explicit origin. [Origin checks](../../pkg/security/origin.go), [request wrapper](../../pkg/security/profile.go)

## Release decision

Keep GET and HEAD free of state changes. Use CSRF tokens for cookie-authenticated writes and retain application authentication and authorization.

## Verification

Verify with `go test ./pkg/security -run TestOriginHostAndBodyGuards` and exercise same-origin, foreign-origin, and missing-Origin requests against the actual handler.
