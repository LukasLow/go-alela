# Responsive images and visual stability

Status: Partial

Readers on small screens need appropriately sized images that do not shift nearby content when they load.

## Current behavior

Alela serves static files and supports literal `srcset` markup. The compiler rejects dynamic `srcset` expression contexts, and the strict audit checks literal candidates. See [attribute handling](../../pkg/compiler/attr.go), [asset serving](../../pkg/routes/assets.go) and [the strict audit](../../pkg/audit/README.md).

## Release decision

Create suitable image variants, declare intrinsic dimensions, and author `srcset`, `sizes` or `<picture>` from trusted choices. Choose lazy loading where it serves the page.

## Verification

Throttle the connection and load at narrow and wide viewport sizes. Check which source is requested and verify that the image occupies its intended space before it appears.
