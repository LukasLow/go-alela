# Database query and identity scoping

Status: External

## Risk

Text aggregation or unscoped queries can alter a query or return another tenant’s data.

## Current behavior

The repository provides server helpers and a file-backed session option. It includes no application database adapter enforcing prepared statements or tenant predicates. [Database-independent session store](../../pkg/session/disk_unix.go) · [Puls tenant-bound mutations](../../examples/saas/server/http.go)

## Release decision

Use parameterized queries with a maintained driver, restrictive database credentials, and tenant-aware keys or row policies. Check scope for direct reads, batch operations and background workers.

## Verification

Run two-tenant database integration cases with adversarial values, duplicate local identifiers and bulk reads. Verify query text remains parameterized and the database enforces the intended account scope.
