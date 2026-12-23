# DOM updates and client-side cross-site scripting

Status: Opt-in

A browser can execute attacker-controlled markup if application scripts pass data directly to HTML, JavaScript, or URL sinks.

## Current behavior

The live runtime writes text with `textContent`, accepts specific property, class, and ARIA bindings, and calls registered action functions by name. Its SSE patches also write through `textContent`. [Live browser runtime](../../pkg/client/live.js)

## Release decision

Review any authored JS or Go WASM that mutates the DOM. Keep externally supplied values in text or typed bindings and avoid handing them to script or HTML sinks.

## Verification

Verify in a browser by sending a string containing markup to a live text slot and confirming DevTools shows a text node.
