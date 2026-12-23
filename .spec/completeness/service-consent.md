# Optional tracking controls

Status: External

Users need working choices for optional tracking or third-party content where applicable.

## Current behavior

The runtime supplies bindings and CSP, without a consent registry or tag manager. A CSP allow rule alone does not express a visitor choice.

[pkg/client/live.js](../../pkg/client/live.js) · [pkg/security/profile.go](../../pkg/security/profile.go)

## Release decision

Classify optional integrations. Provide a way to change choices and avoid loading integrations before the applicable decision.

## Verification

Record requests before choice, after refusal, after approval and after withdrawal. Check fresh tabs, restored sessions and embedded content.
