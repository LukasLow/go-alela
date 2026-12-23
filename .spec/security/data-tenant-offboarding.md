# Tenant offboarding and ownership transfer

Status: External

## Risk

Removing a tenant member can leave export links, integration credentials, scheduled work or last-owner privileges active.

## Current behavior

Alela offers individual session logout and request-level policy callbacks. The application owns tenant membership records and derived grants. [Session lifecycle](../../pkg/session/session.go) · [Authorization helper](../../pkg/security/authorize.go)

## Release decision

Define ownership transfer, last-owner safeguards, membership revocation and cleanup of delegated credentials. Ensure jobs check current membership before acting for a removed member.

## Verification

Remove a member with existing sessions, scheduled exports and a scoped token. Attempt each operation afterward and verify that an administrator cannot accidentally eliminate the last recoverable owner.
