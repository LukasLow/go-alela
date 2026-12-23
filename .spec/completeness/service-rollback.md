# Release and rollback

Status: External

Users need compatible HTML, scripts and WASM across upgrades and rollback.

## Current behavior

The build packages code and assets into a single executable. It provides no rollout coordinator, migration reversal or old client support window.

[pkg/build/build.go](../../pkg/build/build.go) · [pkg/web/server.go](../../pkg/web/server.go)

## Release decision

Retain a previous artifact, use compatible schema migrations and define how long old asset URLs remain available.

## Verification

Load a page from release A, switch to B, use the old tab and then roll back. Verify API, asset, event and session compatibility.
