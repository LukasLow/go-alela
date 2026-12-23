# Debug endpoints and source maps

Status: External

Exposed development servers, traces or browser source maps may reveal internal paths or business logic.

## Current behavior

The CLI has a dev restart loop. Ordinary static files are public. The router has no automatic policy for sensitive diagnostic handlers or map files.

[cmd/alela/main.go](../../cmd/alela/main.go) · [pkg/routes/assets.go](../../pkg/routes/assets.go) · [pkg/build/build.go](../../pkg/build/build.go)

## Release decision

Run release binaries in production. Keep profiling and internal diagnostics on authenticated, isolated listeners. Inventory shipped source maps deliberately.

## Verification

Review registered production routes and packaged files. Verify a public client cannot retrieve private debug data or accidentally published diagnostics.
