# Four-core Alela and Svelte on Bun

59,670,690 measured requests, zero failures or OOM kills.

## Single Alela process vs four Bun workers

[Samples](multicore.csv)

| Load | Clients | Alela req/s | Bun req/s | Go vs Bun | p95 ms Go / Bun | p99 ms Go / Bun | Anon MiB Go / Bun |
|---|---:|---:|---:|---:|---:|---:|---:|
| paced | 512 | 706 | 706 | +0.0% | 1.36 / 1.18 | 4.33 / 3.51 | 27.8 / 34.8 |
| static | 128 | 78,227 | 165,684 | -52.8% | 6.17 / 2.28 | 9.58 / 6.24 | 11.7 / 36.1 |
| cached | 128 | 80,629 | 163,383 | -50.7% | 5.82 / 2.36 | 8.91 / 6.33 | 10.4 / 34.0 |
| ssr | 128 | 74,422 | 132,227 | -43.7% | 6.46 / 3.23 | 10.09 / 7.10 | 11.9 / 55.9 |
| mixed | 128 | 73,746 | 151,977 | -51.5% | 6.57 / 2.86 | 10.13 / 6.86 | 12.4 / 51.5 |
| mixed | 512 | 117,069 | 178,207 | -34.3% | 14.46 / 6.61 | 22.21 / 12.54 | 23.7 / 47.1 |

Container lifetime peaks were 39.6 MiB for Alela and 126.2 MiB for Bun.

## Four Alela processes vs four Bun workers

[Samples](workers.csv)

| Load | Clients | Alela req/s | Bun req/s | Go vs Bun | p95 ms Go / Bun | p99 ms Go / Bun | Anon MiB Go / Bun |
|---|---:|---:|---:|---:|---:|---:|---:|
| paced | 512 | 706 | 706 | -0.0% | 1.28 / 1.07 | 3.03 / 2.98 | 36.4 / 36.8 |
| static | 128 | 137,616 | 161,297 | -14.7% | 3.56 / 2.51 | 7.85 / 6.53 | 30.2 / 38.5 |
| cached | 128 | 137,407 | 149,275 | -8.0% | 3.56 / 2.90 | 7.82 / 6.56 | 29.1 / 33.4 |
| ssr | 128 | 123,045 | 120,572 | +2.1% | 4.15 / 3.72 | 8.22 / 7.58 | 30.4 / 54.5 |
| mixed | 128 | 122,273 | 126,172 | -3.1% | 4.10 / 3.67 | 8.24 / 7.47 | 30.2 / 50.4 |
| mixed | 512 | 146,748 | 153,165 | -4.2% | 9.18 / 8.26 | 16.74 / 15.36 | 37.8 / 44.8 |

Container lifetime peaks were 48.3 MiB for Alela and 111.1 MiB for Bun.

## One minute per server, single Alela process vs four Bun workers

[Samples](soak.csv)

| Load | Clients | Alela req/s | Bun req/s | Go vs Bun | p95 ms Go / Bun | p99 ms Go / Bun | Anon MiB Go / Bun |
|---|---:|---:|---:|---:|---:|---:|---:|
| mixed | 512 | 105,866 | 161,886 | -34.6% | 16.38 / 7.67 | 25.11 / 15.04 | 30.7 / 31.3 |

Container lifetime peaks were 41.2 MiB for Alela and 104.0 MiB for Bun.

## Protocol

Run each command separately from the project root on a Docker daemon with CPU IDs 0–7 available and cgroup v2. Output is written to .bin. The benchmark uses the existing locked Svelte build in Docker.

```sh
python3 -B benchmarks/multicore.py
python3 -B benchmarks/multicore.py --workers
python3 -B benchmarks/multicore.py --soak
```

These samples use framework revision 7a8fb12, Go 1.27.4, Svelte 5.57.2 and Bun 1.4.3 on Docker Linux ARM64. Each server has vCPUs 0–3, a four-CPU quota and 512 MiB total with swap disabled. The driver uses CPUs 4–7 and a four-CPU quota. Docker CPU sets do not reserve physical cores. The two servers never receive timed load simultaneously. Single-process Alela has GOMAXPROCS=4. In the four-process control each Go process has GOMAXPROCS=1. The driver evenly assigns connections to four distinct ports for each four-process server, excluding load balancer cost. Each server shares its CPU and memory budget across all workers. Bun gets four JS processes in every run.

The preflight probes every port twice for each case using the existing paired validator, comparing product rows or CSS bytes, cache policy, MIME type, fresh matching nonces and security headers. This establishes equivalent observed headers for these GETs. It does not test the security of an entire application. Alela runs its production middleware. The Bun fixture explicitly constructs matching headers. HTML sizes differ slightly due to SSR markers and whitespace.

The driver uses persistent HTTP/1.1 connections over loopback, without compression or TLS. It checks status and length on every timed response. Each virtual client has its own connection pool. Samples include initial connection establishment, not validation. Four rounds alternate order. Median throughput and median per-round p95 and p99 are reported. Times exclude simulated reading pauses. The one-minute control uses one sample per runtime. Request totals exclude warmups.

* Paced uses 512 simulated browsers staggered over one second. A cached page is followed immediately by CSS, then two dynamic pages with deterministic 0.7–1.3 second reading pauses after CSS and each dynamic page. The eight-second run follows a two-second warmup. Its request rate is limited by the client schedule, so compare latency. These are assumed journeys without real browser rendering, WAN delays, a database or authentication.
* Static, cached and fresh 100-product SSR cases each use 128 active clients for four seconds. Mixed cycles through one cached HTML, one CSS and two dynamic GETs without pauses at 128 and 512 clients for four and five seconds respectively. All saturation cases use a one-second warmup. They are closed-loop stress tests, not arrival-rate guarantees.
* The longer mixed run maintains 512 active clients for 60 seconds per server in fresh containers. [Go memory samples](soak-go.csv) and [Bun memory samples](soak-bun.csv) are taken approximately every five seconds. The driver also records an end sample in soak.csv.

Memory is for the entire server cgroup. Anon is anonymous memory after a sample. Peak is the lifetime high water mark including file cache, kernel memory and measurement overhead, not heap size. The CPU columns report approximate core usage. Server accounting includes driver startup and shutdown time. A driver close to four cores may cap measured throughput. Short measurements and an idle interval between turns cannot establish long-term memory safety or an eventual crash.

## Interpretation

With four processes each, dynamic rendering is close in throughput. Bun still has lower median p95 across these cases. For the 512-client mixed test the four-process Go deficit is 4.2%, versus 34.3% in the single-process run. The two configurations ran at different times with varying host throughput, so interpret the paired ratios within each run. These figures do not establish that the HTTP implementation alone caused the gap.

Paced requests did not saturate either server. The minute-long stress sample showed no sustained upward trend in anonymous memory or failed requests. The last measurement after the client exits can be much lower than memory under load. This cannot predict behavior over hours. The worker experiment uses separate in-memory state per process, so adopting it for a live application would require evaluating session storage, rate limits and cross-worker event delivery.
