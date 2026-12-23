# sitemap.xml

Status: Partial

Publish stable public URLs to help crawlers find pages without revealing account or draft paths.

## Current behavior

When `public` has entries, the generated URL set sorts exact paths and XML-escapes the canonical URLs. There is no sharding, sitemap index or modification time source.

[pkg/completeness/site.go](../../pkg/completeness/site.go) · [pkg/completeness/site_test.go](../../pkg/completeness/site_test.go)

## Release decision

Generate from reviewed publication data. For large inventories enforce the [sitemap protocol](https://www.sitemaps.org/protocol.html) limits of 50,000 URLs and 50 MB uncompressed per file.

## Verification

Parse the live XML. For each URL verify canonical origin, anonymous 200, indexability and uniqueness. Confirm an unpublished slug disappears after rebuild.
