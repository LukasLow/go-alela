# Cross-origin resource sharing

Status: Open

An overbroad CORS policy can expose authenticated response bodies to an untrusted site.

## Current behavior

The generated profile performs server-side origin checks and the live browser client restricts its stream URLs to the page origin. A CORS allowlist and preflight handling require an application or edge policy. [Origin guard](../../pkg/security/origin.go), [wrapper](../../pkg/security/profile.go), [live runtime](../../pkg/client/live.js)

## Release decision

When an API is intentionally cross-origin, use a narrowly scoped application or edge policy. Verify that both request-time origin checks and response headers allow the intended cross-origin caller.

## Verification

Verify a cross-origin browser request and preflight with approved and unapproved origins. Check credentials and cache variation in any enabled policy.
