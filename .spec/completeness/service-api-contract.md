# Versioned API contract

Status: Partial

Independent clients need stable data shapes, status codes and a migration policy.

## Current behavior

Puls demonstrates shared v1 HTTP routes. The framework discovers method files but exports no schema or compatibility report.

[examples/saas/README.md](../../examples/saas/README.md) · [examples/saas/server/http.go](../../examples/saas/server/http.go) · [pkg/routes/scan.go](../../pkg/routes/scan.go)

## Release decision

Publish request, response, error and authentication contracts. Version incompatible changes and give clients a retirement window.

## Verification

Run the previous client against a candidate release. Check unknown fields, missing resources, pagination limits and error decoding.
