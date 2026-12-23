# Well-known URL routing

Status: Partial

Clients look for specific resources under `/.well-known/` at the origin root.

## Current behavior

Two discovery endpoints are built in. The build skips hidden entries and the asset handler rejects dot segments. Copying a hidden directory under static cannot expose arbitrary well-known documents.

[pkg/build/generate.go](../../pkg/build/generate.go) · [pkg/routes/assets.go](../../pkg/routes/assets.go) · [pkg/completeness/site.go](../../pkg/completeness/site.go)

## Release decision

Provide a deliberate handler or proxy mapping for every other required well-known path. Keep the hidden-file guard intact.

## Verification

Check allowed resources from the origin root, including the production proxy. Verify unrelated hidden files remain inaccessible.
