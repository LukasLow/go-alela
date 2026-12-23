# Dynamic page enumeration

Status: Partial

Parameterized pages need real published slugs and a withdrawal process.

## Current behavior

Concrete entries such as `/notizen/nebel` can match a parameter route. Configuration validation does not execute the loader. A syntactically valid slug can still return 404.

[pkg/routes/dispatch.go](../../pkg/routes/dispatch.go) · [pkg/live/page.go](../../pkg/live/page.go) · [examples/sites/sites/notes/site.json](../../examples/sites/sites/notes/site.json)

## Release decision

Provide a durable export of published records for a build or own a dynamic endpoint when the records change independently. Do not query arbitrary tenant IDs.

## Verification

Withdraw one record while retaining its configured path. Detect the stale link with an anonymous HTTP check, rebuild the inventory and verify its removal.
