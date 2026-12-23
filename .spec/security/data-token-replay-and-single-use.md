# Replay and single-use proofs

Status: Partial

## Risk

A valid proof can be used repeatedly or concurrently when expiration is its only limit.

## Current behavior

Signed claims have exclusive expiration and sessions support identifier rotation and revocation. Signed claims themselves have no redemption registry. [Claims guide](../../pkg/security/CLAIMS.md) · [Session lifecycle](../../pkg/session/session.go)

## Release decision

Persist a redemption identifier or version and consume it atomically with the protected action. Make replay behavior explicit for confirmation, recovery, invitation and billing flows.

## Verification

Send the same valid proof concurrently and retry after the first response is lost. Count writes in the backing store and check that the corresponding effect occurs exactly once.
