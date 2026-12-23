# Account suspension and deletion

Status: Open

## Risk

An account marked inactive can retain old sessions, tenant memberships, grants, or pending jobs.

## Current behavior

The session manager can revoke one current identifier and the authorization helper can query application state. There is no built-in account lifecycle dispatcher. [Session lifecycle](../../pkg/session/session.go) · [Authorization helper](../../pkg/security/authorize.go)

## Release decision

Define suspension and deletion as account transitions. Apply them to membership, credentials, background jobs and derived records, and add an account-wide revocation mechanism if needed.

## Verification

Suspend an account with two sessions and a pending write. Attempt new sign-in, read, and commit from both existing sessions. Check the defined deletion schedule for active and derived data.
