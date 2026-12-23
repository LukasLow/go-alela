# Clickjacking and embedded pages

Status: Default

A malicious site can place a transparent frame over a lure and trick a signed-in visitor into clicking a sensitive action.

## Current behavior

Generated responses set CSP `frame-ancestors 'none'` and `X-Frame-Options: DENY`. The response policy owns these headers. [Security headers](../../pkg/security/profile.go)

## Release decision

Keep the protection on authenticated surfaces and verify that the edge preserves it. Design an explicitly reviewed surface if legitimate framing is required.

## Verification

Verify response headers with an HTTP client and use a test page on a second origin to confirm the protected page cannot be framed.
