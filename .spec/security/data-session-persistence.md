# Durable sessions and restart behavior

Status: Opt-in

## Risk

Inconsistent durable state can restore revoked sessions or issue credentials for state that never committed.

## Current behavior

An optional macOS and Linux backend uses owner-only files, a lifetime advisory lock, identifier digests and synchronized snapshot replacement. It disables its manager after a detected write failure. [Disk backend](../../pkg/session/disk_unix.go) · [Failure and recovery tests](../../pkg/session/durable_test.go)

## Release decision

Use one manager per store on an appropriate local filesystem. Protect plaintext application values in snapshots and resolve uncertain revocation before reopening a failed store.

## Verification

Restart after login, rotation, expiry and logout. Try a second manager, a linked database and unsafe permissions. Inject a write failure and check that pending credentials are withheld.
