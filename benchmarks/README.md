# Alela vs Svelte on Bun

[Isolated transport controls](transport/README.md) compare minimal HTTP handlers and fixed Go and Rust replies separately.

[Application stability checks](results/stability/README.md) cover Puls sessions, SSE, a CPU profile and Werkraum persistence.

## Four-core comparison

Use the [four-core runner and results](results/multicore/README.md) for new comparisons. Run `python3 -B benchmarks/multicore.py` for the standard Go process, followed by separate runs with `--workers` and `--soak`.

## Historical single-core paired HTTP cases

[Three-way comparison against f5ea597](results/http-f5ea597/README.md) · [HTTP optimization rounds](results/http-rounds/README.md) · [Initial paired measurements](results/paired.md)

Use `--baseline PATH` with a trusted Linux server binary built from the same fixture for three-way comparisons. Use a multiple of three rounds to balance order. The optional [transport probe](transport_probe.py) builds a diagnostic binary with a temporary standard-library overlay. It is separate from the stock results.

Run from the checkout root with Docker, Go and Python 3.10+. No host ports are opened.

```sh
go test -run '^$' -bench . -benchmem -count=5 ./benchmarks
python3 benchmarks/paired.py --check
python3 benchmarks/paired.py --case static --clients 32 --rounds 2 --seconds 2
python3 benchmarks/paired.py
python3 benchmarks/summary.py .bin/paired.csv
```

The Go microbenchmarks isolate protected dispatch, a memory-backed file and response recording. They include recorder allocations. Use the paired run to compare complete HTTP responses. The cases are discovered from `testdata/*/case.json`. Each describes one path, MIME type and cache policy.

| Case | Work per request |
| --- | --- |
| static | Deliver identical CSS bytes from memory |
| cached | Reuse the rendered 100-product page, with fresh HTTP security headers |
| ssr | Render all 100 products on every request |

The HTML caches are server-side only. Both fixtures send private, no-store to clients. Alela uses its normal middleware. Bun in paired mode generates a fresh nonce and matches the CSP and six additional browser security headers. Before timing, the runner compares those policies, verifies MIME and cache headers, and checks every product and price in order or the entire CSS file. Svelte SSR markers and whitespace account for different HTML lengths. The CSS fixture measures ordinary GET, without ranges. Additional content types need a validator in paired.py and a matching load check in ssr/load.

Each server runs with one CPU and 512 MiB on the same Bun base image. A separate two-CPU Go client shares the server network namespace. The default runs four rounds with alternating order, at one and 32 clients. Every sample gets a one-second warm-up at the measured concurrency followed by four seconds of uncompressed keep-alive traffic. The client checks status and length on every request. Any failed request fails the run. The CSV at `.bin/paired.csv` records counts, errors, payload size, requests per second and p50/p95/p99 in microseconds. Use `--output PATH` to retain another run.

Compare median throughput and tail latency per case and concurrency. Check the spread and rerun on an idle host before drawing conclusions. Container CPU quotas do not reserve dedicated cores. A warm HTML cache, a static file and fresh SSR answer different questions. Svelte runs directly on Bun without SvelteKit or hydration. Framework routing, security internals and runtime behavior still differ.

## Historical measurements

The older scripts below use the original minimal Bun header profile. Do not mix their numbers with paired samples.

[Measurements](results/README.md) · [Raw load samples](results/requests.log) · [Browser metrics](results/lighthouse.json)

The HTTP fixture renders the same 100 product names, prices and article elements.
Both servers reuse the product data. `/dyn` renders on every request. `/` reuses
the rendered HTML. Alela keeps its normal security middleware and the Svelte
fixture sets its own minimal headers. The Svelte fixture comes from the local
Dree benchmark and uses the Svelte server compiler and Bun.serve directly.
The Go body is 5,598 bytes and the Svelte body is 5,730 bytes including SSR
markers. Neither fixture hydrates. These results measure the complete HTTP
path in these two configurations. They cannot isolate the template compiler,
represent SvelteKit, or predict an interactive application's performance.

Run from the repository root with Docker and Go installed.

```sh
benchmarks/run.sh
benchmarks/lighthouse.sh sites solar cosmos blockworld werkraum ui-kit web-security
python3 benchmarks/report.py
```

The measured setup used Go 1.27.4, Svelte 5.57.2, Bun 1.4.3, Lighthouse 13.0.1
and Chromium 156 on Linux ARM64 containers. Each server had one CPU and
512 MiB. The Go load generator had two CPUs and joined the target's network
namespace. It used uncompressed HTTP keep-alive, checked 100 articles and the
last product before each run, then verified status and length on every response.
Each of three rounds warmed each endpoint for one second at eight clients
and measured four seconds each at one and 32 clients. Order was Go first,
Bun first, Go first. Values are medians of the three runs, including the
per-run latency percentiles. Errors are summed. Other host workloads and
container scheduling can affect these short runs.

Lighthouse uses a fresh container per URL, desktop preset, and a single
navigation. The two benchmark fixtures lack a main landmark and favicon.
Full local reports are under `.bin/bench/`. The summary retains failed audits
and timestamps. Tool dependencies live in the benchmark containers only.

In a separate local headless Chrome check with a 1360 × 880 viewport and
continuous camera rotation, Blockworld's 85 post-warmup animation frame
intervals had a 16.7 ms median and 16.8 ms p95. Internal resolution was
adaptive, reaching 208 × 113 at the last sample. This measures callback
cadence on one machine. It cannot rule out long GC pauses in a longer game.
