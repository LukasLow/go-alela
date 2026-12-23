# Threat model and trust boundaries

Status: External

A public website, privileged operations dashboard and native API client can have different trust boundaries in one process.

## Current behavior

Per-site routers and security middleware exist. The demo explicitly grants access to sample workspaces. No model describes real principals or deployment trust.

[.spec/01-web.md](../../.spec/01-web.md) · [pkg/build/main.tmpl](../../pkg/build/main.tmpl) · [examples/saas/README.md](../../examples/saas/README.md)

## Release decision

Record public entry points, identities, resources, privileged operations, trusted proxies, data flows and security owners. Revisit after adding a domain or live transport.

## Verification

Trace one anonymous GET, authenticated mutation and reconnect through proxy, router, session and data store. Identify the enforcement point for each trust decision.
