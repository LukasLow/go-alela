# Internal links and anchors

Status: Partial

Readers need working navigation across pages, domains and in-page sections.

## Current behavior

Strict mode checks literal local references, including discoverable same-page anchors. Computed targets, loader results and external sites require other checks.

[pkg/audit/links.go](../../pkg/audit/links.go) · [pkg/audit/README.md](../../pkg/audit/README.md)

## Release decision

Run a rendered crawl for public pages and authenticated journeys for private ones. Keep stable fragment IDs on documentation headings.

## Verification

Rename a static target, remove an anchor and return a loader 404. Confirm which failures the static audit catches and cover the rest in a browser test.
