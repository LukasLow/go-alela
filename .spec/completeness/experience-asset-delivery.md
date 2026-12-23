# Static asset delivery and cache behavior

Status: Partial

Repeat visits should avoid needless transfer while keeping updated resources easy to roll out.

## Current behavior

Generated servers embed public files. Static responses use the asset handler, and generated WASM has a gzip representation. The security wrapper sets private, no-store policies for HTML and credential-bearing requests. See [the build](../../pkg/build/build.go), [asset serving](../../pkg/routes/assets.go) and [response security](../../pkg/security/profile.go).

## Release decision

Use versioned URLs and explicit cache policy for stable public assets. Configure additional transfer optimizations where appropriate and keep private responses out of shared caches.

## Verification

Compare response headers for public assets, authenticated HTML and WASM with and without `Accept-Encoding: gzip`. Deploy a changed version and confirm that the browser requests the new asset.
