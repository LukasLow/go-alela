# Go web port status

The Rust checkout is the behavioral reference. Go templates contain Go source.
A Rust project must be migrated explicitly. Native shells and device sync remain separate.

| Area | Implemented | Boundary |
| --- | --- | --- |
| Compilation | Typed Go props and setup, escaped HTML, URL checks, scoped CSS, loops, branches, named and default snippets, flat and folder components | Props cross component boundaries through runtime-checked maps. CSS nesting and keyframe rewriting remain limited. |
| Web server | Authored main.go, one binary, public assets, independent host trees, layouts, loaders, method files, route groups, catch-all and custom 404 | A site's route helpers share one package. App modules can carry pkg/ and internal/. |
| Client | Local scopes, derived signals with declared dependencies, keyed DOM updates, cleanup, SSE text patches, enhanced forms | No general Svelte compiler, hydration graph or Rust Live protocol. Projected snippets resolve client actions in the nearest DOM scope. |
| Security | Enforced CSP with per-response nonces, explicit WASM, origin guards, authorization, signed tokens, CSRF, typed forms, bounded uploads, session rotation and revocation | No automatic authentication or passkey service. Persistent sessions use full snapshots under a lock on macOS and Linux. No shared SQLite store. |
| Release | Per-host discovery, explicit dynamic URLs, icons, manifest, security contact, canonical and social metadata, strict checks and secret scanning | No offline guarantee, icon generator or complete runtime accessibility certification. |
| Solar and Cosmos | Orbit and planet views, moons, telemetry and mass controls, 16,000-star galaxy and region inspector | Solar uses sorted projected Canvas layers. Cosmos combines inspector and renderer into one Go module. Go WASM includes its runtime and GC. |
| Blockworld | Four biomes, textured voxels, first-person movement, edits, jumping, shared player poses and world resets | HTTP writes and SSE. World state is process-local, adaptive rendering trades detail for frame time. |
| Werkraum | Server forms, JSON persistence, drag and drop, cross-tab updates | Refresh fetches the page and replaces selected regions. Local demo without authentication. |
| UI kit | Badge, button, card, disclosure and stack with isolated actions and named footers | The example is a component showcase. Other Rust example applications have not all been ported. |
| VS Code | Alela Go grammar, icons and snippets | No language server. |

## Review and verification

Two independent static Astra Medium reviews favored Go for Go-led SSR and
small SSE tools, and Svelte for complex client applications. Review findings
led to configurable proxy handling, local application packages, persistent
sessions, per-instance bindings, script-source restrictions, middleware order
and duplicate-cookie checks. The reviews do not constitute a security certification.

Run `make test` and `make examples`. Run `.bin/alela check --strict examples/solar`
and repeat for the other examples. See [measurements](../benchmarks/results/README.md)
for the browser and HTTP methodology. For an interactive smoke test, open
two tabs on Studio, two on Blockworld world 1 and one on world 2. Verify
independent counts and edits. On Saturn increase the mass, and on Cosmos
switch regions. In the UI kit toggle both disclosures independently. On
Werkraum use a disposable data directory before creating and moving cards.
