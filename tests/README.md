# Alela contract tests

Run from the repository root. The review cases started red on the original review snapshot. They participate in normal Go test discovery. Keep their assertions enabled when changing behavior. A single issue can affect several HTTP requests.

```sh
go test -count=1 -short ./tests
go test -count=1 ./tests
go test -count=1 -race ./...
go test -count=1 ./tests -run '^TestRoutes$/^slug$/^health$'
go test -count=1 ./tests -run '^TestProject$/^app-catalog$'
```

Use `-count=1` because subprocesses read inputs outside the outer Go test's cache tracking. Add `-json` for machine-readable events. The race detector covers the outer Go test process. Child builds use their ordinary flags.

For a Go-only loop without CLI builds or child processes, run

```sh
go test -count=1 ./tests -run '^(TestRoutes|TestCompiler|TestOriginPolicy|TestLiveEvent|TestSecurityHeaders|TestWASMNegotiation)$'
```

## Adding a project

Copy [the catalog case](testdata/apps/catalog) to `testdata/apps/<name>`. Each directory is discovered automatically. The runner overlays its `repo/` on a private copy of a real initialized starter. Supply only the files you want to add or replace. Keep the starter module name and generated handler API. The smallest example has two files.

`testdata/apps/greeting/repo/alela/routes/www/greeting/+page.alela`

```html
<main>Hello Alela</main>
```

`testdata/apps/greeting/want.json`

```json
[
  {"Name":"render","URL":"https://example.test/greeting","Status":200,"Contains":"Hello Alela"},
  {"Name":"missing","URL":"https://example.test/absent","Status":404}
]
```

Run it with `go test -count=1 ./tests -run '^TestProject$/^app-greeting$'`. The runner bundles once per project, compiles its generated handler in a child Go test and passes every request to that handler via `httptest`. No listener, DNS lookup or server startup is involved. Each request gets a fresh recorder. Requests share handler state and must supply their own cookies. Child failures include the exchange name in the outer test log.

* Each entry requires Name, absolute URL and Status. Method defaults to GET. Headers and RequestBody describe the request.
* WantHeaders checks selected response headers. Body compares the exact string, including trailing newlines. An empty Body requires zero bytes. Omit Body to leave it unchecked. Contains matches a substring.
* Use a nonempty array. Unknown fields and trailing JSON fail the case.

## Choosing the test layer

* [Route cases](testdata/routes) use the same JSON format with a standalone scanner layout under `repo/`. Route handlers return a marker such as `default GET /robots.txt`. This checks dispatch independently of code generation. Built-in endpoints and assets use their real responses.
* [Project tests](project_test.go) use named overlays in [testdata/projects](testdata/projects) for mutations, expected failures and CLI output. The suite builds the CLI once and initializes one shared starter lazily. Each test changes its own temporary copy. At most three project cases run concurrently. Short mode keeps lightweight project checks and skips full app compilation and dev restarts.
* [Dev tests](dev_test.go) run the actual CLI with a file-based signal probe and no listener. The fallback main.go edit checks that rebuilding works. The probe handles both POSIX interrupts and the managed Windows stdin pipe. TestLiveShutdown in pkg/web opens real SSE and WebSocket connections in a subprocess.
* [Live forms](testdata/live-form/submit.mjs) exercise the real submission listener with an intercepted fetch and Go form parsing. Use Node 22+ for this test. It skips if Node is missing. No package installation is required.

## Review coverage

See the [joint review](../.todo/README.md) and [Neon follow-up](../.todo/neon.md). Names below are under TestProject unless prefixed with Test. These are representative reproductions. A passing case covers only the specific inputs it exercises.

| Finding | Cases |
| --- | --- |
| Executable output, route validation | not-executable, missing-icon, reserved-static, reserved-_alela |
| Invalid API declaration and last working output | invalid-handler, failed-build-keeps-registry |
| Missing legacy WASM module | legacy-external |
| Watcher and restart | dev/root-edit, dev/graceful-drain |
| Site package names and embedded Go sources | site-main, site-public |
| Authored paths and site IDs | route-sources, strict-location |
| Generated file ownership and drift | facade-ownership, generated-ownership, check-drift, check-missing |
| Security of mounted handlers | public-handler, TestSecurityHeaders |
| Authored source scanning | audit-main.go, audit-pkg-status-status.go, audit-internal-test-key.go, audit-alela-external-demo-client.js |
| Component isolation and collisions | shared-folder, flat-to-folder, folder-to-flat, normalized-component |
| Built-in endpoint precedence | TestRoutes/slug, TestRoutes/catch-all, TestRoutes/exact |
| Upgrade tokens and origin policy | TestOriginPolicy |
| Linked project inputs | input-link-main.go, input-link-www.json |
| Compact media rules, HTML case and imports | TestCompiler, import-shadow |
| WASM response encoding | TestWASMNegotiation |
| Enhanced forms | TestLiveForm |
| Installed CLI source lookup | relocated-init |

The suite requires handler validation during bundling, strict drift detection without publishing changes, standalone initialization outside the checkout and URL-encoded default text forms. Explicit multipart forms and file uploads retain multipart encoding. Strict mode still executes project build steps such as external Makefiles.

Additional controls cover cold versus incremental output after edits, errors, renames and deletion, multi-host isolation, duplicate methods, SSE framing, and the compiled catalog's page, API and asset requests.

## Release checks

- TestConcurrentBundle holds a separate CLI inside a Makefile while another writer attempts publication. TestBundleConsumerLock checks writer and strict-check consumers and release after errors.
- TestCrossSiteModuleLinks in pkg/audit verifies destination-specific Go WASM, loader and external module links. TestMultiHostStarter in cmd/alela compiles and probes shared and separate listeners.
- TestBrowserLifecycle compiles a private fixture, opens a disposable headless Chromium profile and checks three page loads, scoped action cleanup, a form with a submitter named action, SSE subscription cleanup and Go WASM startup. No driver installation is required.
- The [application load checks](../benchmarks/results/stability/README.md) are separate from routine tests.

```sh
ALELA_BROWSER=/path/to/chromium go test -count=1 -run '^TestBrowserLifecycle$' ./tests
go test -count=1 -race ./pkg/web ./pkg/live
GOFLAGS=-count=1 make test
```

On Windows run the native CLI, web and dev tests before claiming restart support. A cross-build alone cannot establish pipe delivery, process cleanup or directory replacement semantics.
