# Liveness endpoint

Status: Opt-in

A process supervisor needs a cheap signal from the actual HTTP listener.

## Current behavior

The `health` option serves a fixed JSON status at `/healthz`. Explicit GET routes can override it. It reports no dependency state.

[pkg/completeness/site.go](../../pkg/completeness/site.go) · [pkg/completeness/site_test.go](../../pkg/completeness/site_test.go)

## Release decision

Keep liveness fast, anonymous where appropriate and free of deployment details. Configure host-aware probes for each listener.

## Verification

Use the intended Host header and a deliberately unknown host. A slow database must not trigger an automatic restart loop through the liveness probe.
