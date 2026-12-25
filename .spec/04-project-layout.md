# Alela SaaS project layout

Implementation status. The initial CLI now supports a single-site dashboard starter, +api.alela, shared assets and components for www and app, multiple host mappings, bundle.go and zz_output. Development reuses compiled views in memory and checks output ownership. The optional --multi-host starter supports www, app and api on a shared address or separate host-restricted processes. The full SaaS starter, multiple listeners within one process, opt-in shared policy, document templates and persistent compiler cache remain proposals. See the [usage guide](../README.md).

Original design proposal. The [existing builder](../pkg/build/build.go) generates a temporary project. The [current dispatcher](../pkg/routes/dispatch.go) selects a site by host on one server address. The commands and conventions below describe a future starter.

## What alela init should produce

```text
go.mod
main.go
alela/
  config.go
  bundle.go                          generated, wires sites and listeners
  routes/
    www/+page.alela
    app/+page.alela
    api/v1/monitors/+api.alela
    api/v1/monitors/[id]/+api.alela
    api/v1/events/+api.alela
  components/
    +shared/Button.alela
    app/MonitorCard.alela
  static/
    +shared/logo.svg
    www/favicon.ico
    app/favicon.ico
  documents/
    www/robots.txt.alela
    www/llms.txt.alela
  zz_output/                         generated
    www/
      routes.gen.go
      v_home_94730a6f36822e16.gen.go
      public/
    app/
    api/
pkg/
  monitors/
    handlers.go
    service.go
    service_test.go
.alela/cache/                        disposable local state
```

The root main imports the project's alela package, passes application dependencies into its constructor and owns shutdown. Keep config.go hand-written. The generated bundle.go only assembles sites and registers listeners. No package init side effects. Keep imports one-way from main to alela to site packages to domain packages. Shared interfaces live below the site packages.

Keep Go handlers in ordinary packages so gopls sees their real names and imports. A route declaration names a method and a typed symbol from a configured package alias. For example, the proposed monitors collection contains

```text
GET  monitors.List
POST monitors.Create
```

Parse this as a small declaration language. Reject duplicate method/path pairs, invalid symbols and unknown aliases at their source locations. Emit typed Go references for signature checks. Register the same API routes on api at /v1 and explicitly mount them on app at /api/v1. Use the same authorization and tenant checks for browser and native clients, with CSRF checks for cookie writes. An SSE or WebSocket endpoint follows the same mounting rules. No automatic exposure on www.

## Sites, ports and sharing

| Site | Development listener | Allowed host | Shared static files |
| --- | --- | --- | --- |
| www | 127.0.0.1:8080 | www.localhost | yes |
| app | 127.0.0.1:8081 | app.localhost | yes |
| api | 127.0.0.1:8082 | api.localhost | no |

Group sites by bind address. In production all three can share a listener with separate hostnames behind a trusted TLS proxy. Look up the actual listener first, then the allowed host on that listener. A forged Host port cannot select another listener. Reject duplicate bindings at build time and unknown hosts with 421. Bind all sockets before serving, close on partial failure and drain all on shutdown. Keep canonical public origins independent of bind addresses. Different ports create distinct browser origins but cookies are not port-scoped.

Reserve +shared under static and components. Leave shared available as an ordinary name. Only opted-in sites receive shared assets at /static/logo.svg. Never expose the +shared path itself. Require explicit component imports. Resolve site-local files before shared ones, report shadows and fail on ambiguous duplicates or case collisions. No shared routes, private files or inherited publication policy. Stage approved assets under each site's public directory for go:embed without parent traversal. Do not copy raw template sources.

## Documents as outputs

Start with the site's validated public inventory and trusted canonical origin. A fixed favicon is a file. A sitemap is structured data. A custom crawler policy can be a text template. A frequently changing catalog can use a handler.

For a reserved document URL, resolve an explicit exact GET, a local static document, a site template, an explicitly shared fallback and finally a framework default, in that order. Require intentional overrides when two authored sources claim one URL. Diagnose catch-all interception. A shared template must render separately for each site's inventory. Never inherit another site's rendered document. Preserve a private site's deny policy unless explicitly reviewed.

A possible www/robots.txt.alela for an intentionally public host is

```text
User-agent: *
Allow: /
Sitemap: {{.SitemapURL}}
```

Use restricted text/template with typed inputs for plain text and Markdown, no environment, filesystem, arbitrary helpers or request context. Reject missing fields and line breaks in single-line values. Escape Markdown labels and validate links. Use encoding/xml for sitemaps and encoding/json for manifests and JSON-LD. Validate final bytes, MIME type, canonical host and GET/HEAD consistency. Generate once per inventory revision. Keep a handler escape hatch for live data. See [publication today](03-publication.md) and [document coverage](completeness/discovery-templates.md).

## Incremental generation

Use one flat Go package per site. This bounds registry churn and avoids Go import paths containing [id] or +shared. Keep a source map to the original path and line for diagnostics.

1. Scan normalized repository-relative paths with slash separators. Reject paths escaping the root and case aliases. Derive a stable symbol and filename from the path and artifact kind. Check shortened digest collisions against full identities. Never use scan position as identity.
2. Store the input digest separately in a versioned manifest. Hash length-delimited source and companion bytes, relevant options, compiler identity and dependencies whose output is inlined. Track shared changes only for consumers. Let Go handle changes to normally imported Go functions.
3. Reuse an output only when its input key and output digest match. Missing or corrupt state causes regeneration. Rebuild route tables on binding changes, documents on inventory changes, assets and WASM on their own inputs. Never cache personalized responses or secrets.
4. Serialize writers. Stage and validate a complete generation before publishing. Skip identical writes. Keep the last good server running on failure. Delete only obsolete generated files recorded in the previous manifest after checking ownership and containment. Publish the manifest last. Recover interrupted writes by validating the complete set on restart.
5. Exclude generated directories and bundle.go from dev watches. Have alela bundle refresh sources, alela build bundle before go build, and alela dev maintain them. Generate the initial set during init so the editor works immediately. Track generated Go and required embedded files together if plain go build must work after clone. Ignore the cache. Check for generated drift in CI.

## Experiment and acceptance

Run `go run .spec/experiments/template-cache.go` from the framework root. The [experiment](experiments/template-cache.go) compares byte-identical output across 31 interleaved samples per mode. On an M1 Max with 22 flat example templates, the median was 7.417 ms for reading and compiling all templates, 0.350 ms for reading, hashing and reusing in-memory output and 0.451 ms with one forced miss (badge.alela).

The file list stays fixed. This excludes folder components, scanning, persistence, writing, route assembly, WASM and Go compilation. The result supports skipping repeated template compilation. It does not measure directory layout or total build latency.

Before shipping, compare clean and incremental trees after edits, additions, deletion, rename, shared dependency changes, compiler upgrades, stale outputs and interrupted writes. Test wrong-host/wrong-port requests and per-site asset leakage. Measure end-to-end cold build and save-to-response latency separately.
