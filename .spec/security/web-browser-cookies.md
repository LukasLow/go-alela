# Browser cookie scope and flags

Status: Opt-in

A broadly scoped cookie can accompany requests to unintended hosts or become visible to scripts and insecure transport.

## Current behavior

`SecureSessions` forces Secure and defaults to a host-prefixed cookie. Session cookies are host-only, HttpOnly, and SameSite=Lax by default. The HTTPS CSRF cookie is also host-scoped and uses a separate name. [Secure session wrapper](../../pkg/security/profile.go), [session cookie settings](../../pkg/session/session.go), [CSRF cookie](../../pkg/security/csrf.go)

## Release decision

Install HTTPS session middleware for production and review SameSite changes against the intended navigation flow. Use suitably scoped flags for cookies your application writes itself.

## Verification

Verify browser storage on the public HTTPS host and inspect `Set-Cookie` for Secure, HttpOnly on the session cookie, Path=/, SameSite, and absence of Domain.
