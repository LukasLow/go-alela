# Trusted Types for browser injection sinks

Status: Opt-in

Authored scripts can introduce DOM XSS by passing strings to browser injection sinks.

## Current behavior

`RequireTrustedTypes` configures CSP to require Trusted Types for script sinks and allow the policy name `alela`. Browser support determines enforcement. Any sanitizer or named policy comes from the application. [Security profile](../../pkg/security/profile.go), [browser runtime](../../pkg/client/live.js)

## Release decision

Test target browsers and review any policy you install. Avoid permissive passthrough policies and continue to use safe DOM sinks.

## Verification

Verify on a supporting browser that the CSP contains both directives and that an untrusted string assignment to a protected sink is rejected.
