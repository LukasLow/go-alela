# Service worker origin privileges

Status: Open

A persistent worker can serve stale or personalized data long after an application update.

## Current behavior

Alela does not register a service worker by default. The WASM loader starts modules in the current document. Worker scopes, cache ownership and session invalidation are application choices.

[pkg/client/wasm.js](../../pkg/client/wasm.js) · [pkg/routes/assets.go](../../pkg/routes/assets.go)

## Release decision

Restrict registration scope, review worker source as privileged code, avoid authenticated cache entries by default and plan a removal path.

## Verification

Sign out, change account and reload offline after a worker upgrade. Check cached data, expired credentials and the emergency unregister flow.
