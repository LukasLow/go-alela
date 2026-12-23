# Incident response and disclosure

Status: External

A working disclosure route is useful only when reports reach someone able to triage, contain and recover.

## Current behavior

The optional security.txt endpoint advertises contact and expiry. The server can log panic identifiers. No operational incident process is provided.

[pkg/completeness/site.go](../../pkg/completeness/site.go) · [pkg/security/profile.go](../../pkg/security/profile.go)

## Release decision

Assign responders, escalation contacts and procedures for revocation, key rotation, evidence handling, customer communication and recovery. Link to the [public discovery entry](../completeness/discovery-security-contact.md).

## Verification

Send a scheduled exercise report to the designated test inbox. Verify acknowledgement, ownership, escalation and closure without exposing account information.
