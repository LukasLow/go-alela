# Signed tokens and purpose boundaries

Status: Opt-in

## Risk

A token approved for one operation can authorize a different operation when all consumers accept the same signed context.

## Current behavior

`Signer` binds a purpose and expiry to the payload, supports verification with rotated keys and exposes deterministic test clocks. The payload is readable to holders. [Implementation](../../pkg/security/signed.go) · [Wire and rotation tests](../../pkg/security/signed_test.go)

## Release decision

Define a distinct purpose per token family and verify the expected subject, tenant and object. Keep private information out of claim payloads and limit input length at the action boundary.

## Verification

Use a valid token from another purpose, change the payload, cross the exact expiry boundary and verify a token against both active and retired key sets.
