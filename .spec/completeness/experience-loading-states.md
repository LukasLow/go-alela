# Loading and pending feedback

Status: Partial

Users need to know when work is in progress and whether another action would create a duplicate.

## Current behavior

The optional live form handler tracks a pending submission through `data-busy`. Werkraum surfaces connecting and refresh-pending states during live updates. See [live form handling](../../pkg/client/live.js) and [Werkraum status updates](../../examples/werkraum/static/board.js).

## Release decision

Add visible and accessible progress feedback where waits matter. Preserve existing content, prevent harmful duplicate actions, and clear the waiting state on success, error or cancellation.

## Verification

Throttle the network and submit twice in quick succession. Verify one logical action, meaningful pending feedback and usable controls after either result.
