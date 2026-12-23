# Focus after opening and updating UI

Status: Partial

Opening a menu, changing a view or returning from a dialog should leave keyboard users at a predictable location.

## Current behavior

Werkraum explicitly focuses the first navigation link when opening its mobile menu and restores focus on dismissal. The live runtime's keyed list updater retains nodes for existing items. See [Werkraum navigation](../../examples/werkraum/static/board.js) and [keyed updates](../../pkg/client/live.js).

## Release decision

Set initial and return focus for dialogs and menus. Choose an appropriate focus target after removal or validation. Implement focus containment where the chosen pattern requires it.

## Verification

Open and dismiss a dialog or drawer using the keyboard. Trigger a list update while a row has focus and confirm that the next Tab action is predictable.
