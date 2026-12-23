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
    has_base = any(rt == "base" for group in groups.values() for rt, _ in group)
    runtimes = ("go", "bun", "base") if has_base else ("go", "bun")
    expected = {(runtime, i) for runtime in runtimes for i in range(1, rounds + 1)}
    for (name, clients), samples in sorted(groups.items()):
        if samples.keys() != expected:
            raise ValueError(f"incomplete pairs for {name} at {clients} clients")

        def metric(runtime, field):
            return median(float(r[field]) for (server, _), r in samples.items() if server == runtime)

        go, bun = (metric(rt, "rps") for rt in ("go", "bun"))
        row = (name, clients, rounds, go, bun, 100 * (go / bun - 1),
               metric("go", "p95us"), metric("bun", "p95us"))
        if has_base:
            base = metric("base", "rps")
            row += (base, 100 * (go / base - 1), metric("base", "p95us"))
        yield row


if __name__ == "__main__":
    with open(sys.argv[1]) as f:
        rows = list(summarize(f))
    baseline = len(rows[0]) > 8
    print("| Case | Clients | Rounds | Alela req/s | Bun req/s | Alela vs Bun | Alela p95 µs | Bun p95 µs |" +
          (" Base req/s | Alela vs base | Base p95 µs |" if baseline else ""))
    print("| --- |" + " ---: |" * (len(rows[0]) - 1))
    for row in rows:
        line = "| {} | {} | {} | {:,.0f} | {:,.0f} | {:+.1f}% | {:,.0f} | {:,.0f} |"
        if baseline:
            line += " {:,.0f} | {:+.1f}% | {:,.0f} |"
        print(line.format(*row))
