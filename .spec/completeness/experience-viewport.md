# Viewport and mobile reflow

Status: Opt-in

Readers should be able to use typical pages at narrow widths and high zoom without losing content or controls.

## Current behavior

The scaffold includes a viewport declaration. Alela preserves project CSS media queries, and Cosmos shifts its panel grid to one column at narrow widths. See [the scaffold](../../cmd/alela/main.go), [CSS processing](../../pkg/compiler/css.go) and [Cosmos styles](../../examples/cosmos/static/style.css).

## Release decision

Author flexible layouts and prevent content, translated strings and controls from overflowing. Allow browser zoom and make unavoidable horizontal scrollers discoverable.

## Verification

Open at 320 CSS pixels and at 200% zoom. Read the main content and use its controls without page-wide horizontal scrolling.
