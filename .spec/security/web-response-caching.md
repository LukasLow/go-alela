# Browser and intermediary response caching

Status: Default

Caching a personalized or nonce-bearing response can disclose a user's data or reuse browser security metadata across visitors.

## Current behavior

Generated HTML and responses involving request cookies, Authorization, or Set-Cookie receive `private, no-store`. Cookie-related responses add `Vary: Cookie`. Built-in SSE uses `no-store`. [Response policy](../../pkg/security/profile.go), [SSE defaults](../../pkg/live/sse.go)

## Release decision

Review personalized responses that use custom identity headers, query credentials, or non-HTML media. Ensure CDN configuration honors response cache controls.

## Verification

Verify headers on identical URLs requested anonymously and as two test users. Confirm the intermediary never serves one user's representation to the other.
