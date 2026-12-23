# Offline support and service worker lifecycle

Status: Open

When connectivity drops, readers need to know what remains available and which actions are pending or unavailable.

## Current behavior

Alela can serve authored JavaScript and other assets. Werkraum shows that a live connection has failed and retains the current view. There is no built-in service worker registration, offline cache or write queue. See [asset routes](../../pkg/routes/README.md) and [Werkraum reconnect behavior](../../examples/werkraum/static/board.js).

## Release decision

Decide which pages and data can be kept for offline use. Design service worker scope, updates, cache eviction and storage limits. Keep private responses out of shared offline caches and define write retry behavior.

## Verification

After an initial online visit, switch the device offline and reload a supported page and an uncached page. Try a write, reconnect, and confirm the expected recovery without duplicated changes.
