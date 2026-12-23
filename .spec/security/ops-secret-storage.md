# Runtime secret storage and rotation

Status: External

A compromised config file, process dump or snapshot can expose long-lived signing keys and user records.

## Current behavior

The signer accepts keys and supports rotation. Session snapshot permissions protect local access. Alela does not provision a secret manager or encrypt arbitrary configuration.

[pkg/security/signed.go](../../pkg/security/signed.go) · [pkg/session/README.md](../../pkg/session/README.md)

## Release decision

Inject scoped secrets at runtime using the deployment platform. Track key owners, rollback windows, expiry and recovery procedures. Keep credentials out of templates and logs.

## Verification

Rehearse replacing one key without rebuilding the executable. Retire the old key and confirm new instances no longer accept its expired trust window.
