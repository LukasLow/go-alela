# Service credentials and scoped API tokens

Status: Open

## Risk

A long-lived integration secret can obtain broad access when its permissions and revocation are tied to an employee’s interactive session.

## Current behavior

The signer and session manager provide general building blocks. The app bearer example demonstrates a demo login and contains no scoped service-account registry. [Signed claims](../../pkg/security/signed.go) · [Puls session implementation](../../examples/saas/server/session.go)

## Release decision

Issue tokens to service principals with tenant, resource, action and expiry boundaries. Allow rotation and revocation without changing interactive accounts, and retain only appropriate credential representations.

## Verification

Use a read-only token for a write, use an allowed operation in a foreign tenant and repeat requests after expiry and revocation. Verify rejected calls leave storage unchanged.
