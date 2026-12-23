# HTTP follow-up against f5ea597

## Paired HTTP measurements

[Raw samples](requests.csv) include counts, errors, payload sizes and p50/p95/p99 in microseconds. The table uses the median of three throughputs and the median of three per-round p95 values. Percentages compare throughput medians. A lower p95 is better.

| Case | Clients | Rounds | Alela req/s | Bun req/s | Alela vs Bun | Alela p95 µs | Bun p95 µs | Base req/s | Alela vs base | Base p95 µs |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| cached | 1 | 3 | 23,422 | 30,475 | -23.1% | 59 | 42 | 23,595 | -0.7% | 58 |
| cached | 32 | 3 | 62,965 | 65,636 | -4.1% | 1,285 | 1,036 | 62,206 | +1.2% | 1,315 |
| ssr | 1 | 3 | 21,230 | 21,512 | -1.3% | 62 | 61 | 21,766 | -2.5% | 61 |
| ssr | 32 | 3 | 56,537 | 31,984 | +76.8% | 1,521 | 1,846 | 56,616 | -0.1% | 1,535 |
| static | 1 | 3 | 23,145 | 31,320 | -26.1% | 58 | 42 | 23,258 | -0.5% | 57 |
| static | 32 | 3 | 63,778 | 68,066 | -6.3% | 1,321 | 1,015 | 63,108 | +1.1% | 1,326 |

The integrated revision **61d0edf** recorded one throughput win over Bun in six configurations. Across all servers, **6,749,407 measured requests had zero errors** in 54 samples. At 32 clients dynamic SSR led Bun by 76.8% with a lower p95. The baseline already had that advantage. Bun had higher throughput and lower p95 in all five other configurations.

Relative to f5ea597 all three single-client medians fell (0.5–2.5%) and p95 rose by 1 µs each. At 32 clients cached HTML and CSS gained 1.2% and 1.1%, while SSR lost 0.1%. All three 32-client p95 medians improved by 5–30 µs. With only three short runs and shared CPU scheduling, these small differences do not establish an overall HTTP improvement. The ordinary CSS request has little reader contention on a one-CPU server, and the product fixture rarely needs HTML replacements.

### Throughput ranges across rounds

| Case | Clients | Base req/s | Alela req/s | Bun req/s |
| --- | ---: | ---: | ---: | ---: |
| cached | 1 | 22,755–23,778 | 23,320–23,684 | 29,640–30,984 |
| cached | 32 | 61,795–62,264 | 62,348–63,851 | 64,900–67,579 |
| ssr | 1 | 21,385–21,810 | 21,066–21,657 | 20,870–22,126 |
| ssr | 32 | 56,556–56,917 | 55,659–57,055 | 31,442–32,118 |
| static | 1 | 22,995–23,286 | 23,135–23,426 | 31,267–31,861 |
| static | 32 | 62,952–63,610 | 60,105–64,221 | 67,916–68,586 |

## Reproduction

Run from the repository root with the archived Linux ARM64 server from f5ea597 (SHA-256 `8e932541a45ad4b96e924568439270d0f2b48acdf21becafe6448cf06dc0c185`). Both Go builds use Go 1.27.4. The unchanged comparison uses Svelte 5.57.2 on Bun 1.4.3.

```sh
python3 benchmarks/paired.py --baseline /tmp/speedmaxxing/reports/server-f5ea597 --rounds 3 --seconds 3 --output benchmarks/results/http-f5ea597/requests.csv
python3 benchmarks/summary.py benchmarks/results/http-f5ea597/requests.csv
```

Docker 29.8.2 on ARM64, one CPU and 512 MiB per server, two CPUs for the load generator. Each case rotates base / Go / Bun, Go / Bun / base, Bun / base / Go. Each sample has one second of warm-up and three seconds of uncompressed keep-alive traffic. The runner checks CSS bytes or ordered product content, MIME, caching, security policies and nonce renewal before timing, then status and length under load. CSS is served from memory without a Cache-Control header. Both HTML cases send private, no-store. Only / reuses server-rendered HTML. /dyn renders 100 products per request. Svelte markers and whitespace change the HTML size.

## Scope and source checks

The HTTP fixture has no site.json. Only focused benchmarks measure configured routing. The local Axum snapshot (6627d33) resolves a path to captures and a route ID. The earlier Alela probe suggested avoiding a second match on ordinary configured paths. Bun (c6da4a4d) can batch small in-memory responses on its fetch path. This run does not count syscalls. Svelte (10fdca7) combines row fragments and applies context-specific escaping. Alela keeps its five-character contract.

Gitea (6dc95c3, modules/public/public.go) negotiates precomputed gzip content. Miniflux (61f750b, internal/ui/static_stylesheet.go) looks up stylesheet bundles by name and passes a checksum for ETag handling. Neither compression nor a client cache shortcut was added to the comparison. These source reviews informed the experiments. Only the three servers above were timed over HTTP.

