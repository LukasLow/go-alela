# robots.txt

Status: Partial

Crawlers need a policy for each origin. A crawl rule cannot protect private resources.

## Current behavior

A configured site without public pages emits `Disallow: /`. One public entry switches the entire origin to `Allow: /` and adds a sitemap URL. There is no per-path policy builder. An explicit GET or static/robots.txt can override this.

[pkg/completeness/site.go](../../pkg/completeness/site.go) · [pkg/routes/dispatch.go](../../pkg/routes/dispatch.go)

## Release decision

Separate public and private hosts or supply a reviewed policy for mixed origins. Protect private handlers independently. Follow [RFC 9309](https://www.rfc-editor.org/rfc/rfc9309.html).

## Verification

Fetch `/robots.txt` with GET and HEAD on every public origin. Check content type, final status, sitemap host and intended user-agent groups. Repeat with no site.json and a static override.
