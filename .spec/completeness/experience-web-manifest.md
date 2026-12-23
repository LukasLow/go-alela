# Web app manifest

Status: Opt-in

An installable web experience needs stable metadata that identifies the application and its launch view.

## Current behavior

A site with `manifest: true`, a name and a public root receives `/manifest.webmanifest`. Public rendered pages with a document head can link to it. The generated manifest uses `/` for the start URL, scope and ID, and `standalone` for display. See [manifest generation](../../pkg/completeness/site.go) and [the Notes configuration](../../examples/sites/sites/notes/site.json).

## Release decision

Set stable application metadata and publish assets required by target browsers. Use an explicit manifest response when the default launch path, scope or metadata does not fit.

## Verification

Fetch `/manifest.webmanifest` and confirm its content type, launch path and display mode. Inspect the rendered home page's manifest link and the browser's manifest panel.
