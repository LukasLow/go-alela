# WebAssembly module delivery and encoding

Status: Opt-in

Ambiguous module names or shared-cache confusion about compression can cause the browser to load the wrong executable bytes.

## Current behavior

The browser loader admits a restricted module-name pattern and fetches assets under `/_alela/` on the same origin. The scoped runtime asset handler serves WASM with the correct MIME type and varies responses for gzip negotiation. [Browser loader](../../pkg/client/wasm.js), [asset representation](../../pkg/routes/assets.go)

## Release decision

Publish the generated WASM and matching Go bootstrap together. Verify the edge cache preserves content type, content encoding, and Accept-Encoding variation.

## Verification

Verify with `go test ./pkg/build -run TestCompressedWASM`. Fetch the same module with and without gzip support through the intended proxy.
