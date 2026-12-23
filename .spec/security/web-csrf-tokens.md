# CSRF tokens for cookie-authenticated forms and fetches

Status: Opt-in

Browser form submission and scripted requests can carry cookies when a third-party page initiates the write.

## Current behavior

The package can issue a Secure host-prefixed token cookie, check a matching token header or form field, and reject ambiguous or invalid values. The checks bind to the request origin. [CSRF token handling](../../pkg/security/csrf.go), [form integration](../../pkg/security/forms.go)

## Release decision

Use the token check for every cookie-authenticated mutation. Integrate rotation or clearing with privilege changes and send tokens only to the same origin.

## Verification

Verify with `go test ./pkg/security -run TestCSRFRejectsDuplicateAndInvalidTokens`. Exercise both the native form and header paths over HTTPS. Submit a valid cookie with no token, a mismatched token, multiple token sources with conflicting values, and an old form following renewal. Assert zero protected writes.
