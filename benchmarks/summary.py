"""Summarize complete paired CSV runs, rejecting incomplete or failed pairs."""
import csv
from collections import defaultdict
from statistics import median
import sys


def summarize(stream):
    groups = defaultdict(dict)
    for row in csv.DictReader(stream):
        key = row["case"], int(row["clients"])
        sample = row["runtime"], int(row["round"])
        if sample in groups[key] or int(row["errors"]) or int(row["requests"]) <= 0:
            raise ValueError(f"duplicate or failed sample {key} {sample}")
        groups[key][sample] = row
    if not groups:
        raise ValueError("no samples")
    rounds = max(index for samples in groups.values() for _, index in samples)
    expected = {(runtime, i) for runtime in ("go", "bun") for i in range(1, rounds + 1)}
    for (name, clients), samples in sorted(groups.items()):
        if samples.keys() != expected:
            raise ValueError(f"incomplete pairs for {name} at {clients} clients")
        def values(runtime, field):
            return [float(r[field]) for (server, _), r in samples.items() if server == runtime]
        def metric(runtime, field):
            return median(values(runtime, field))
        go, bun = (metric(rt, "rps") for rt in ("go", "bun"))
        yield (name, clients, rounds, go, bun, 100 * (go / bun - 1),
               metric("go", "p95us"), metric("bun", "p95us"))


if __name__ == "__main__":
    with open(sys.argv[1]) as f:
        rows = list(summarize(f))
    print("| Case | Clients | Rounds | Alela req/s | Bun req/s | Alela vs Bun | Alela p95 µs | Bun p95 µs |")
    print("| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |")
    for row in rows:
        print("| {} | {} | {} | {:,.0f} | {:,.0f} | {:+.1f}% | {:,.0f} | {:,.0f} |".format(*row))
