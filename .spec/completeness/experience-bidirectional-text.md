# Writing direction and bidirectional text

Status: External

Readers of right-to-left languages need natural layout and readable mixed-direction text.

## Current behavior

Alela renders native `dir` attributes and preserves authored CSS properties in supported rules. See [template attributes](../../pkg/compiler/README.md) and [scoped styles](../../pkg/compiler/css.go).

## Release decision

Set document direction with the locale, use logical CSS properties, and isolate mixed-direction names and identifiers with markup such as `<bdi>`. Confirm which icons should mirror.

## Verification

Open an RTL page with mixed Arabic or Hebrew and Latin text, numbers and punctuation. Check reading order, alignment and direction-sensitive controls at narrow widths.
