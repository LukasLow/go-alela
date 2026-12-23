# Keyboard access and order

Status: Opt-in

Every essential action needs a keyboard path, including actions otherwise offered by drag or canvas gestures.

## Current behavior

Native controls work in Alela templates. Solar provides arrow-key rotation and plus/minus zoom. Werkraum exposes task status in an editor as an alternative to dragging. See [Solar keyboard handlers](../../examples/solar/wasm/solar/main_js.go) and [the Werkraum editor](../../examples/werkraum/components/editor.alela).

## Release decision

Maintain a logical DOM and tab order, provide visible focus, and make custom shortcuts discoverable. Keep standard navigation and browser shortcuts available.

## Verification

Use Tab, Shift+Tab, Enter, Space and Escape. Finish a primary task without the pointer and confirm that focus follows the visible reading order.
