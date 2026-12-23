# Listener and public origin mapping

Status: Partial

Each site needs a working development URL and production origin, including deployments on separate ports.

## Current behavior

One web.Run binds one address. Host normalization removes the request port. The canonical origin comes from site configuration. There is no generated listener-specific site set.

[pkg/web/server.go](../../pkg/web/server.go) · [pkg/routes/dispatch.go](../../pkg/routes/dispatch.go) · [pkg/completeness/site.go](../../pkg/completeness/site.go)

## Release decision

Until listener groups exist, deploy separate processes or route through a trusted proxy. Use separate hostnames where cookie separation matters. See [proposed layout](../04-project-layout.md).

## Verification

Try every configured hostname on every listener and deliberately send a Host header containing another port. Verify correct routing or rejection and inspect generated absolute URLs.
