# Resource exhaustion and overload

Status: Partial

A large number of cheap requests or persistent connections can consume file descriptors, memory and bandwidth.

## Current behavior

Body limits, read timeouts and example subscription caps reduce some risks. There is no global admission controller, edge traffic policy or automatic per-tenant concurrency budget.

[pkg/security/profile.go](../../pkg/security/profile.go) · [pkg/web/server.go](../../pkg/web/server.go) · [examples/saas/server/streams.go](../../examples/saas/server/streams.go)

## Release decision

Define connection, worker, queue and memory budgets. Configure edge protections and backpressure. Reserve capacity for health checks and administrative recovery.

## Verification

Use a bounded staging load test at the agreed limit. Check refusal behavior, queue depth, resource recovery and continued availability of unrelated tenants.
