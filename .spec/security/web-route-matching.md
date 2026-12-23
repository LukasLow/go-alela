# Route matching and HTTP method boundaries

Status: Default

Ambiguous routes can select a less-protected handler, and conflating 404 with method errors can obscure accidental exposure.

## Current behavior

The scanner validates conflicting route patterns and the dispatcher registers method-qualified patterns with Go ServeMux. It preserves method handling and restricts custom fallbacks to 404. [Route scanner](../../pkg/routes/scan.go), [dispatch and fallback](../../pkg/routes/dispatch.go)

## Release decision

Validate PathValue data before using it as an identifier, and enforce authorization in the selected handler. Review static, dynamic, and catch-all patterns together.

## Verification

Verify with `go test ./pkg/routes -run 'TestScanRejectsConflicts|TestScanAndDispatch'`. Check a conflicting fixture and an unsupported method on a valid resource.
