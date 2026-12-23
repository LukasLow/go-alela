# Data retention and erasure

Status: External

## Risk

Expired records can remain in exports, logs, attachments, queues or snapshots after the primary row is removed.

## Current behavior

Session expiration controls session access and expired records can be pruned. Durable snapshots contain application values in plaintext and can also be retained by external storage. [Session expiry](../../pkg/session/session.go) · [Durable storage limits](../../pkg/session/README.md)

## Release decision

Define retention periods and deletion semantics for every data category, including backups and derived data. Preserve required records with independent access controls and a recorded policy.

## Verification

Seed a deletion marker in primary data, an index, a task queue and an export. Run the lifecycle workflow and verify each copy follows its specific schedule.
