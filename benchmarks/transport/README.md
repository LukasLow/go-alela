# Loopback transport controls

Run `python3 benchmarks/transport/run.py` from the repository root. This is separate from the [paired Alela comparison](../README.md). It requires Go, Python, Docker and two locally cached images. Docker uses `--pull=never` and an isolated network namespace with no published ports. The output is `.bin/transport.csv`. The client shares each server's loopback interface.

[replay.rs](replay.rs) compiles directly with Rust 2021 `rustc -O -Dwarnings`, with the standard library only and unsafe code forbidden. There is no Cargo manifest, external crate, FFI adapter or Rust component in Alela. The Go controls use only the standard library. The Bun control uses its runtime API without installing packages.

## What is compared

* `http` and `bun` are minimal Go net/http and Bun.serve handlers. Both return the same CSS body and specify its length and type. Default runtime headers and HTTP parsing differ. Neither handler includes Alela or Svelte, routing beyond a literal check, dynamic CSP or session logic.
* `go` and `rust` accept only the exact byte sequence sent by the pinned Go load client. They return identical prebuilt bytes with one logical write per request. `split` is the same Go replay with two writes, split at byte 4096. Write calls are not packet counts. These controls skip general HTTP parsing, header generation and Date. They must never handle external traffic. Changing the client headers requires regenerating the exact request in run.py.
* The Go replay uses one goroutine per connection with a refreshed deadline. Rust uses one blocking OS thread per connection with socket timeouts. Results include those scheduling differences. This is neither a language ranking nor a forecast for a production Rust HTTP stack.
* Before timing, the runner verifies CSS and MIME for both HTTP handlers. For all replays it checks the exact response twice on a single connection, then checks that a mismatched request closes it. Load checks validate status and length. Every server has one CPU and 512 MiB. The load generator has two CPUs. Each concurrency uses five rotating orders, one second of warmup and two seconds measured per sample.

## Environment

Linux ARM64 containers, Go 1.27.4, oven/bun:1.4.3-alpine and rust:1-slim-bookworm (rustc 1.100.1, image sha256:47145dcd375f5f2a29b245a79009b5a341c6001cf42e9bff5f5e5ab9f4abf16a). Retain the same toolchains for repeat measurements.

## Measurements

6,687,880 successful requests, zero failures. [Samples](samples.csv). Median throughput, range across rounds and median of per-round p95 latencies.

| Control | Clients | req/s | Range | p95 µs |
|---|---:|---:|---:|---:|
| http | 1 | 28,985 | 26,282–29,104 | 52 |
| bun | 1 | 36,240 | 33,860–38,265 | 40 |
| split | 1 | 44,925 | 42,542–46,245 | 31 |
| go | 1 | 50,827 | 47,808–51,590 | 25 |
| rust | 1 | 60,860 | 58,632–62,824 | 20 |
| http | 32 | 73,960 | 65,305–77,012 | 978 |
| bun | 32 | 84,128 | 76,554–89,124 | 858 |
| split | 32 | 91,199 | 86,138–96,280 | 772 |
| go | 32 | 90,958 | 89,291–99,309 | 778 |
| rust | 32 | 108,442 | 99,279–113,970 | 712 |

Minimal net/http trailed Bun by 20.0% at one client and 12.1% at 32. The gap also exists without Alela. The Go replay gained 13.1% from combining writes at one client and showed no clear advantage at 32 (−0.3%). Rust replay was 19.7% and 19.2% ahead of single-write Go replay. No Rust HTTP implementation, Go-to-Rust handoff, TLS or policy generation was measured. These data alone do not justify introducing a Rust transport.
