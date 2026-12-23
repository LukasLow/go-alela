# Reduced motion

Status: Opt-in

People sensitive to motion need a usable view with less automatic movement.

## Current behavior

Solar and Cosmos read `prefers-reduced-motion` when starting their WASM scenes. They keep manual camera controls available and redraw when the view changes. See [Solar animation](../../examples/solar/wasm/solar/main_js.go) and [Cosmos animation](../../examples/cosmos/wasm/cosmos/main_js.go).

## Release decision

Honor the preference in CSS animations and client code. Provide controls for continuing motion where needed and avoid requiring animation to understand a change.

## Verification

Enable reduced motion in the operating system or browser before opening the page. Confirm that automatic rotation stops and that drag, keyboard and zoom still work.
