# Alela Go

[![CI](https://github.com/LukasLow/go-alela/actions/workflows/ci.yml/badge.svg)](https://github.com/LukasLow/go-alela/actions/workflows/ci.yml)
[![License: MPL-2.0](https://img.shields.io/badge/License-MPL--2.0-blue.svg)](LICENSE)

A web component compiler for Go. Write HTML, scoped CSS and Go in a single
`.alela` file. Build a website, its API and optional WebAssembly modules into
one executable. Static pages work without JavaScript. The framework and its
examples use only the Go standard library.

[Web contract](.spec/01-web.md) · [Port status](.spec/02-port-status.md) · [Publication and security](.spec/03-publication.md) · [Benchmarks](benchmarks/results/README.md) · [Security](SECURITY.md) · [Contributing](CONTRIBUTING.md)

## At a glance

A single `.alela` file combines typed Go props, server-side Go code, escaped
HTML templates and scoped CSS — compiled straight to Go and shipped in one
standalone binary:

```html
<!-- routes/posts/[slug]/+page.alela -->
<props>
  title string
  tags  []string
</props>
<go>
  import "strings"
  heading := strings.ToUpper(title)
</go>
<article>
  <h1>{heading}</h1>
  {#each tags as tag}
    <span class="tag">{tag}</span>
  {/each}
</article>
<style>
  article { max-width: 42rem; margin: 3rem auto; font: 16px/1.6 system-ui }
  .tag { display: inline-block; padding: .15rem .5rem; background: #eef2ff; color: #1e40af }
</style>
```

Pair pages with file-based API handlers (`routes/api/posts/[slug]/+get.go`),
live SSE/WebSocket updates or Go WebAssembly modules — all with zero external
dependencies.

Share [UI libraries](cmd/alela/docs/libraries.md) across repositories through
Go modules. Try the [Alela UI](libraries/alela-ui) components with
`go run ./cmd/alela playground libraries/alela-ui`.

Run `alela docs` for the offline manual. See [contract tests](tests/README.md) and [performance cases](benchmarks/README.md).

To add the agent entry point to an existing application, choose a new skill directory. The CLI writes Markdown to stdout and leaves the application untouched.

```sh
mkdir -p .agents/skills/alela
(set -C && alela docs skill > .agents/skills/alela/SKILL.md)
```

## Start a Go application

Run these commands from the framework checkout with Go 1.27.4 or newer.

```sh
make build
.bin/alela init /tmp/my-workspace
.bin/alela dev /tmp/my-workspace
```

This creates a small dashboard, a JSON status endpoint and a Go module. When a framework checkout is available, init uses a local replacement. Set `ALELA_SOURCE` to select the checkout explicitly and update the replacement if you move it. Without a checkout the installed CLI writes its bundled Go runtime under `alela/runtime` and uses a relative replacement. Use an empty target directory.

Edit `alela/routes/www/+page.alela` and `alela/static/www/style.css`. The declaration `GET status.Show` in `alela/routes/www/api/v1/status/+api.alela` binds a standard HTTP handler in `pkg/status`. Each additional route line binds a different method. Use one directory per site under `alela/routes`. With multiple sites, provide `alela/sites/<site>.json` with explicit hosts for each. The current server listens on one address. The www and app sites inherit public static files and components from their respective `+shared` directories, with local files taking precedence. Keep private data outside these directories.

`alela bundle DIR` refreshes the generated `alela/bundle.go` and `alela/zz_output`. Keep both together for plain `go build .`. Build, dev, ordinary check and run refresh them automatically. Strict check compares generated sources without publishing changes. Run `alela bundle DIR` to reconcile stale output before CI. During dev a bounded in-memory cache reuses unchanged view code. A manifest protects locally changed outputs from replacement. A dirty generated directory requires moving your changes aside before regeneration. Overlapping publishers report a project lock error. Retry when the active command finishes.

For a three-site project use `alela init --multi-host team`. See the [starter and listener examples](cmd/alela/docs/start.md) and [upgrade and deployment guide](cmd/alela/docs/release.md). Each process listens on one address.

## Quick start with the original layout

Use Go 1.27.4 or newer. From this checkout run the following commands.

```sh
make build
.bin/alela new /tmp/my-site
.bin/alela dev -addr 127.0.0.1:8080 /tmp/my-site
```

Open [the page](http://127.0.0.1:8080/) and [its API](http://127.0.0.1:8080/api/hello/Ada).
Edit `routes/+page.alela` and refresh after the server restarts. A failed
rebuild leaves the last successful server running. In-memory sessions and
signals reset on a successful restart.

| Command | Result |
| --- | --- |
| `alela routes DIR` | Print domains and route patterns |
| `alela check DIR` | Compile templates, WASM and the server in a temporary directory |
| `alela check --strict DIR` | Check links, accessibility, assets, event attributes and secrets before building |
| `alela generate -o NEW_DIR DIR` | Inspect an independent, buildable Go module |
| `alela build DIR` | Produce `DIR/.alela/server` |
| `alela build -o ./web DIR` | Choose the output file |
| `alela run -addr 127.0.0.1:8080 DIR` | Build and serve once |
| `alela dev DIR` | Rebuild and restart on changes |

Put options before the directory. Run `go install ./cmd/alela` to put the CLI
in your Go binary directory. The CLI embeds its server sources. You can run
it outside this checkout with Go installed. The built server needs no toolchain.

## Try the examples

Every example has an authored `main.go`. Run `go run ./examples/solar` to
compile and launch its route tree. For standalone binaries run `make examples`
once. Start each server in its own terminal.

```sh
examples/sites/.alela/server -addr 127.0.0.1:8800
examples/solar/.alela/server -addr 127.0.0.1:8801
examples/blockworld/.alela/server -addr 127.0.0.1:8802
WERKRAUM_DATA_DIR="$PWD/examples/werkraum/.alela/data" examples/werkraum/.alela/server -addr 127.0.0.1:8803
examples/cosmos/.alela/server
examples/web-security/.alela/server
examples/ui-kit/.alela/server
examples/saas/.alela/server
```

- [Puls](http://127.0.0.1:8807/) is a monitoring SaaS demo with two workspaces,
  a shared [browser and app API](examples/saas/README.md), SSE and WebSockets.
  Run `go run ./examples/saas/cmd/watch` in another terminal to follow the same data.
- [Feldnotizen](http://127.0.0.1:8800/) renders a journal with a shared component,
  layout, slug loader and [JSON route](http://127.0.0.1:8800/api/notizen/nebel).
- [Studio Kollektiv](http://studio.localhost:8800/) uses the same process on
  another domain. Open two tabs and change the counter. Click the explanation
  to toggle it locally. POST to /api/me to exercise cookie sessions.
- [Solaratlas](http://127.0.0.1:8801/) renders animated orbits in Go WASM.
  Select Saturn, adjust zoom and expand Leistungsdaten for FPS, heap and GC.
- [Blockworld](http://127.0.0.1:8802/) is a shared voxel world. Move with
  WASD, jump with Space and use mouse buttons to remove and place blocks.
- [Cosmos](http://127.0.0.1:8804/) renders 16,000 stars with a region inspector.
- [Security Lab](http://127.0.0.1:8805/) exercises typed forms, uploads and sessions.
- [UI kit](http://127.0.0.1:8806/) shows independent component instances, derived state and named slots.
- [Werkraum](http://127.0.0.1:8803/) is a shared task board with server-rendered
  forms, JSON persistence, drag-and-drop and SSE updates. Use one process per
  data directory. This local demo has no login.

Browsers normally resolve *.localhost to loopback. To test domain dispatch
without DNS, use `curl -H 'Host: studio.localhost' http://127.0.0.1:8800/`.

## Authoring

```html
<props>
  title string
  tags []string
</props>
<go>
  import "strings"
  heading := strings.ToUpper(title)
</go>
<article>
  <h2>{heading}</h2>
  {#each tags as tag, i}
    <span>{i + 1}. {tag}</span>
  {/each}
  <slot/>
</article>
<style>
  article { padding: 1rem }
  span { color: teal }
</style>
```

Save this as `components/Card.alela` and render it with
`<Card title="Notes" tags={[]string{"Go", "Web"}}>Hello</Card>`.
Props use Go types. Values passed through the component map are checked when
the component runs. Use `{#if cond}`, `{:else if cond}`, `{:else}` and
`{/if}` for branches. See the [compiler guide](pkg/compiler/README.md) for
escaping rules and the supported CSS subset.

Use `{#snippet footer}…{/snippet}` directly inside a component call and
`{@render footer}` inside its template. `{@render children}` is the default
slot. Boolean attributes such as `disabled={busy}` disappear when false.
See [folder components](pkg/build/README.md) for split sources.

An optional site-root `go.mod` keeps your own module path, dependencies and
local packages in `pkg/` and `internal/`. The builder stages a copy and
redirects the framework import to its bundled source. Relative local module
replacements need access to their original directories. Author a Go main
using `web.Run` for custom middleware and security settings.

## Pages and API methods

A single website uses `routes/`, `components/`, `server/`, `static/` and
`wasm/` as needed. For several domains use `sites/<id>/site.json` with
`{"hosts":["notes.example","notes.localhost"]}` and place those directories
beside it. Root components are shared. Each site compiles into its own Go
package. Use unique component and helper names within that package.

| File under routes/ | Behavior |
| --- | --- |
| +layout.alela | Wrap nested pages using a slot |
| +page.alela | GET / |
| +404.alela | Custom response for missing routes |
| posts/[slug]/+page.alela | GET /posts/{slug} |
| posts/[slug]/+load.go | Prepare props before the layout runs |
| api/posts/[slug]/+get.go | GET /api/posts/{slug} |
| api/posts/[slug]/+patch.go | PATCH /api/posts/{slug} |
| api/docs/[...rest]/+get.go | Capture a trailing path |
| (public)/search/+post.go | POST /search |

HTTP methods share the file-routing convention. Use `//go:build alela` on
route Go files so ordinary Go tools skip the repeated Handle names. Alela
reads those files explicitly. For example, use the following GET handler.

```go
//go:build alela

package routes

import "net/http"

func Handle(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/plain; charset=utf-8")
    w.Write([]byte(r.PathValue("slug")))
}
```

Loaders use `func Load(r *http.Request) (map[string]any, error)`. Return
`fs.ErrNotExist` for HTTP 404. Place shared Go helpers in `server/`.
Define `func Middleware(next http.Handler) http.Handler` there to wrap each
page and API route. The [studio example](examples/sites/sites/studio/server/session.go)
demonstrates [cookie sessions](pkg/session/README.md). Static assets and
the browser runtime are public and bypass site middleware.

## Browser behavior

- Include `<script src="/_alela/live.js"></script>` before local action
  registration. Register named callbacks with `alela.action('toggle', fn)`.
  Use `const open = alela.signal('open', false)` and change `open.value`.
  Directives reference names, for example `c:on:click={toggle}`,
  `c:show={open}`, `c:text={title}`, `c:bind={title}`,
  `c:class:active={open}` or `c:attr:aria-expanded={open}`. Call
  `alela.bind()` to reindex local bindings after replacing markup manually.
- A `data-live="/api/events"` container receives text slots marked with
  `data-slot="count"`. Serve a shared `live.New(...)` store at that endpoint.
  An initial snapshot is followed by changed keys. Reconnection receives a
  fresh snapshot. Add `data-live-form` to progressively enhance a POST form.
  The store is process-local. Scope stores to the users allowed to read them.
- Include `<script defer src="/_alela/wasm.js"></script>` on a page with
  `<canvas data-wasm="solar"></canvas>`. Alela builds the corresponding
  `wasm/solar/` Go main package for js/wasm and embeds it gzip-compressed.
  Go's wasm_exec.js bridge starts one instance per module name per document.

## Checks and editor

`make test` runs vet, race tests, generated-module tests and WASM vet.
`make editor` builds and installs the VS Code package from local files.
The extension provides syntax, icons and snippets. It uses the existing
`alela.alela` identifier with the Go grammar. Reload the editor window after
upgrading. No package manager is required for the extension.

Treat templates, server source and static scripts as trusted code. The built
server binds to loopback by default. For deployment use HTTPS, explicit host
configuration, secure cookies, authentication, rate limiting and appropriate
storage. Review the [port status](.spec/02-port-status.md) before migration.

See [external WASM projects](.spec/05-external-wasm.md) for per-module Makefiles, Rust bindings and a Go SHA-256 example.

## License

This Source Code Form is subject to the terms of the Mozilla Public
License, v. 2.0. If a copy of the MPL was not distributed with this
file, You can obtain one at https://mozilla.org/MPL/2.0/.

See [LICENSE](LICENSE) for the full text and [CHANGELOG.md](CHANGELOG.md) for release notes.
