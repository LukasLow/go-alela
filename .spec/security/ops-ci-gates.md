# Automated release security checks

Status: Partial

A green package test can miss an unsafe deployed configuration or an excluded generated route.

## Current behavior

The Makefile runs race tests, vet, specific WASM checks and tagged SaaS tests. Strict checks are separate. No built-in mechanism forces a deployment workflow to run either.

[Makefile](../../Makefile) · [cmd/alela/main.go](../../cmd/alela/main.go) · [pkg/audit/README.md](../../pkg/audit/README.md)

## Release decision

Require the applicable checks in the release pipeline. Include smoke tests against generated binaries for each exposed domain and port. Retain the output for the released revision.

## Verification

In a fixture, introduce a broken static link and an invalid route separately. Confirm release validation fails before deployment in both cases.
