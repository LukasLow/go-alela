# Performance budgets and measurement

Status: External

Teams need a repeatable way to notice slowdowns before users encounter them.

## Current behavior

`alela check` verifies builds and its strict mode audits release inputs. It does not collect browser performance metrics. Solar exposes live frame rate, Go heap and collection counts for its renderer. See [CLI checks](../../cmd/alela/main.go) and [Solar measurements](../../examples/solar/wasm/solar/main_js.go).

## Release decision

Set budgets for the pages and devices that matter, including initial transfer size, responsiveness and visual stability. Store comparable results and investigate regressions.

## Verification

Capture baseline traces with the same device, network profile, data and user journey. Run the same measurement against the release and report any budget breaches.
