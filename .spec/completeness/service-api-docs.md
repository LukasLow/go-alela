# API reference and examples

Status: Open

An app developer needs a working starting point for HTTP and live subscriptions.

## Current behavior

Puls has a handwritten reference and a runnable Go reader. There is no automatic OpenAPI or event schema generator.

[examples/saas/README.md](../../examples/saas/README.md) · [examples/saas/cmd/watch/main.go](../../examples/saas/cmd/watch/main.go)

## Release decision

Maintain versioned examples alongside the API. Document credential storage, retry semantics and which events are snapshots versus deltas.

## Verification

Start from a fresh workspace and follow only the published instructions to sign in, create, subscribe and sign out. Verify documentation against actual response bodies.
