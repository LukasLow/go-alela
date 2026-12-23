# HTTP performance rounds

The [twenty initial hypotheses](../../hypotheses.md) were written before inspecting the implementations. The comparison uses the same authored product list, server-side cache behavior, CSS bytes and security contract throughout. No framework dependency was added.

## What actually runs

**Svelte 5.57.2**. The pinned [build script](../../ssr/svelte/build.ts) compiles App.svelte for server output with development mode off. Bun bundles and minifies the TypeScript entry point. Inspecting /app/build/App.js inside that image shows a single push for the opening section, an indexed loop with a single interpolated article pushed per row, then the closing marker and section. Each name and price is separately escaped. The [Svelte renderer](https://github.com/sveltejs/svelte/blob/svelte%405.57.2/packages/svelte/src/internal/server/renderer.js) maintains output chunks. The [text escaping code](https://github.com/sveltejs/svelte/blob/svelte%405.57.2/packages/svelte/src/escaping.js) has distinct content and attribute rules. Alela keeps its existing five-character escaping contract. Our product names and prices exercise the common no-replacement case. They are not a benchmark of escaping-heavy user input.

**Bun 1.4.3**. The [actual fixture](../../ssr/svelte/src/server.ts) uses Bun.serve with a fetch callback, a URL parser and one Response per request. It reuses the rendered HTML string at / and the CSS buffer at /static/theme.css. The /dyn path calls render on every request. It does not use SvelteKit, hydration or Bun's [prebuilt static responses](https://bun.com/docs/runtime/http/routing). A single prebuilt Response with fixed headers would reuse the nonce. The [ordinary request handler](https://github.com/oven-sh/bun/blob/bun-v1.4.3/src/runtime/server/RequestContext.rs) supports handing a byte slice and total length to try_end and resuming partial writes. The separate [StaticRoute code](https://github.com/oven-sh/bun/blob/bun-v1.4.3/src/runtime/server/StaticRoute.rs#L370-L422) groups metadata and small body writes under 15 KiB. That implementation motivated a transport probe. It does not establish how many system calls the measured Bun fetch callback makes.

**Axum**. Its [path router](https://docs.rs/axum/latest/src/axum/routing/path_router.rs.html) resolves the request path into a route ID and captures, then finds the endpoint. The useful idea is to do reusable route work during registration. No Rust runtime was benchmarked or added. Alela registers and validates every route with Go's ServeMux, then directly dispatches literal GET paths for sites without discovery configuration. Other methods, previous parent matches, encoded paths, parameterized patterns, subtree redirects and configured sites keep the general router.

**Alela**. The compiler already joins adjacent literals and renders into a capped pooled page buffer. The original loop issued five io.WriteString calls per article, including two escaped fields. A CPU profile identified io.WriteString, RenderText and bytes.Buffer.WriteString among the main application costs. The new helper specializes the existing page buffer and preserves the ordinary writer fallback and errors. A byte lookup table identifies strings that need html.EscapeString. Further changes reduce request context allocations and reuse path validation on immutable asset hits. No rendered response containing a nonce or user data is cached by the framework.

## Handler measurements

Go 1.27.4, darwin/arm64, Apple M1 Max. Each number is the median nanoseconds per operation. The generated benchmark uses the [same sink](../../compare/handler.go.txt) and validates a 5,598-byte response. It excludes network I/O. Four runs per step. Initial profiling used 600 ms per run and the following steps used 500 ms. See the unprofiled repeat below for the like-for-like comparison.

| Incremental change | Dynamic HTML | Reused HTML |
| --- | ---: | ---: |
| Initial profiled handler | 5612 | 1139 |
| Direct document buffer writes | 4713 | 1052 |
| Escape lookup | 4159 | 1047 |
| Literal GET dispatch | 3891 | 942 |
| Request context and asset changes | 4014 | 921 |

The last step reduced dynamic allocations from 11 to 10. Its dynamic timing was slower than the previous step. The isolated CSS security wrapper moved from 771 to 750 ns. The complete protected static-file recorder test went from 4072 to 3896 ns and 30 to 25 allocations. The missing-page control went from 2125 to 2368 ns in these five runs. Recorder allocation and host scheduling can dominate these small differences. See the raw text files in this directory.

## Transport probe

Run `go test -count=1 -v -run '^TestHTTP1Writes$' ./benchmarks` to observe the HTTP/1 server over net.Pipe. This counts net.Conn writes, not system calls, packet counts or TLS records. With the stock toolchain the CSS response wrote 4,096 and 1,220 bytes. The HTML-sized placeholder used 4,096 and 2,260 bytes with chunked encoding. Providing an explicit length removed chunk framing but still took two writes. The 1 KiB control needed one write.

The [probe builder](../../transport_probe.py) changes the connection writer from 4 to 8 KiB only in a temporary build overlay. The standard library on disk is untouched. An expanded buffer costs another 4 KiB per live writer. Go's standard pool has no 8 KiB entry, so connection churn may increase allocations. This experiment is specific to the inspected toolchain and is not a production recommendation.

## Three-way HTTP comparison

The [raw CSV](requests.csv) contains 54 timed samples and 4,022,038 successful requests. No timed request failed. The baseline was built from c02b5e8 before the code changes. Alela is bb7b6ed. Both use the stock Go 1.27.4 toolchain. The Svelte fixture and load generator were unchanged. Each server used a one-CPU quota and 512 MiB in Docker on Linux arm64, Apple M1 Max host. All three kept the same security policy and generated fresh nonces. See the [fixture notes](../../README.md) for payload differences.

Each combination of case and concurrency got three samples per runtime with rotating order, a one-second warm-up and two seconds measured per sample. Each runtime ran once in each position. The values below are medians, including medians of per-run p95 values. No comparison across separate runs is used to calculate the gains.

| Case | Clients | Rounds | Alela req/s | Bun req/s | Alela vs Bun | Alela p95 µs | Bun p95 µs | Base req/s | Alela vs base | Base p95 µs |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| cached | 1 | 3 | 20,231 | 26,413 | -23.4% | 85 | 64 | 20,515 | -1.4% | 84 |
| cached | 32 | 3 | 55,747 | 58,476 | -4.7% | 1,550 | 1,242 | 54,096 | +3.1% | 1,705 |
| ssr | 1 | 3 | 19,155 | 20,301 | -5.6% | 87 | 77 | 18,105 | +5.8% | 91 |
| ssr | 32 | 3 | 51,706 | 30,378 | +70.2% | 1,686 | 1,967 | 47,783 | +8.2% | 1,785 |
| static | 1 | 3 | 21,526 | 30,701 | -29.9% | 75 | 45 | 20,502 | +5.0% | 74 |
| static | 32 | 3 | 58,627 | 63,070 | -7.0% | 1,497 | 1,096 | 57,099 | +2.7% | 1,567 |

The dynamic SSR gain at 32 clients was the clearest. New throughput ranged from 50,563 to 55,796 req/s versus 46,108 to 48,897 before. At 32 clients CSS and cached HTML improved in all three pairs, but their ranges overlap. At one client cached HTML lost 1.4% in the median and individual results varied in direction. CSS p95 at one client moved from 74 to 75 µs. Do not treat these short local measurements as a universal ranking.

To repeat, build the trusted reference binary with the baseline checkout active, store it outside that checkout, then run the comparison from the candidate revision.

```sh
go build -trimpath -o .bin/base-cli ./cmd/alela
CGO_ENABLED=0 GOOS=linux .bin/base-cli build -o /tmp/alela-base-server benchmarks/ssr/go
# From the candidate checkout
python3 benchmarks/paired.py --baseline /tmp/alela-base-server --rounds 3 --seconds 2 --output .bin/three.csv
python3 benchmarks/summary.py .bin/three.csv
```

## Diagnostic comparison with an 8 KiB connection writer

[Raw buffer measurements](buffer.csv). In this separate CSV only, `base` denotes the experimental 8 KiB binary, `go` the same revision with an unmodified toolchain and `bun` the same Svelte server. These samples cover just CSS. Use within-run comparisons only.

| Clients | Stock req/s | 8 KiB req/s | Bun req/s | Stock p95 µs | 8 KiB p95 µs | Bun p95 µs |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 1 | 20,682 | 21,715 | 25,785 | 81 | 79 | 71 |
| 32 | 54,966 | 58,698 | 57,830 | 1,664 | 1,523 | 1,268 |

The 8 KiB experiment produced a single 5,316-byte write for CSS. It beat the stock binary in all six paired observations. Median throughput rose 5.0% at one client and 6.8% at 32 clients. With 32 clients, the median narrowly exceeded Bun's but Bun won the last round and had better p95 in every round. The default framework keeps stock Go. Test more payload sizes, connection churn, TLS and memory before considering a transport change.

```sh
python3 benchmarks/transport_probe.py
python3 benchmarks/paired.py --case static --baseline .bin/transport-probe/server-8k --rounds 3 --seconds 2 --output .bin/buffer.csv
```

## Unprofiled repeat

Five alternating runs of the generated handler with `-benchmem -count=1 -benchtime=450ms` and the same response sink produced the following medians. These are elapsed times per call. The HTTP comparison above includes transport costs.

| Handler | [Before](repeat-base.txt) | [After](repeat-final.txt) | Time saved |
| --- | ---: | ---: | ---: |
| Dynamic SSR | 5,493 ns | 4,000 ns | 27.2% |
| Cached HTML | 1,101 ns | 917 ns | 16.7% |

The new web compiler emits calls to live.WriteString. Projects using a pinned or copied runtime should update that runtime alongside the CLI before regenerating pages. Original-layout builds include the corresponding runtime automatically.
