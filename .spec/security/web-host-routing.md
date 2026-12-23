# Host routing and virtual-host boundaries

Status: Default

Host header manipulation can select an unintended tenant or influence generated absolute links.

## Current behavior

The dispatcher normalizes the HTTP Host authority, maps configured aliases to site-specific handlers, and returns 421 for unknown hosts in a configured multisite application. A root site without configured hosts uses a wildcard and an explicit host allowlist is available through the security profile. [Host dispatch](../../pkg/routes/dispatch.go), [site discovery](../../pkg/routes/scan.go), [host policy](../../pkg/security/profile.go)

## Release decision

Set explicit production hostnames at the application or edge. Generate security-sensitive absolute links from a configured public base URL.

## Verification

Verify with `go test ./pkg/routes -run 'TestScanAndDispatch|TestDuplicateHostConfiguration'`. Check that wrong hosts receive 421 through the deployment proxy as well.
