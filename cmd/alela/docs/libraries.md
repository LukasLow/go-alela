# UI libraries

A project with `alela/routes` can compile trusted component sources from Go
modules. A library can live in another repository. The app builds the
renderers, so the library does not check in generated Go code.

## Create and preview

```sh
alela init --lib --module example.org/design design
alela libdocs design
alela playground design
```

The playground serves on 127.0.0.1:8080 by default. Use `-addr` before the
directory to change it. The CLI runs a temporary app against the local module.
Reload the page after component edits. Restart the playground after changing
the manifest, examples or prop and slot documentation.

Keep a root Go package (the starter includes library.go) and an
`alela.lib.json` manifest in the module root, for example

```json
{"version":1,"exports":["Button","Card"]}
```

Version 1 describes the manifest format. Use Go module versions for releases.
Put components in `components/` using the usual flat or folder layout.
Component names must be unique within the module. Only exported entries
are public. A component under `components/internal/` cannot be exported.
A plain `<Button/>` inside a library refers to its own component, including
private helpers. Use another top-level `<use>` for another module.
Cyclic references fail the build.

Add an optional `examples/Button.alela` fragment using the alias `ui`.
The playground renders one example per export, falling back to an empty
component call. `alela libdocs` writes Markdown with props, slots and
examples to stdout.

## Install in an app

From the app directory, select a published version or use a local checkout.

```sh
# Published library
alela add example.org/design@v1.2.0

# For local development instead
go mod edit -replace=example.org/design=../design
alela add example.org/design@v0.0.0
```

The commands use Go module tooling. Commit go.mod, go.sum if present, and
the generated build-tagged import under alela/ so `go mod tidy` retains
template dependencies. Use `go mod download` on a fresh checkout. For
workspace development, include the app and library in go.work. Template
resolution honors that workspace. Module edits and compilation of the app's
Go packages use the app's own go.mod, so keep any Go imports resolvable
there too. Run `alela dev` to watch component and asset changes across roots.

In an app page, layout or component, declare one alias per line, scoped to
that file. The same export can have different aliases in different files.

```html
<use>
  ui "example.org/design"
</use>
<ui.Button disabled={false}>Save</ui.Button>
```

Run `alela bundle` and `alela check --strict`. To upgrade, use
`alela update example.org/design@v1.3.0` or omit the version for latest.
After removing template references, `alela remove example.org/design` deletes
the tagged import. Run `go mod tidy` to drop the requirement if no Go package
still imports it. Local replace directives are preserved.

## Assets and trust

Only referenced library components and their dependencies are compiled.
The full public trees `assets/` and `styles/` of each used library are
served under `/static/lib/<module>/`. Conflicts with app files fail the
build. Link global tokens explicitly, then load app overrides, for example

```html
<link rel="stylesheet" href="/static/lib/example.org/design/styles/tokens.css">
<link rel="stylesheet" href="/static/theme.css">
```

Use CSS variables in scoped styles. Load `/_alela/live.js` for client.js.
Keep external WASM builds in the app. A library cannot install build hooks.
Strict checks inspect assembled library templates and published assets.
Templates include executable Go and browser code. Review library sources
and dependencies before installation or preview. Auditing cannot sandbox
that code. Never put secrets in public asset directories.