## Local measurements

Go 1.27.4, darwin/arm64, Apple M1 Max. Each row reports five-sample medians in ns/op. These isolated runs use different harnesses and CPU settings. Compare within rows only. Short timings can move with background load.

- Configured dispatch uses the same protected handler and tests with f5ea597 dispatch.go supplied by a Go overlay, then the merged implementation (300 ms per run). Literal GET dispatch stays inside publication middleware. The outer ServeMux and original fallback writer remain in place to preserve redirects, optional writer interfaces and unconfigured behavior.
- Embedded GET uses RunParallel with one and eight workers. Readers load an immutable snapshot. Filling the cache serializes misses and copies a map of up to 256 entries, sharing bodies. The total body limit remains 4 MiB with at most 64 KiB per file. Cold fills can cost more. The protected static control includes response recording. The new WASM case reproduced a negotiation failure on the baseline and passed after excluding WASM from ordinary hits.
- Dynamic SSR uses 100 rows and a reused document buffer, one CPU, 300 ms per run. Baseline calls WriteString with RenderText, candidate calls WriteText. Both preserve the five fragment boundaries. Direct escaping avoids temporary strings on the document path. Buffer growth can still allocate. The new five-entity table must stay aligned with html.EscapeString. The original SSR checkout included the routing merge. Its compiler and live sources matched f5ea597 exactly and the isolated patch was replayed byte-for-byte on f5ea597 before merging.
- The final HTTP recorder control uses the full benchmarks package at f5ea597 and 61d0edf with default CPU settings. The isolated protected static result and the integrated recorder result differ enough to discourage attributing a small single-worker gain to the cache alone.

### Configured dispatch

[Before](routes-before.txt) · [After](routes-after.txt)

| Case | Before ns/op | After ns/op | Time change | Allocations/op before → after |
| --- | ---: | ---: | ---: | ---: |
| exact-10 | 1,141.00 | 950.10 | -16.7% | 11 → 11 |
| exact-fallback-10 | 1,132.00 | 951.20 | -16.0% | 11 → 11 |
| param-10 | 1,432.00 | 1,069.00 | -25.3% | 21 → 12 |
| param-fallback-10 | 1,531.00 | 1,184.00 | -22.7% | 22 → 13 |

### Embedded GET

[Before](embedded-static-before.log) · [After](embedded-static-after.log)

| Case | Before ns/op | After ns/op | Time change | Allocations/op before → after |
| --- | ---: | ---: | ---: | ---: |
| plain | 1,121.00 | 1,113.00 | -0.7% | 7 → 7 |
| plain-8 | 738.90 | 742.20 | +0.4% | 7 → 7 |
| cached | 208.40 | 202.50 | -2.8% | 1 → 1 |
| cached-8 | 136.30 | 48.54 | -64.4% | 1 → 1 |

### Protected static control

[Before](embedded-http-before.log) · [After](embedded-http-after.log)

| Case | Before ns/op | After ns/op | Time change | Allocations/op before → after |
| --- | ---: | ---: | ---: | ---: |
| uncached | 6,987.00 | 7,174.00 | +2.7% | 32 → 32 |
| static | 4,932.00 | 4,944.00 | +0.2% | 25 → 25 |
| metadata | 3,415.00 | 3,379.00 | -1.1% | 24 → 24 |

### Dynamic SSR

[Before](ssr-before.txt) · [After](ssr-after.txt)

| Case | Before ns/op | After ns/op | Time change | Allocations/op before → after |
| --- | ---: | ---: | ---: | ---: |
| Clean | 2,940.00 | 2,830.00 | -3.7% | 0 → 0 |
| Sparse | 6,761.00 | 3,867.00 | -42.8% | 100 → 0 |
| Dense | 16,394.00 | 8,734.00 | -46.7% | 200 → 0 |
| LongClean | 16,290.00 | 16,044.00 | -1.5% | 0 → 0 |
| LongSparse | 51,338.00 | 17,163.00 | -66.6% | 200 → 0 |
| LongDense | 115,338.00 | 67,747.00 | -41.3% | 200 → 0 |

### Integrated HTTP recorder

[Before](http-before.txt) · [After](http-after.txt)

| Case | Before ns/op | After ns/op | Time change | Allocations/op before → after |
| --- | ---: | ---: | ---: | ---: |
| uncached-10 | 5,826.00 | 5,288.00 | -9.2% | 32 → 32 |
| static-10 | 3,955.00 | 3,649.00 | -7.7% | 25 → 25 |
| metadata-10 | 2,547.00 | 2,474.00 | -2.9% | 24 → 24 |
| missing-10 | 2,098.00 | 1,988.00 | -5.2% | 25 → 25 |
