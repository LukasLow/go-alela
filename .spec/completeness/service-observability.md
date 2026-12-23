# Service measurements

Status: External

Maintainers need visibility into latency, errors and saturation per route and site.

## Current behavior

Server start and render failures are logged. There is no standard metrics endpoint, tracing exporter or service-level dashboard.

[pkg/web/server.go](../../pkg/web/server.go) · [pkg/live/page.go](../../pkg/live/page.go)

## Release decision

Instrument route patterns and status classes. Measure connection lifetime separately from request latency. Limit label cardinality.

## Verification

Trigger one loader failure, one reconnect and one slow request in staging. Confirm they appear under stable route labels and the correct site.
