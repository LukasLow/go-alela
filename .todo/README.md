# Alela framework verification

Reviewed the local perf/optimizer-2 tree based on 470ac2b, including uncommitted and new files. Scope is the Go framework, CLI and framework examples. This is a review snapshot. Checked entries identify the original reproductions now covered by regression tests. The descriptions below preserve the historical observations.

## Follow-up verification

The [test map](../tests/README.md) connects findings to executable cases. The
stabilization branch also checks simultaneous publishers, cross-site module
links, browser lifecycle, SSE and WebSocket shutdown. See the [application
load results](../benchmarks/results/stability/README.md) and [operating
guide](../cmd/alela/docs/release.md). Coverage is specific to these cases.

- [ ] Verify development restarts, locks and directory replacement on native Windows. The stdin shutdown path was exercised on macOS and cross-compiled for Windows.
- [ ] Keep optional [layout proposals](../.spec/04-project-layout.md) separate from the release checks. The multi-host starter can run one host per process. A multi-listener process, configurable inheritance and persistent compiler cache are still proposals.

## Original joint assessment

Astra Medium and Neon High reviewed Alela. Both consider local prototyping viable. Hold an unrestricted production release of the new layout until the checks below and the [additional Neon findings](neon.md) are addressed. The original layout has broader example coverage, with shared routing and audit issues still open. Neon could see the preliminary checklist, so overlapping items are corroborations rather than a blind second review.

Start with executable and router validation, safe handler defaults, reserved paths, and agreement between strict checks and the produced binary. Then address component isolation, generation ownership and dev tooling. A green check on a sample is insufficient evidence for unsupported combinations.

## Original release blockers

- [x] **Require an executable main package.** In an initialized app change the package clause in main.go from main to library. Both strict check and build succeed. The output is an ar archive. Validate the selected Go package and executable entry point before accepting an artifact. See [projectBuild](../cmd/alela/init.go).
- [x] **Reject routes shadowed by reserved asset paths.** Publish a page at alela/routes/www/static/news/+page.alela and list /static/news in site metadata. Strict check passes and the sitemap advertises it, yet the running server responds 404. Validate the effective HTTP dispatch for /static/ and /_alela/ across both layouts. See [router](../pkg/routes/dispatch.go).
- [x] **Validate the complete route tree before publishing or building a project.** In an initialized project set alela/sites/www.json to `{"icon":"/static/absent.svg"}`. Ordinary check and build succeed. Starting that binary exits with a missing-icon panic. Strict check catches this case. Run the same validation as the legacy builder, including static assets, public page paths and ambiguous routes. Require a controlled diagnostic and preserve the last working server. See [project builder](../pkg/build/project.go), [dispatch](../pkg/routes/dispatch.go) and [router template](../pkg/build/main.tmpl).
- [x] **Keep the last valid generated project available on failure.** Change the starter declaration to `GET status.DoesNotExist`. Bundle succeeds and replaces the registry. Check then reports an undefined symbol from a generated adapter. Decide whether bundle promises type checking, validate before promotion in build/check/dev, and map errors back to +api.alela. See [build order](../cmd/alela/init.go) and [publication](../pkg/build/project.go).
- [x] **Align external WASM audit with output.** A legacy project from alela new passes strict check with a script pointing to /_alela/external/ghost.mjs and returns 404 for that URL. Reject unsupported imports or resolve them through the same inventory as the builder. Test both layouts and cross-site references. See [audit](../pkg/audit/links.go) and [external bundler](../pkg/build/external.go).

## Developer workflow

- [x] Track authored Go files beyond main.go in dev. Editing helper.go in the starter root left the previous version running until main.go was touched. Include authored Go inputs in alela/ and keep generated output excluded. See [fingerprint](../cmd/alela/main.go).
- [x] Reject or safely map the site name `main`. Renaming the starter's www route directory to main produces a non-importable Go program. Check other reserved and case-colliding names. See [site mapping](../pkg/build/project.go).
- [x] Report authored paths and site IDs in routes and diagnostics. The initialized project prints default and routes/api/v1/status/+get.go instead of www and alela/routes/www/api/v1/status/+api.alela. See [CLI](../cmd/alela/main.go).
- [x] Cover generated bundle.go with the same ownership policy as zz_output or document the precise exception. Appending a local comment while preserving the generated header silently loses the comment on the next bundle. The file is marked generated. Protect authored files and explain the recovery path.
## Verification performed by the integrating reviewer

- Go 1.27.4, darwin/arm64. Ran go vet, uncached go test -race across the module, tagged SaaS server tests, WASM vet on three modules and git diff --check.
- Built sites, solar, blockworld, werkraum, cosmos, web-security, ui-kit and saas. All eight also passed alela check --strict.
- Built a fresh starter with the CLI and plain Go. Exercised the homepage and JSON API through dev, introduced an invalid template and observed the previous server remain available, then verified corrected content after rebuild.
- Reproduced the CLI and build defects in this file in disposable directories. Remaining layout goals are proposals. Astra Medium independently identified the non-executable artifact, reserved route, dev watcher, icon, facade and legacy module cases. Its separate checks also confirmed working external digest delivery with gzip, MIME types and page-scoped WASM CSP. These focused checks do not certify every deployment or browser. No production code was changed by this review.
- Neon High also ran the Go, race, WASM and eight example checks. It exercised the digest module with Node and verified the CLI in temporary projects. The integrating reviewer separately reproduced four additional cases involving the raw handler, source scanner, public embed root and shared component overlay. Other additional findings are attributed to Neon.
- Browser execution, Linux and Windows runtime behavior, and full application-level audits were outside this verification pass.
