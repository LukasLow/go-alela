# Application stability checks

Local run on 25 December 2026 with Go 1.27.4 on macOS ARM64. The runtime
includes the changes through d8536ee. These are correctness checks under load.
The client and server share a busy machine. No throughput comparison is intended.

## Puls

[One-minute log](puls.txt) · [CPU profile summary](puls-cpu.txt)

Eight concurrent HTTP readers checked 731,708 authenticated JSON snapshots
across two workspaces. One writer made 119 status changes. An open SSE
connection received 122 updates including simulated monitor changes. Both
sessions were revoked and the stream closed. No check failed. The five
intermediate samples show 66–67 goroutines and 2.95–4.20 MB of allocated
Go heap at those instants. This does not measure peak RSS or rule out leaks.

The test runs the example's real handlers and security middleware through its
test router on loopback. Login and post-logout checks use the recorder. The
session store is in memory. The profile includes the load client, JSON checks
and server in one process. Its largest flat entry is syscall.rawsyscalln
(79.22%). That cannot isolate a particular HTTP bottleneck.

```sh
mkdir -p .bin
GOMAXPROCS=4 ALELA_SOAK=1 go test -tags alela -count=1 -run '^TestPulsSoak$' -v -cpuprofile="$PWD/.bin/puls-rc.cpu" -o "$PWD/.bin/puls-rc.test" ./examples/saas/server
go tool pprof -top -nodecount=15 .bin/puls-rc.test .bin/puls-rc.cpu
```

## Werkraum

[Persistence log](werkraum.txt) · [Runner](../../werkraum.py)

Run `python3 -B benchmarks/werkraum.py` from the framework root. A compiled
server with its own temporary data directory handled 2,980 dashboard reads
and 2,759 accepted moves in 30 seconds. Four writers updated distinct tasks
alongside four readers. The saved board revision, task versions and final
states matched the accepted writes. After a restart a stale update returned
409 and left the stored board unchanged. Storage is an atomically replaced
JSON file. No external database, TLS, reverse proxy or shared volume was used.

## Performance decisions

Keep the Dree response policy experiment on perf/http-rounds. The
header measurements in `7a8fb12:benchmarks/results/dree-headers/README.md` traded worse single-client
latency for gains at 32 clients. The [four-core controls](../multicore/README.md)
use 7a8fb12 and separate ports. They do not measure replication or balancing
costs. The [isolated transport controls](../../transport/README.md) provide
no production HTTP parity for the raw replay servers. This candidate keeps
standard Go HTTP, the default Date handling and the existing security policy.
