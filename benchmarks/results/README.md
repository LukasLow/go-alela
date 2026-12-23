# HTTP and browser measurements

Local Linux ARM64 containers. One CPU and 512 MiB per server. See [method](../README.md) for limitations.

| Page | Clients | Server | Req/s | p50 µs | p95 µs | p99 µs | Errors |
| --- | ---: | --- | ---: | ---: | ---: | ---: | ---: |
| /dyn | 1 | Alela Go | 17057 | 46 | 75 | 140 | 0 |
| /dyn | 1 | Svelte / Bun | 24216 | 35 | 52 | 114 | 0 |
| /dyn | 32 | Alela Go | 35237 | 570 | 2176 | 6397 | 0 |
| /dyn | 32 | Svelte / Bun | 40213 | 640 | 1503 | 2998 | 0 |
| / | 1 | Alela Go | 22905 | 33 | 59 | 98 | 0 |
| / | 1 | Svelte / Bun | 35030 | 21 | 37 | 70 | 0 |
| / | 32 | Alela Go | 62524 | 359 | 1383 | 3811 | 0 |
| / | 32 | Svelte / Bun | 78107 | 328 | 895 | 1763 | 0 |

## Lighthouse desktop

| Page | Performance | Accessibility | Best practices | SEO | LCP ms | TBT ms | Transfer KiB |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| go | 100 | 94 | 96 | 100 | 201 | 0 | 7 |
| bun | 100 | 94 | 96 | 100 | 201 | 0 | 6 |
| sites | 100 | 100 | 100 | 100 | 241 | 0 | 14 |
| solar | 96 | 100 | 100 | 100 | 321 | 174 | 1395 |
| cosmos | 99 | 100 | 100 | 100 | 962 | 22 | 777 |
| blockworld | 100 | 100 | 100 | 100 | 329 | 0 | 1368 |
| werkraum | 100 | 100 | 100 | 58 | 281 | 0 | 47 |
| ui-kit | 100 | 100 | 100 | 54 | 241 | 0 | 21 |
| web-security | 100 | 100 | 100 | 63 | 241 | 0 | 7 |

The desktop audit is one lab navigation per page. It does not measure continuous frame pacing or interaction quality. Private examples deliberately opt out of indexing.
