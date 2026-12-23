# HTTP comparison

Baseline `a2fe9c0` and the performance branch use the same 100-product fixture. The third server uses Svelte 5.57.2 SSR on Bun 1.4.3. See the [fixture notes](../README.md) for header and body differences. This run measures HTTP throughput, not the Puls dashboard or browser hydration.

| Endpoint | Server | Req/s | p50 µs | p95 µs | p99 µs | Errors |
|---|---|---:|---:|---:|---:|---:|
| /dyn | Alela main | 37554 | 555 | 2090 | 5363 | 0 |
| /dyn | Alela perf/benchmax | 51312 | 452 | 1618 | 3982 | 0 |
| /dyn | Svelte / Bun | 35784 | 819 | 1622 | 2993 | 0 |
| / | Alela main | 61750 | 363 | 1394 | 3819 | 0 |
| / | Alela perf/benchmax | 62379 | 369 | 1344 | 3838 | 0 |
| / | Svelte / Bun | 73280 | 356 | 933 | 2033 | 0 |

## Go handler without network transport

| Endpoint | Server | ns/op | Bytes/op | Allocations/op |
|---|---|---:|---:|---:|
| /dyn | Alela main | 11098 | 4472 | 225 |
| /dyn | Alela perf/benchmax | 5646 | 1055 | 14 |
| / | Alela main | 1721 | 1176 | 21 |
| / | Alela perf/benchmax | 1294 | 968 | 10 |

## Reproduction

Run `benchmarks/compare/run.sh` from the performance branch. It uses git archive to build the baseline in a temporary directory, then builds the current working tree. No checkout is changed. The handler test uses a reusable response sink on macOS ARM64. Each median covers three 500 ms Go benchmark samples.

Docker runs each Linux ARM64 server with one CPU and 512 MiB. The load generator has two CPUs, shares the target network namespace, and uses 32 concurrent HTTP/1.1 keep-alive clients. Each sample has one second of warmup with eight clients followed by four seconds of measurement. Order rotates so each server occupies each position once. The table shows medians of the three per-run statistics and sums of errors. Short windows, CPU throttling and local background work can affect the measurements.

The dynamic endpoint renders every request. The cached endpoint reuses its HTML. No special-case renderer, response cache or security exception is added by the branch.

[HTTP samples](requests.log) · [Baseline handler](baseline-micro.log) · [Candidate handler](candidate-micro.log)
