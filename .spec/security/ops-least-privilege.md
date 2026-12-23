# Runtime isolation and least privilege

Status: External

A request handler runs with all permissions of the server process. Logical site boundaries do not isolate arbitrary Go code.

## Current behavior

One process can host many site handlers. Owner-only session files reduce local exposure. Application handlers share the process, filesystem permissions and network identity.

[pkg/web/server.go](../../pkg/web/server.go) · [pkg/session/disk_unix.go](../../pkg/session/disk_unix.go)

## Release decision

Use a restricted account, read-only release assets, narrow storage access and separate deployments for mutually untrusted workloads.

## Verification

List the actual service identity, mounts, permitted outbound services and writable locations. Confirm unrelated application stores are inaccessible from that identity.
