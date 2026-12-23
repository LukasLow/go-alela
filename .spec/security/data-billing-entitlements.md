# Billing state and product entitlements

Status: Open

## Risk

A browser-controlled plan value or a delayed payment update can grant features, accumulate charges or remove legitimate access prematurely.

## Current behavior

The authorization callback can consult application state. No billing integration, plan model or entitlement synchronization is included. [Policy callback](../../pkg/security/authorize.go)

## Release decision

Keep authoritative plan and entitlement records on the server. Reconcile provider events and tie limits to current entitlement state under the same authorization and transaction rules as other tenant data.

## Verification

Alter a submitted plan field, deliver old provider events after newer ones and simulate a delayed renewal. Check feature access, paid balances and customer history against provider truth.
