# Additional framework findings from Neon High

These are follow-up items for the same local tree as the [joint checklist](README.md). Overlaps with Astra Medium are tracked once in the main checklist. This review covered framework behavior. It did not certify an application's security.

Checked entries refer to the specific original reproductions in the
[executable case map](../tests/README.md). Historical descriptions are kept
for context. See [release guidance](../cmd/alela/docs/release.md) for the
current deployment boundary.

## Original production review

- [x] **Make the public handler safe to mount.** [The generated facade](../pkg/build/project.go) selects the raw router in [main.tmpl](../pkg/build/main.tmpl). A direct HTTP recorder test returned 200 without CSP or X-Frame-Options. A custom mount also misses limits and origin handling. Keep [web.Run](../pkg/web/server.go) applying the wrapper exactly once and give raw composition a distinct, documented API. Test nonces, headers, body limits and origin policy in both paths.
- [x] **Define and test the coverage of strict checks.** A synthetic credential-shaped comment was reported in main.go but passed in pkg/status/status.go. [The source scanner](../pkg/audit/audit.go) and [input staging](../pkg/build/project.go) omit application packages, internal code and external module sources. Include relevant authored inputs, document exclusions, and distinguish pattern checks from explicit environment-value checks on the final artifact. Test missing module links in both layouts.
- [x] **Separate generated Go packages from embedded assets.** A site named public writes Go files into the [embed root](../pkg/build/main.tmpl). The built executable contained generated source markers. This demonstrates unintended embedding. HTTP disclosure was not established. Separate package and asset roots and test both public and main as site names.
- [x] **Resolve component overrides as a whole.** A local Card.alela/view.html silently inherited client.js from +shared/Card.alela in a test bundle. [The current copy loop](../pkg/build/project.go) overlays individual files before [component discovery](../pkg/build/components.go). Define precedence by component identity, keep unrelated shared JS and CSS out of local overrides and test flat versus folder and normalized-name conflicts.
- [x] **Set precedence for discovery and health URLs.** Neon received HTML from a top-level dynamic page for robots.txt, sitemap.xml, llms.txt, healthz, manifest.webmanifest and favicon.ico, including explicit static files. [Dispatch](../pkg/routes/dispatch.go) and [publication](../pkg/completeness/site.go) treat any matching GET as an override. Keep intentional exact routes, flag broad matches and test response type and content with slugs and catch-alls. Document the compatibility decision.

## Correctness and hardening

- [x] Match WebSocket upgrade tokens consistently in [origin checks](../pkg/security/origin.go) and [live upgrades](../pkg/live/ws.go). The built-in live handler performs a separate origin check. Custom upgrades relying on the generic wrapper require review.
- [x] Apply consistent input policies for links to site configuration and main.go in the [project staging path](../pkg/build/project.go). Document the trusted project boundary and test symlink diagnostics.
- [x] Test [CSS scoping](../pkg/compiler/css.go) for compact media queries such as `@media(max-width:600px)`. Neon observed unscoped selectors in generated CSS.
- [x] Normalize HTML tag and attribute case consistently in [parsing](../pkg/compiler/parse.go) and [attribute handling](../pkg/compiler/attr.go). Test nonce injection and WASM import discovery with mixed case. Reserve [compiler import aliases](../pkg/compiler/compiler.go) so a prop named like an imported package cannot break generated Go.
- [x] Provide a read-only drift check for CI. The documented check command regenerates output in place, which can hide stale generated files. Preserve authored changes, stage before replacing files and serialize writers.
- [x] Verify bounded drain, SSE completion, WebSocket close and the managed stdin control path. See TestLiveShutdown, dev/graceful-drain and the release notes.
- [ ] Run the restart and live connection tests on native Windows.

## Interoperability and documentation

- [x] Respect case, quality values and explicit exclusions during [WASM encoding negotiation](../pkg/routes/assets.go).
- [x] Align [enhanced form submission](../pkg/client/live.js) with [ParseForm](../pkg/security/forms.go). Document multipart opt-in or use URL encoding for forms without files. Add an end-to-end example.
- [x] Explain which commands need a local checkout, how ALELA_SOURCE is located, and how to relocate or replace an initialized application's local go.mod replacement. Test an installed CLI outside its source tree.
