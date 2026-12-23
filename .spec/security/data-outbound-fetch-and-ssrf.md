# Outbound fetch and server-side request forgery

Status: External

## Risk

A user-controlled URL can cause the application to contact internal services or expose credentials during redirects and retries.

## Current behavior

Puls validates the shape of monitor URLs and simulates check results. It has no network probing worker or outbound destination policy. [Puls URL validation](../../examples/saas/server/http.go) · [Synthetic monitor updates](../../examples/saas/server/store.go)

## Release decision

For a real fetch feature, establish destination and address policy before requesting content and after redirects. Bound response size and time, and avoid sending private credentials to user-selected destinations.

## Verification

Use controlled internal and external fixtures, DNS changes and redirect chains. Confirm each disallowed destination receives zero requests and approved targets receive only the expected headers.
