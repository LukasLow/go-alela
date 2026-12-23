# Progressive enhancement and JavaScript failure

Status: Opt-in

A page's core content and basic tasks should remain useful when JavaScript or WebAssembly fails to load.

## Current behavior

Generated pages can render linked navigation, content and native forms on the server. Client components and WASM are explicitly included by the page. See [server-rendered pages](../../pkg/live/page.go), [component integration](../../pkg/build/README.md) and [the WASM loader](../../pkg/client/wasm.js).

## Release decision

Keep core links and forms functional without enhancement. Feature-test optional browser APIs, provide a fallback for canvas-only information, and report a failed feature near its controls.

## Verification

Disable JavaScript and complete the primary task. Then enable it while blocking the specific client or WASM asset and verify that the rest of the page still works.
