# Touch targets and gesture alternatives

Status: Opt-in

Mobile users need comfortably spaced targets and ways to complete actions that do not depend on precise gestures.

## Current behavior

Blockworld includes touch controls and a material palette. Solar and Cosmos provide keyboard controls alongside pointer-driven scenes. See [Blockworld controls](../../examples/blockworld/routes/+page.alela) and [Solar input handling](../../examples/solar/wasm/solar/main_js.go).

## Release decision

Size and space controls for touch. Offer a simple action for interactions that otherwise require dragging, hovering, multiple pointers or sustained pressure. Keep pointer capture and scroll restrictions local to the interaction surface.

## Verification

On a real phone, tap each primary target with a thumb, rotate the screen, and check that scrolling still works outside any gesture surface.
