# Tenant invitations and membership acceptance

Status: Open

## Risk

An invitation can be forwarded, replayed or used to create membership in a tenant chosen by the recipient.

## Current behavior

The claims package supports purpose and expiry, while the Puls demo simply issues a session for one of two fictional workspaces. There is no invitation or membership acceptance workflow. [Signed claims](../../pkg/security/signed.go) · [Demo session issuance](../../examples/saas/server/session.go)

## Release decision

Persist an invitation with tenant, role, intended recipient, issuer, expiration and revocation. Verify issuer authority and consume it inside the same transaction that creates membership.

## Verification

Accept twice concurrently, alter the tenant or role, and accept after revocation or after the inviter loses rights. Check the final membership table.
