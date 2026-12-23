# Paired HTTP sample on b873a2d

Go 1.27.4, Svelte 5.57.2 and Bun 1.4.3. Docker 29.8.2 on Linux arm64, Apple M1 Max host. Each server used a one-CPU quota and 512 MiB. The load client had two CPUs. See the [method](../README.md) and [raw samples](paired.csv).

```sh
python3 benchmarks/paired.py --rounds 2 --seconds 3
python3 benchmarks/summary.py .bin/paired.csv
```

| Case | Clients | Rounds | Alela req/s | Bun req/s | Alela vs Bun | Alela p95 µs | Bun p95 µs |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| cached | 1 | 2 | 23,415 | 30,178 | -22.4% | 58 | 44 |
| cached | 32 | 2 | 61,411 | 64,640 | -5.0% | 1,350 | 1,046 |
| ssr | 1 | 2 | 20,315 | 21,606 | -6.0% | 65 | 64 |
| ssr | 32 | 2 | 51,927 | 32,223 | +61.2% | 1,592 | 1,838 |
| static | 1 | 2 | 23,069 | 31,426 | -26.6% | 58 | 42 |
| static | 32 | 2 | 61,651 | 68,451 | -9.9% | 1,404 | 1,000 |

Each row shows medians across two rounds in opposite order. The p95 values are medians of per-run p95 observations. The 24 measured runs completed without HTTP errors. Two short rounds are a local sample. Use the longer default run on an idle host before setting a performance budget.

At 32 clients Alela produced more dynamic responses per second. Bun led on the two cached workloads and on single-client throughput. The static payload was identical at 4,590 bytes. HTML was 5,598 bytes for Alela and 5,730 bytes for Svelte. No hydration or browser work was measured.

## Local static handler control

On the macOS arm64 host, the same embedded CSS file passed through the protected dispatcher with an ordinary embed.FS and with the bounded static cache. Three 300 ms runs gave medians of 5,362 and 3,905 ns/op respectively. Allocations dropped from 37 to 30 per operation and allocated bytes from 13,156 to 8,224. This includes the recorder and excludes transport.

```sh
go test -run '^$' -bench 'BenchmarkHTTP/(uncached|static)' -benchmem -count=3 -benchtime=300ms ./benchmarks
```
