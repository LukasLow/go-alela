"""Summarize the three balanced rounds and the handler benchmarks."""
import csv
from pathlib import Path
from statistics import median

root = Path(__file__).resolve().parent
names = {'baseline': 'Alela main', 'candidate': 'Alela perf/benchmax', 'bun': 'Svelte / Bun'}
samples = list(csv.DictReader((root/'requests.log').open()))
if len(samples) != 18:
    raise ValueError('Expected three rounds for three servers and two paths')
lines = [
    '# HTTP comparison', '',
    'Baseline `a2fe9c0` and the performance branch use the same 100-product fixture. '
    'The third server uses Svelte 5.57.2 SSR on Bun 1.4.3. See the [fixture notes](../README.md) '
    'for header and body differences. This run measures HTTP throughput, not the Puls dashboard or browser hydration.',
    '',
    '| Endpoint | Server | Req/s | p50 µs | p95 µs | p99 µs | Errors |',
    '|---|---|---:|---:|---:|---:|---:|'
]
for path in ('/dyn', '/'):
    for runtime, label in names.items():
        subset = [r for r in samples if r['runtime'] == runtime and r['path'] == path]
        assert sorted(int(r['round']) for r in subset) == [1, 2, 3]
        values = [round(median(float(r[key]) for r in subset)) for key in ('rps', 'p50us', 'p95us', 'p99us')]
        lines.append('| ' + ' | '.join(map(str, [path, label, *values, sum(int(r['errors']) for r in subset)])) + ' |')
lines += [
    '', '## Go handler without network transport', '',
    '| Endpoint | Server | ns/op | Bytes/op | Allocations/op |',
    '|---|---|---:|---:|---:|'
]
for path in ('/dyn', '/'):
    for runtime in ['baseline', 'candidate']:
        rows = [s.split() for s in (root/(runtime+'-micro.log')).read_text().splitlines()
                if s.startswith('BenchmarkProducts/GET'+path+'-')]
        assert len(rows) == 3
        values = [round(median(float(r[i]) for r in rows)) for i in [2, 4, 6]]
        lines.append('| ' + ' | '.join(map(str, [path, names[runtime], *values])) + ' |')
lines += [
    '', '## Reproduction', '',
    'Run `benchmarks/compare/run.sh` from the performance branch. It uses git archive '
    'to build the baseline in a temporary directory, then builds the current working tree. '
    'No checkout is changed. The handler test uses a reusable response sink on macOS ARM64. '
    'Each median covers three 500 ms Go benchmark samples.',
    '',
    'Docker runs each Linux ARM64 server with one CPU and 512 MiB. The load generator '
    'has two CPUs, shares the target network namespace, and uses 32 concurrent HTTP/1.1 '
    'keep-alive clients. Each sample has one second of warmup with eight clients followed by '
    'four seconds of measurement. Order rotates so each server occupies each position once. '
    'The table shows medians of the three per-run statistics and sums of errors. '
    'Short windows, CPU throttling and local background work can affect the measurements.',
    '',
    'The dynamic endpoint renders every request. The cached endpoint reuses its HTML. '
    'No special-case renderer, response cache or security exception is added by the branch.',
    '',
    '[HTTP samples](requests.log) · [Baseline handler](baseline-micro.log) · [Candidate handler](candidate-micro.log)'
]
(root/'README.md').write_text('\n'.join(lines)+'\n')
