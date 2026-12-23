# WebAssembly CSP and browser execution

Status: Opt-in

WebAssembly modules execute with the browser permissions of their page and can consume resources or invoke powerful JavaScript imports.

## Current behavior

The profile denies WASM compilation unless explicitly enabled for a response or profile. A generated template that references the known local WASM loader can request response-scoped enablement. The rule adds `wasm-unsafe-eval`, leaving JavaScript string evaluation outside that permission. [Policy](../../pkg/security/profile.go), [compiler loader detection](../../pkg/compiler/attr.go)

## Release decision

Ship trusted modules and imports, bound expensive work, and opt in only where a page requires WASM. Treat WASM output and imports as part of the browser trust boundary.

## Verification

Verify with `go test ./pkg/security -run TestWASMOptInIsResponseScoped`. Compare the CSP of a WASM page and an unrelated SSR page.
