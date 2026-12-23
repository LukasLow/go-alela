# Private pages and noindex

Status: Partial

Keep dashboards, previews and private titles out of discovery and search results.

## Current behavior

On a configured site, rendered paths outside `public` receive `X-Robots-Tag: noindex`. Direct API responses, renderer failures and raw custom HTML can bypass Document. An authored robots meta tag does not filter the generated inventory.

[pkg/completeness/site.go](../../pkg/completeness/site.go) · [pkg/live/page.go](../../pkg/live/page.go)

## Release decision

Apply explicit policy to raw responses too. Check authorization separately. Crawlers blocked by robots.txt may never see noindex.

## Verification

Inspect anonymous and signed-in GETs for the dashboard, preview, fallback and missing loader. Search every discovery document for a private title and ID.
