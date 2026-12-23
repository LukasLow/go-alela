# Server-rendered performance

Status: Default

Readers should receive meaningful HTML promptly, including on visits with a cold browser cache.

## Current behavior

Generated pages render in Go and write buffered HTML. The live package reuses document buffers under its capacity threshold. See [page rendering](../../pkg/live/page.go) and [generated handlers](../../pkg/build/generate.go).

## Release decision

Keep expensive loader work bounded and avoid constructing large responses for hidden or paginated content. Measure data fetching and rendering together under representative load.

## Verification

Measure time to first byte with a warm and cold server and run a concurrent representative workload. Compare loader latency, response size and allocation profiles.
