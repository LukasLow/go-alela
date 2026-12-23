# Browser favicon

Status: Partial

Tabs, history and bookmarks should identify the correct product, including on sign-in and error pages.

## Current behavior

A configured `icon` must be under `/static/`. The router checks file existence and the renderer can add a link. Configured sites also expose root favicon.svg and favicon.ico when present in static/. Provider selection and file presence do not validate pixels.

[pkg/completeness/site.go](../../pkg/completeness/site.go) · [pkg/routes/dispatch.go](../../pkg/routes/dispatch.go) · [examples/saas/site.json](../../examples/saas/site.json)

## Release decision

Supply legible original artwork. Check authored links on raw HTML and error pages separately. Provide an ICO fallback where needed.

## Verification

Open two domains with different icons, a nested page and a 404. Fetch the resolved links, verify media types and inspect at 16 and 32 pixels on light and dark tab bars.
