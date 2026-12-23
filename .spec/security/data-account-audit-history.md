# Account and tenant audit history

Status: External

## Risk

Users and administrators can miss privilege or data changes when operations leave no durable, scoped trace.

## Current behavior

The HTTP error path supplies incident references and the demo tracks data revisions. Neither facility is a product audit-log store. [Incident handling](../../pkg/security/profile.go) · [Puls revisions](../../examples/saas/server/store.go)

## Release decision

Capture actor, tenant, action, resource and outcome for sensitive events. Restrict audit reads, keep secret contents out of records and define retention and correction procedures.

## Verification

Perform a role change, failed access attempt, token revoke, export and deletion. Check audit completeness, privacy, actor attribution and cross-tenant read protection.
