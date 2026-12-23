# Accessible status announcements

Status: Opt-in

Updates such as saves, validation and reconnection should be discoverable without forcing the user to move focus.

## Current behavior

The live runtime writes text to authored elements. Studio puts its live count in an `aria-live="polite"` output, and Werkraum provides a connection status region. See [the runtime](../../pkg/client/live.js), [Studio](../../examples/sites/sites/studio/routes/+page.alela) and [Werkraum](../../examples/werkraum/routes/+page.alela).

## Release decision

Preserve the live region before changing its contents. Use a short informative message and choose urgency for the user consequence. Avoid announcing every animation or counter tick.

## Verification

With a screen reader, submit a form and interrupt a stream. Verify that success, failure and reconnection are announced once each without moving focus.
