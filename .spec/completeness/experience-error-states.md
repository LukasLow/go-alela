# Errors, missing pages and recovery

Status: Partial

People who encounter a failure need to know whether content is missing, a submission failed, or they can safely retry.

## Current behavior

The router supports an authored `+404.alela` fallback. Loader failures produce an HTTP error, and the optional runtime can send form failures to an authored alert. See [route dispatch](../../pkg/routes/dispatch.go), [page responses](../../pkg/live/page.go) and [live form handling](../../pkg/client/live.js).

## Release decision

Write actionable error and recovery messages. Preserve safe user input, show the next useful action, keep status codes correct, and avoid exposing internal details.

## Verification

Visit an unknown URL, trigger validation and simulate a server or network failure. Check the HTTP status, message, keyboard focus and the recovery path for each case.
