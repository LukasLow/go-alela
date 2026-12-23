# Home screen touch icon

Status: Open

Mobile bookmarks may use dedicated artwork on the home screen.

## Current behavior

There is no automatic apple-touch-icon discovery or icon conversion. Authored head links and ordinary static assets work.

[pkg/completeness/site.go](../../pkg/completeness/site.go) · [pkg/routes/assets.go](../../pkg/routes/assets.go)

## Release decision

Provide a suitably sized PNG and explicit link in the relevant layouts. Reuse source artwork but test platform cropping.

## Verification

Add a shortcut from a deep page on a supported device. Inspect the icon before and after a branding change and verify the link resolves without sign-in.
