# RSS and Atom feeds

Status: Open

Publication sites may offer subscriptions to a time-ordered stream of updates.

## Current behavior

The method router can serve a feed. The site inventory has no stable article IDs, publication dates or feed serializer.

[pkg/routes/scan.go](../../pkg/routes/scan.go) · [pkg/completeness/site.go](../../pkg/completeness/site.go)

## Release decision

Use a dedicated public query with stable IDs, escaped XML, absolute URLs and a discovery link in the page head.

## Verification

Parse a feed after publication, correction and withdrawal. Confirm private records never appear and edits retain their original ID.
