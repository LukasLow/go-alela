# Social preview images

Status: Open

Shared links should show a readable, public image with safe fallback artwork.

## Current behavior

Static images can be served. The metadata model provides no preview image field, automatic rendering or crop validation.

[pkg/completeness/site.go](../../pkg/completeness/site.go) · [pkg/routes/assets.go](../../pkg/routes/assets.go)

## Release decision

Supply an absolute HTTPS image URL and alternative description in the authored head. Use artwork suitable for social previews, independent of the favicon.

## Verification

Fetch the image anonymously with no cookies. Verify MIME type, dimensions, crop and absence of personalized data or expiring query tokens.
