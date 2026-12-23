# CSP report-only and violation collection

Status: Opt-in

A policy change can break a page, while a publicly writable violation collector can ingest attacker-controlled or sensitive data.

## Current behavior

The security profile supports `ReportOnly` mode and an optional origin-relative `ReportURI`. HTTP request guards still apply in report-only mode. The framework leaves collection and retention to the application or its operator. [Policy options and header construction](../../pkg/security/profile.go)

## Release decision

Use report-only mode for a bounded migration. Apply payload size, privacy, and retention controls to the reporting endpoint, then enable enforcement.

## Verification

Verify with `go test ./pkg/security -run TestStrictAndReportOnlyProfiles` and trigger a policy violation in a browser against a disposable collector.
