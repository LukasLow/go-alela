# Resource ownership and object-level authorization

Status: Partial

## Risk

An authenticated user can read or mutate another user’s record by submitting an identifier that the interface normally hides.

## Current behavior

`Authorize` checks the session principal and invokes a supplied policy. The Puls demo resolves monitor identifiers inside the authenticated workspace. [Authorization helper](../../pkg/security/authorize.go) · [Puls monitor mutations](../../examples/saas/server/http.go)

## Release decision

Apply ownership checks to each read, list, mutation and export. Bind mutable authorization to the database transaction that applies the write.

## Verification

Reuse a resource identifier from another principal in GET, PATCH and DELETE requests. Revoke permission after the initial read and confirm a previously prepared write is denied at commit.
