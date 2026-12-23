# Brand consistency across sites

Status: Partial

A marketing site, private dashboard and white-label tenant can share UI while requiring distinct identities.

## Current behavior

Sites have separate static roots and can share root components. The same component name in root and site is rejected. No `static/+shared/` overlay exists yet.

[pkg/routes/dispatch.go](../../pkg/routes/dispatch.go) · [pkg/build/components.go](../../pkg/build/components.go) · [examples/sites/components/Masthead.alela/view.html](../../examples/sites/components/Masthead.alela/view.html)

## Release decision

Keep assets with site-specific rights local. Define the allowed set of shared names and a collision policy before enabling cross-site inheritance.

## Verification

Render two sites with identical paths and different logos. Check HTML, CSS references, error pages, manifests and browser icons for cross-site leakage.
