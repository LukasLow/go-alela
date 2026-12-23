# Account recovery and credential reset

Status: Open

## Risk

A recovery flow with weak identity checks can take over an account and leave existing attacker sessions active.

## Current behavior

Purpose-bound signed claims and individual session revocation are available. The framework has no recovery workflow, account credential registry, or account-wide revocation index. [Signed claims](../../pkg/security/signed.go) · [Session lifecycle](../../pkg/session/session.go)

## Release decision

Issue separate recovery and address-change proofs with expiration and single-use redemption. Revoke applicable sessions, notify the owner and apply recovery-specific rate limits.

## Verification

Redeem the same proof concurrently, try it for a different account and try it after recovery completes. Check that the selected old sessions and reset proofs have become unusable.
