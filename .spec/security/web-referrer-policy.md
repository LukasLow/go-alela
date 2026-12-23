# Referrer disclosure

Status: Default

Cross-origin navigations can disclose a sensitive URL path or query in the Referer header.

## Current behavior

Generated responses set `strict-origin-when-cross-origin`. Same-origin requests can still carry the full URL. [Response profile](../../pkg/security/profile.go)

## Release decision

Avoid placing credentials or private record identifiers in URLs. Review application redirects and reverse proxies that can emit a different referrer policy.

## Verification

Verify the policy header and observe a navigation from a path with a harmless test query to a second HTTPS origin. Confirm that only the source origin is sent.
