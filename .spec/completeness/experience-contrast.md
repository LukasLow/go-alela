# Contrast and non-color cues

Status: External

Text, focus and important status must remain perceivable in low contrast conditions or without hue discrimination.

## Current behavior

Scoped and global author CSS can style focus and status. Werkraum pairs its connection colors with words. See [CSS scoping](../../pkg/compiler/css.go), [Werkraum styles](../../examples/werkraum/static/style.css) and [its connection updater](../../examples/werkraum/static/board.js).

## Release decision

Choose colors with sufficient contrast for text and control boundaries. Supplement color-coded information with visible text, symbols or shapes. Check all interactive states and backgrounds.

## Verification

Measure rendered foreground and background colors, including focus and error states. Enable forced colors and a grayscale simulation, then identify each important state.
