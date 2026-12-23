# Roles, delegation and privilege changes

Status: Open

## Risk

An account can elevate itself when role assignments accept a user-supplied role or when a delegated grant exceeds the grantor’s authority.

## Current behavior

The policy callback in `Authorize` can enforce rules. The framework supplies no role hierarchy, delegated authorization store or role-change workflow. [Authorization helper](../../pkg/security/authorize.go)

## Release decision

Define capability grants, resource scope and grantor authority. Evaluate current roles for sensitive actions and invalidate or recompute derived privileges after a role is changed.

## Verification

Attempt self-promotion, delegation to a different tenant and a protected action immediately after demotion. Compare the resulting grants and stored history with the intended policy.
