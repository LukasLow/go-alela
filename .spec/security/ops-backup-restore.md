# Backups and safe recovery

Status: External

Restoring an old snapshot can resurrect revoked sessions or deleted data.

## Current behavior

Local stores have different durability models. Session documentation warns against restoring expired trust. There is no unified backup or recovery facility.

[pkg/session/README.md](../../pkg/session/README.md) · [examples/werkraum/README.md](../../examples/werkraum/README.md)

## Release decision

Encrypt backups, restrict access and test restore in isolation. Keep authentication invalidation and deletion records independent from an older data backup.

## Verification

Restore to a disposable environment. Verify revoked credentials stay invalid, deletion records are reapplied, tenant boundaries hold and backups are retired on schedule.
