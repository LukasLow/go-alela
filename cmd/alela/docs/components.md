# Authoring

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

## Shared UI libraries

For native source imports in projects with `alela/routes`, run
`alela docs libraries`. Use a top-level `<use>` declaration and a qualified
component such as `<ui.Button/>`.

## Sharing precompiled renderer packages

For the init layout, put common components in `alela/components/+shared/`
for www and app, or in `alela/components/<site>/` for one site. A site-local
component takes precedence over a shared component with the same name.
The original layout uses application-level and site-level `components/`.
A Go import does not discover `.alela` files in `pkg/` or another module,
and a Go import alone does not register a component namespace.

For trusted single-file server-rendered components, an explicit Go library
build can generate an exported renderer in an ordinary package using the
`github.com/LukasLow/go-alela/pkg/compiler` API:
`compiler.CompileWeb("example.org/design/Badge.alela", source, "design", "Badge")`.
Use a stable logical source filename (including the package path), Go package
name and exported renderer name; write the returned Go source to the package
and regenerate it before bundling the consuming app. Import the package in a
view and bind its renderer to a local component identifier:

```html
<go>
  import "example.org/design"
  Badge := design.Badge
</go>
<Badge label="Ready">Details</Badge>
```

Here the generated `design.Badge` has the renderer signature
`func(io.Writer, *http.Request, map[string]any) error`. Web generation
preserves the compiler's escaping, scoped CSS and response nonce behavior.
This is a manual library build, not a component-import or asset-discovery
feature. The consuming bundle does not assemble companion files, publish a
library's static or external WASM assets, or audit the library's original
markup as a discovered component. Audit the library independently, explicitly
stage required assets, and test rendered output and generated-source freshness.
Prefer the ordinary component directories when you need the full application
bundle and strict source audit.
