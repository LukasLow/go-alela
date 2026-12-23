# Privacy minimization and user data exports

Status: External

## Risk

A data export can reveal another tenant’s records or include sensitive values that the requester never needed.

## Current behavior

Puls limits exported monitor snapshots to the authenticated workspace. The session lab saves only selected fields from its form. Generic user data export and data classification are application responsibilities. [Puls snapshot isolation](../../examples/saas/server/store.go) · [Session lab field selection](../../examples/web-security/server/lab.go)

## Release decision

Inventory personal and secret fields. Apply current authorization to export generation and to any later download, and define exactly which fields and linked records are included.

## Verification

Create two users and two tenants with distinctive markers. Compare exported archives against the allowed field list, then try redemption after sharing or membership revocation.
