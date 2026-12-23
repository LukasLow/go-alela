# Mobile menus, overlays and on-screen keyboards

Status: Opt-in

On small screens, menus and forms must leave key actions reachable when overlays or the on-screen keyboard occupy space.

## Current behavior

Werkraum combines responsive CSS with a narrow-screen navigation controller. Its JavaScript opens and dismisses the drawer and restores focus. See [mobile styles](../../examples/werkraum/static/style.css) and [drawer behavior](../../examples/werkraum/static/board.js).

## Release decision

Keep dismiss controls and focused inputs visible, manage scroll and focus, and verify safe-area insets in the intended environment. Alela does not provide a general overlay manager.

## Verification

On a phone in portrait and landscape, open the drawer, fill a lower form field, submit, and dismiss the overlay. Verify that focus and scroll recover after closing.
