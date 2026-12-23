# Generated source and cache integrity

Status: Partial

A stale or substituted generated file can reintroduce a deleted route or leak another site's metadata.

## Current behavior

Current builds use fresh project directories. The development fingerprint uses names, timestamps and sizes. Projects using alela/routes reuse compiled views during dev by path, package, symbol and source digest. The bundler compares the zz_output inventory with a local manifest before replacing the generated tree. This detects accidental edits. Anyone with write access to the manifest can change it. There is no persistent compiler cache or concurrent writer lock. See [ownership](../../pkg/build/ownership.go) and [view cache](../../pkg/build/cache.go).

[pkg/build/build.go](../../pkg/build/build.go) · [cmd/alela/main.go](../../cmd/alela/main.go)

## Release decision

Treat generated Go as executable input. Verify cached output digests and compiler identity. Never promote untrusted CI caches to a privileged build. See [invalidation design](../04-project-layout.md).

## Verification

Compare a clean and incremental build after deletion, rename, config change, same-size edits and an altered output file. Compare the exposed routes and public bytes as well as file lists.
