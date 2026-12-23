# Site-specific static and runtime assets

Status: Default

Shared runtime paths may accidentally serve another site's assets or collide with dynamic routes.

## Current behavior

Each generated site embeds its own static and runtime trees. Host dispatch chooses a site before the router serves `/static/` or `/_alela/`; these namespaces have dedicated handlers. [Embedded files per site](../../pkg/build/main.tmpl), [asset routes](../../pkg/routes/dispatch.go)

## Release decision

Review intentionally shared code and data. A site may include public assets for all its configured aliases, and private per-user files require an authorized handler.

## Verification

Verify with `go test ./pkg/build -run TestGeneratedWebsites`. Request a filename present only on one virtual host using both configured hosts.
