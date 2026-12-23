# Accessible canvas experiences

Status: Partial

People who cannot use a canvas need access to the essential information and, where possible, equivalent actions.

## Current behavior

The strict audit checks labels for authored canvases. Solar has labeled, keyboard-operable scenes and server-rendered planet navigation and facts. See [the audit](../../pkg/audit/audit.go), [Solar navigation](../../examples/solar/routes/+page.alela) and [Solar controls](../../examples/solar/wasm/solar/main_js.go).

## Release decision

Supply equivalent text or native controls for essential content and actions. A short accessible name cannot explain all visual details or make a canvas-only workflow usable.

## Verification

Block the WASM request and navigate the site using only a screen reader and keyboard. Confirm that users can still reach a planet and read its facts.
