# Billing webhook authenticity and idempotency

Status: External

## Risk

An unverified or replayed payment event can modify entitlements or duplicate financial effects.

## Current behavior

Alela supplies file-based action routing and general signed claims. Provider-specific webhook verification and event deduplication are application integrations. [API routing](../../pkg/routes/README.md) · [Claims guide](../../pkg/security/CLAIMS.md)

## Release decision

Use the provider’s documented verification library against the required input. Bind events to the customer, environment and operation, and persist the event identifier with its business effect.

## Verification

Validate provider fixtures, then present duplicates, stale events, events for another account and altered payloads. Verify effects are idempotent and only the intended tenant changes.
