# Alela compiler

`compiler.Compile(filename, source, packageName, functionName)` returns formatted Go
source. Give it a project-relative filename for stable diagnostics and CSS scope
IDs. The generated function has this signature and needs only the standard
library unless the template imports additional packages.

```go
func Page(w io.Writer, r *http.Request, props map[string]any) error
```

```html
<props>
  title string
  tags []string
</props>
<go>
  import "strings"
  heading := strings.ToUpper(title)
</go>
<Card title={heading}>
  {#if len(tags) > 0}
    {#each tags as tag, i}
      <span class="tag tag-{i}" c:show={open.value}>{tag}</span>
    {/each}
  {:else if r != nil}
    <p>No tags for {r.URL.Path}</p>
  {:else}
    <p>No tags</p>
  {/if}
</Card>
<style>
  .tag { font-weight: bold }
  :global(body) { margin: 0 }
</style>
```

- Top-level `<props>` accepts named Go struct fields. Keys match exactly.
  Missing and nil values yield zero values. Wrong types return an error.
  Top-level `<go>` runs after binding props and before writing markup.
  Reserve `w`, `r`, `props`, and the `__alela` prefix. Go checks types when
  you build the generated package.
- Use balanced markup. Capitalized tags call unqualified Go renderer
  identifiers. In projects with `alela/routes`, declare a [UI library](../../cmd/alela/docs/libraries.md)
  in a top-level `<use>` block to call its exports as `<ui.Button/>`.
  For [precompiled renderer packages](../../cmd/alela/docs/components.md#sharing-precompiled-renderer-packages),
  bind the imported Go function to a local alias in a `<go>` block.
  A bare component attribute passes true, an unquoted expression keeps its Go type,
  and quoted values become strings. Inside Card, use `<slot/>` to invoke the
  optional `props["children"]` callback of type `func(io.Writer) error`.
- Text and ordinary attribute expressions are HTML escaped. URL attributes
  accept relative references and HTTP, HTTPS, mailto and tel schemes.
  Other schemes yield `#ZgotmplZ`. Resource origins remain your responsibility.
  Dynamic event handlers, inline CSS, srcdoc, srcset and other compound
  contexts are rejected. Use `&#123;` for a literal opening brace in markup.
- Client directives such as `c:show={open.value}` become literal attributes.
  Script bodies stay verbatim. CSS selectors receive a per-template attribute.
  Use `:global(selector)` as a separate selector or selector segment to opt
  out. Grouping rules such as @media are scoped recursively. Native CSS nesting
  inside declaration blocks and keyframe renaming are outside this subset.
- Compile trusted templates only. Go code, scripts, CSS, static markup and
  client expressions are executable or trusted content. Writer errors propagate
  immediately and can leave partial output.

In web builds scripts require static attributes. The trusted compiler supplies
a per-response nonce to script and style tags. The literal script source
`/_alela/wasm.js` activates browser WASM compilation for the rendered document.
A script in an unrendered branch does not grant that capability. Use
`{@render children}` for the default slot. A direct child
`{#snippet footer}…{/snippet}` provides a named slot consumed with
`{@render footer}`. Optional slots render nothing when absent.
