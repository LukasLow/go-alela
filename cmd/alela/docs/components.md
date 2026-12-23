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
