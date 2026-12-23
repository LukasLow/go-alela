# Authentication and principals

Status: Partial

## Risk

An attacker can act as another user when a request value becomes the authenticated principal.

## Current behavior

Secure sessions can hold a principal established by a handler. The authorization helper retrieves this principal and applies an application policy. The Security Lab deliberately demonstrates session changes with fictional identity data. [Authorization helper](../../pkg/security/authorize.go) · [Security Lab](../../examples/web-security/server/lab.go)

## Release decision

Bind login to an identity provider or credential verifier. Resolve a stable account identifier, establish it only after successful verification, and rotate the session before attaching privileges.

## Verification

Attempt login with a forged account identifier and invalid credentials. Verify the session contains no principal. Complete a successful login and verify the preceding session identifier cannot exercise the new privileges.
