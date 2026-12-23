# Security monitoring and alerting

Status: External

Auth failures, anomalous stream growth and repeated policy rejections need actionable detection.

## Current behavior

The profile can emit incident IDs on recovered failures. It does not aggregate authentication events, monitor privileged changes or page an operator.

[pkg/security/profile.go](../../pkg/security/profile.go) · [pkg/live/page.go](../../pkg/live/page.go)

## Release decision

Track security outcomes by stable route, site and status class. Limit identity labels and retention. Alert on abnormal changes and verify access to telemetry.

## Verification

Generate a controlled burst of denied staging requests. Verify one actionable notification, no bearer values and a traceable incident identifier.
