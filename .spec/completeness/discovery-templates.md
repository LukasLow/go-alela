# Generated discovery documents and overrides

Status: Partial

Small sites benefit from defaults. Editorial sites need richer documents and applications may need current database values.

## Current behavior

Current generation builds fixed strings in Config.Wrap at router setup. Explicit matching GET handlers win, then selected root static files, then defaults. There is no user-editable discovery template engine.

[pkg/routes/dispatch.go](../../pkg/routes/dispatch.go) · [pkg/completeness/site.go](../../pkg/completeness/site.go) · [pkg/build/build.go](../../pkg/build/build.go)

## Release decision

Use static/robots.txt for a fixed document or an explicit handler for dynamic output. See the [proposed template model](../04-project-layout.md) before introducing new conventions.

## Verification

Provide an authored route and static file for the same URL. Remove each in turn and check the winning bytes, MIME type and GET/HEAD behavior. Repeat with a catch-all.
