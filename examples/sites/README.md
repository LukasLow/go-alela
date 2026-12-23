# Two domains in one binary

Run `go run ./cmd/alela run -addr 127.0.0.1:8800 examples/sites` from the repo root.

- http://notes.localhost:8800/ serves server-rendered journal pages without scripts.
- http://studio.localhost:8800/ serves an SSE counter with a browser-local toggle.
- The same URL paths can have different handlers and static assets on each site.
- The journal works under 127.0.0.1 and localhost too. Unlisted hosts receive 421.

The notes example loads a slug through +load.go, renders it with the outer
+layout.alela and provides its JSON representation through +get.go. The studio
uses +post.go for writes and +get.go for an SSE stream. POST /api/me on the
studio host twice with the same cookie jar to check session isolation.

Both sites use the shared `components/Masthead.alela/` folder. Its
`view.html`, `+props.alela`, and `style.css` assemble into the same
`<Masthead/>` component.
