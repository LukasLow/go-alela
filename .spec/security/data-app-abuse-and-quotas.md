# Application abuse and tenant quotas

Status: Partial

## Risk

An attacker can exhaust shared application resources through valid but repeated sign-ins, writes, reads or long-running jobs.

## Current behavior

Puls demonstrates limits on sessions and monitors, and the typed form parser caps input. These controls cover their own allocations. There is no generic per-principal rate or cost policy. [Demo session capacity](../../examples/saas/server/session.go) · [Monitor capacity](../../examples/saas/server/store.go) · [Form limits](../../pkg/security/forms.go)

## Release decision

Define budgets for actions, tenants and identities. Limit account creation, sign-in, invitations, exports and jobs according to cost. Decide how over-limit requests recover.

## Verification

Exceed one tenant’s mutation and export budgets while another tenant works. Verify bounded queue and storage growth, predictable responses and continued availability for unrelated tenants.
