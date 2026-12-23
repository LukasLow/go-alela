# Tenant isolation for SaaS data

Status: Partial

## Risk

Tenant data can leak when a request parameter overrides the authenticated scope or when background work omits a tenant predicate.

## Current behavior

Puls associates each session with one workspace and looks up monitor records within that workspace. Its tests exercise cross-workspace mutation and snapshot isolation. [Workspace store](../../examples/saas/server/store.go) · [API isolation tests](../../examples/saas/server/api_test.go)

## Release decision

Derive tenant scope from server-side membership. Carry the scope into database keys, indexes, caches, exports, attachments, search and background work.

## Verification

Create comparable records in two tenants. Try foreign identifiers and tenant fields on every CRUD path, then run report and job workers against the same fixtures and inspect their output.
