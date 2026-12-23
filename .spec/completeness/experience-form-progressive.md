# Native form submission and enhancement

Status: Opt-in

Core submissions should remain possible if script is blocked, delayed or unavailable.

## Current behavior

Alela routes serve native form actions. The optional `data-live-form` runtime submits FormData and emits success or error events. See [file-based routes](../../pkg/routes/README.md), [live form handling](../../pkg/client/live.js) and [the Werkraum editor](../../examples/werkraum/components/editor.alela).

## Release decision

Use a real form action and method. Keep server-side validation and response handling independent of the client enhancement. Provide clear progress and success feedback for the enhanced submission.

## Verification

Disable JavaScript, submit a form and verify validation and persistence. Enable JavaScript and repeat on a slow connection, including a failed submission.
