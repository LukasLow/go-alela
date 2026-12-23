# Session expiration and revocation

Status: Opt-in

## Risk

A stolen or abandoned credential can remain valid when logout clears only client state or when the server keeps extending old sessions.

## Current behavior

Session managers enforce fixed expiration, revoke the current identifier on logout and replace identifiers during rotation. Tests exercise stale handles and capacity. [Session implementation](../../pkg/session/session.go) · [Lifecycle tests](../../pkg/session/session_test.go)

## Release decision

Select a lifetime appropriate to the protected workload. Use checked logout where a storage failure matters. Add an account-to-session index when password reset or account suspension must revoke all sessions.

## Verification

Replay a saved session after logout, renewal and the exact expiry boundary. Start a write with an old handle and attempt to complete it after rotation.
