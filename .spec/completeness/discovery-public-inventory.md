# Explicit public inventory

Status: Opt-in

A route that exists can still be private. All discovery formats need one reviewed publication list.

## Current behavior

The `public` map binds concrete paths to titles and descriptions. The router checks that each path selects a page. Generated discovery uses this map. A site with no configuration skips this layer entirely.

[pkg/routes/dispatch.go](../../pkg/routes/dispatch.go) · [pkg/completeness/site.go](../../pkg/completeness/site.go) · [examples/sites/sites/notes/site.json](../../examples/sites/sites/notes/site.json)

## Release decision

Assign an owner for publication, remove withdrawn paths and check hand-authored lists for the same exclusions. Never infer eligibility from a GET route alone.

## Verification

Test a public article, an API path, a private dashboard and an unknown page. Declaring the API or missing path as public must fail router construction.
