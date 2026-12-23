# Logs and sensitive diagnostic data

Status: Partial

A safe error page can still correspond to sensitive server logs or build output.

## Current behavior

Recovered panics receive an incident reference. Render failures log the path and underlying error. Selected strict-audit diagnostics redact configured values. There is no general structured log redactor.

[pkg/security/profile.go](../../pkg/security/profile.go) · [pkg/live/page.go](../../pkg/live/page.go) · [pkg/audit/secrets.go](../../pkg/audit/secrets.go)

## Release decision

Log stable route patterns and sanitized error classes. Review reverse-proxy query logging, control characters, tracing exporters, crash dumps and permission to read logs.

## Verification

Inject a harmless marker through a test error, header and query. Inspect application logs, proxy logs and traces for unexpected copies.
