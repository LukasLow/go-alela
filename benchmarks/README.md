# Alela vs Svelte on Bun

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
