"""Summarize locally captured runs with the Python standard library."""
import csv
import json
from pathlib import Path
from statistics import median

base = Path(__file__).resolve().parent
raw = base.parent / '.bin/bench'
results = base / 'results'
rows = list(csv.DictReader((results / 'requests.log').open()))
if len(rows) != 24:
    raise ValueError('Run all three rounds first')
report = ['# HTTP and browser measurements', '',
          'Local Linux ARM64 containers. One CPU and 512 MiB per server. '
          'See [method](../README.md) for limitations.', '',
          '| Page | Clients | Server | Req/s | p50 µs | p95 µs | p99 µs | Errors |',
          '| --- | ---: | --- | ---: | ---: | ---: | ---: | ---: |']
for route in ['/dyn', '/']:
    for clients in ['1', '32']:
        for runtime, name in [('go', 'Alela Go'), ('bun', 'Svelte / Bun')]:
            sample = [r for r in rows if (r['runtime'], r['path'], r['clients']) == (runtime, route, clients)]
            assert len(sample) == 3
            data = [round(median(float(r[k]) for r in sample)) for k in ['rps', 'p50us', 'p95us', 'p99us']]
            report.append('| ' + ' | '.join(map(str, [route, clients, name, *data, sum(int(r['errors']) for r in sample)])) + ' |')
report += ['', '## Lighthouse desktop', '',
           '| Page | Performance | Accessibility | Best practices | SEO | LCP ms | TBT ms | Transfer KiB |',
           '| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |']
details = {}
for site in ['go', 'bun', 'sites', 'solar', 'cosmos', 'blockworld', 'werkraum', 'ui-kit', 'web-security']:
    path = raw / (site + '.json')
    if not path.exists():
        continue
    doc = json.loads(path.read_text())
    if doc.get('runtimeError'):
        raise ValueError(doc['runtimeError'])
    audits = doc['audits']
    categories = {key: round(doc['categories'][key]['score'] * 100) for key in ['performance', 'accessibility', 'best-practices', 'seo']}
    metrics = {k: audits[k]['numericValue'] for k in ['largest-contentful-paint', 'total-blocking-time', 'total-byte-weight']}
    details[site] = dict(version=doc['lighthouseVersion'], time=doc['fetchTime'], url=doc['finalDisplayedUrl'],
                         scores=categories, metrics=metrics, warnings=doc['runWarnings'],
                         failed=[k for k, v in audits.items() if v.get('score') == 0])
    lcp, tbt, size = metrics.values()
    report.append('| ' + ' | '.join(map(str, [site, *categories.values(), round(lcp), round(tbt), round(size/1024)])) + ' |')
report += ['', 'The desktop audit is one lab navigation per page. It does not measure continuous frame pacing or interaction quality. Private examples deliberately opt out of indexing.']
(results / 'lighthouse.json').write_text(json.dumps(details, indent=2) + '\n')
(results / 'README.md').write_text('\n'.join(report) + '\n')
