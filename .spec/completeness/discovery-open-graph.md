# Open Graph metadata

Status: Partial

Link previews need meaningful titles, stable URLs and the right content type.

## Current behavior

Alela emits og:url, og:title and optionally og:description from public metadata. The generated set lacks og:type and og:image.

[pkg/completeness/site.go](../../pkg/completeness/site.go)

## Release decision

Complete the [Open Graph](https://ogp.me/) fields for the product and content kind. Define a neutral default for generic public links.

## Verification

Fetch the public page without JavaScript and inspect the head. Check the preview URL and title point to the right domain and language.
