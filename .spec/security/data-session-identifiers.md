# Session identifiers and fixation

Status: Opt-in

## Risk

A client-selected session identifier or identifier reused across a privilege boundary can give an attacker access to the resulting principal.

## Current behavior

The session manager generates opaque random identifiers, stores their digests, scopes records by normalized host, and provides explicit rotation. The secure wrapper adds HTTPS-only cookies. [Session implementation](../../pkg/session/session.go) · [Secure session wrapper](../../pkg/security/profile.go)

## Release decision

Check the result of rotation before storing authenticated or elevated privileges. Use distinct session namespaces when hosts share application code across trust boundaries.

## Verification

Prepare a request with an unknown identifier, then log in and compare the issued identifier. Replay the original and rotated identifiers across hosts and verify only the intended current scope is accepted.
