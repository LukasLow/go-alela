# Moved pages and canonical redirects

Status: Partial

Old links should preserve useful navigation after a URL or domain migration.

## Current behavior

The router can serve explicit redirects and the security package includes redirect validation. There is no site migration map or automatic canonical-host redirect.

[pkg/security/origin.go](../../pkg/security/origin.go) · [pkg/routes/dispatch.go](../../pkg/routes/dispatch.go)

## Release decision

Maintain reviewed old-to-new mappings and choose permanent or temporary behavior according to the migration. Preserve only approved query fields.

## Verification

Probe old paths, aliases and query strings. Reject loops, external targets derived from input and multi-hop chains.
