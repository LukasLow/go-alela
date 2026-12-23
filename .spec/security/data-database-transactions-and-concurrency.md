# Transactional checks and concurrent writes

Status: External

## Risk

Two requests can pass an application check and both commit an operation intended to occur once.

## Current behavior

Session and demo stores serialize their own mutations. The authorization helper advises rechecking mutable permissions inside the application transaction. There is no transaction spanning application records and sessions. [Disk commit](../../pkg/session/durable.go) · [Authorization contract](../../pkg/security/authorize.go)

## Release decision

Place authorization, uniqueness, version checks and durable side effects inside the correct transaction. Represent idempotent retries and outbox work as persisted records when needed.

## Verification

Use barriers to race stock, membership or quota updates. Revoke authorization before one transaction commits and retry after an interrupted response. Verify invariants in storage.
