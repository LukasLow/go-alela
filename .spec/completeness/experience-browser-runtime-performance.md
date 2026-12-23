# Client and WASM execution cost

Status: Opt-in

An interactive page should respond promptly and keep animation and background work within the device's budget.

## Current behavior

Sites opt into the runtime scripts. The WASM loader starts each named module once per document. Cosmos reuses its framebuffer and precomputes star data. See [the loader](../../pkg/client/wasm.js) and [Cosmos rendering](../../examples/cosmos/wasm/cosmos/internal/galaxy/render.go).

## Release decision

Choose which work belongs on the client, defer optional initialization, and limit animation resolution, allocations and frequency. Release listeners, subscriptions and timers when their UI leaves the page.

## Verification

Capture a browser performance trace during first load and during input. Compare a representative low-powered phone with desktop and inspect frame time, memory and long tasks.
