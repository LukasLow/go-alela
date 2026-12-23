# Readiness and draining

Status: Open

Traffic should reach an instance only after required dependencies are available.

## Current behavior

The built-in health response has no readiness state. The server has an interrupt shutdown path but exposes no ready-to-serve transition.

[pkg/web/server.go](../../pkg/web/server.go) · [pkg/completeness/site.go](../../pkg/completeness/site.go)

## Release decision

Provide a separate bounded readiness handler and withdraw the instance before stopping. Decide which dependencies truly block service.

## Verification

Start with a required dependency offline, restore it, then drain the server. Observe 503, 200 and 503 in order without revealing secrets.
