# Search descriptions

Status: Opt-in

A concise page summary helps readers distinguish similar search results.

## Current behavior

An optional description emits standard and Open Graph description tags on published pages with a head. Empty values omit both. Literal duplicate detection has limits.

[pkg/completeness/site.go](../../pkg/completeness/site.go) · [examples/sites/sites/notes/site.json](../../examples/sites/sites/notes/site.json)

## Release decision

Write a distinct summary per landing page. Keep previews free of confidential fields and HTML fragments.

## Verification

Parse rendered head elements for a title containing quotes and a summary containing ampersands. Verify one decoded description and no duplicate authored variant.
