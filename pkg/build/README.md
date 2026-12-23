# Component folders

The build accepts both a flat `components/StatusBadge.alela` file and a folder
named `components/StatusBadge.alela/`. Either form is invoked as
`<StatusBadge/>`. Components can live in nested directories. Their filenames
determine their tag names, so keep those names unique across a site's own and
shared components.

| File inside the folder | Purpose |
| --- | --- |
| `view.html` | Required template markup, including expressions and slots |
| `+props.alela` | Optional Go fields with the same syntax as a flat `<props>` block |
| `+go.alela` | Optional Go imports and render-time statements, as in a flat `<go>` block |
| `style.css` | Optional CSS scoped to this component |
| `client.js` | Optional JavaScript rendered in the same response as a flat `<script>` block |

`+props.alela` and `+go.alela` contain the section contents without wrapper
tags. Use a project's existing `wasm/<module>/` layout for Go WebAssembly.
For a folder used by more than one site, put it in the application-level
`components/` directory.

For example, `examples/sites/components/Masthead.alela/` contains the masthead's
markup, prop declarations, and CSS. Both the notes and studio sites use it.

For a component with client.js, load `/_alela/live.js` in the page head.
The compiler adds an `alela-scope` element around the view and executes
client.js in a function for each instance. The local `root` points to the
element and `alela` supplies its private actions and signals. Use
`alela.onCleanup(fn)` to release timers when the root leaves the DOM.
Bindings resolve to the nearest scope. For a table row or another location
with strict child markup, use a flat template and scope the actual element.

Use `alela.derived('total', ['price', 'quantity'], (p, q) => p * q)`
for explicit acyclic dependencies. `alela.keyed(container, key, create, patch)`
returns a list updater. Pass an array of items with unique keys. The container
must belong to the updater. Create one element per item, then update it in
patch. Retained keys keep their DOM nodes. Call `alela.bind()` to reindex
bindings and SSE slots after replacing markup manually.
