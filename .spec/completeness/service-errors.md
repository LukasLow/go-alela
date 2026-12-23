# Missing pages and HTTP failures

Status: Partial

Users need recovery navigation and automated clients need truthful status codes.

## Current behavior

A site-level `+404.alela` handles unmatched routes. A loader returning fs.ErrNotExist uses http.NotFound directly. Rendering errors return generic 500 responses. Unsupported methods can yield 405.

[pkg/routes/dispatch.go](../../pkg/routes/dispatch.go) · [pkg/live/page.go](../../pkg/live/page.go) · [examples/sites/sites/notes/routes/+404.alela](../../examples/sites/sites/notes/routes/+404.alela)

## Release decision

Decide how missing records, expired pages and API failures should look. Preserve status codes, support links and private metadata rules.

## Verification

Check an unknown path, missing record, wrong method and failing loader with GET and HEAD. Verify status, content type and useful recovery navigation.
