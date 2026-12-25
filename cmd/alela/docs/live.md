# Browser behavior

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
  GET and dialog submissions use normal browser behavior.
  For custom long-lived streams, select on both `r.Context().Done()` and
  `live.ServerStopping(r.Context())` to exit when a managed server drains.
  The latter channel is nil under an independently managed HTTP server.
  The store is process-local. Scope stores to the users allowed to read them.
- Include `<script defer src="/_alela/wasm.js"></script>` on a page with
  `<canvas data-wasm="solar"></canvas>`. Alela builds the corresponding
  `wasm/solar/` Go main package for js/wasm and embeds it gzip-compressed.
  Go's wasm_exec.js bridge starts one instance per module name per document.
