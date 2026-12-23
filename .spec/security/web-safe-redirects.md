# Open redirects and safe destinations

Status: Opt-in

Redirects driven by untrusted values can send visitors to look-alike sign-in pages or disclose tokens through a crafted destination.

## Current behavior

`security.SafeRedirect` validates origin-relative paths or HTTPS URLs with explicitly allowed full authorities. It rejects user information, control characters, backslashes, and ambiguous network-path references. [Redirect validation](../../pkg/security/origin.go)

## Release decision

Call it before redirecting with an untrusted `next` or return URL. Define allowed authorities per flow and avoid forwarding privacy-sensitive query values.

## Verification

Verify with `go test ./pkg/security -run TestSafeRedirect` and confirm a rejected destination results in a fixed local fallback or an error.
