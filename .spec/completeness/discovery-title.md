# Document titles

Status: Partial

Browser history, tabs and assistive technology need useful document titles.

## Current behavior

Strict checks cover title presence in authored markup. Public metadata supplies og:title. It does not replace the authored HTML title or check uniqueness.

[pkg/audit/audit.go](../../pkg/audit/audit.go) · [pkg/completeness/site.go](../../pkg/completeness/site.go)

## Release decision

Use a short page name and a recognizable product suffix. Keep sensitive data out of history and tab previews.

## Verification

Compare list, detail, sign-in and 404 titles in the browser. Confirm client navigation updates the title where applicable.
