# Content type and MIME sniffing

Status: Default

A browser may interpret mislabelled bytes as executable content, particularly when a public download shares an origin with scripts.

## Current behavior

Generated responses add `X-Content-Type-Options: nosniff`. Static files use standard-library content serving and the WASM endpoint explicitly sets `application/wasm`. [Profile](../../pkg/security/profile.go), [asset serving](../../pkg/routes/assets.go)

## Release decision

Set accurate content types in custom handlers. Treat HTML and SVG as active formats and isolate untrusted content on an appropriate separate origin.

## Verification

Verify response types for a stylesheet, a plain text asset, and the WASM module. Confirm the responses still carry the no-sniff header at the public edge.
