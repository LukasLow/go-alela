# Security updates and vulnerability triage

Status: External

Standard-library vulnerabilities affect statically linked binaries until the product is rebuilt and deployed.

## Current behavior

The build uses the installed Go toolchain and copies its WASM bridge. The test target runs vet and tests. It does not track security advisories or rebuild deployments automatically.

[go.mod](../../go.mod) · [Makefile](../../Makefile) · [pkg/build/build.go](../../pkg/build/build.go)

## Release decision

Assign ownership for Go, browser runtime, proxy and base image advisories. Record versions and exposure, rebuild affected binaries and validate rollout.

## Verification

Select a past advisory relevant to a component actually used. Trace the affected release to a deployed build identifier and show the replacement version.
