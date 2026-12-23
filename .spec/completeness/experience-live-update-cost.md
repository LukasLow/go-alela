# Efficient live updates

Status: Opt-in

Live data should update the parts that changed while keeping controls responsive during repeated messages.

## Current behavior

The optional runtime binds text slots to incoming SSE values, indexes signal bindings and reuses keyed nodes when list items keep their identifiers. See [live client code](../../pkg/client/live.js) and [the live store](../../pkg/live/store.go).

## Release decision

Send only the data the UI needs, limit message rates, choose stable item keys, and avoid replacing an entire panel on every update. Preserve focus and the user's active input.

## Verification

Send a burst of representative events while editing an item. Use a profiler to inspect main-thread work and confirm that unchanged items retain their DOM nodes.
