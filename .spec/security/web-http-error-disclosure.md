# Public HTTP errors and panic disclosure

Status: Default

Unhandled panics and raw internal errors can reveal paths, code details, or private input to remote clients.

## Current behavior

The generated profile recovers a panic before headers commit, logs an incident identifier, and produces a generic HTTP error. After a response begins, it aborts the connection. `WriteError` maps unknown application errors to a generic response. [Recovery and error mapping](../../pkg/security/profile.go)

## Release decision

Keep details in restricted logs and return safe errors from custom handlers. Use application-level error categories for predictable client failures and keep internal details server-side.

## Verification

Verify with `go test ./pkg/security -run TestPanicAndStreaming`. Trigger a test error before and after the first response write and confirm neither exposes panic text.
