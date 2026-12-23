---
name: benchmarks
description: Measure go-alela allocations and HTTP performance or compare equivalent Alela and Svelte on Bun workloads.
---

Read benchmarks/README.md. First isolate the cost with `go test -run '^$' -bench . -benchmem -count=5 ./benchmarks`. Compare identical cases before and after the change. Use the paired Docker runner for throughput and latency. Keep raw samples and include the revision, environment, client count, cache policy, error count and latency. Report regressions and variation across rounds. Keep the Svelte lockfile fixed and use its Docker build only.
