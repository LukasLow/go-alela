# Localized numbers, dates and units

Status: External

Dates, amounts and units need to read naturally and unambiguously in the selected locale.

## Current behavior

Loaders and Go/WASM can supply formatted output. Cosmos offers explicit conversion between light-years and parsecs. Alela has no locale-aware formatting service. See [Cosmos distance labels](../../examples/cosmos/wasm/cosmos/internal/galaxy/catalog.go) and [page data](../../pkg/live/page.go).

## Release decision

Keep canonical values separate from display. Pick date, time-zone, currency, number and unit conventions per locale and apply them to server and client output consistently.

## Verification

Use fixtures with decimals, large values, dates near midnight and zero or plural quantities. Verify rendered labels in all supported locales.
