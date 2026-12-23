# Alela Go web contract

Alela compiles a website to a single Go executable. The server, templates, CSS, optional browser code and WebAssembly all ship in that executable. An ordinary page requires no browser runtime. The compiler and examples use only the Go standard library. The project has no desktop, mobile, Tauri or native host mode.

## Source graph

A website root contains routes/, components/, static/ and wasm/. A multi-site root has sites/<id>/site.json with an explicit hosts array, and one routes/ per site. Root components are shared, site components are local. Static files and WASM are isolated per site. An unknown domain never falls back to another tenant. The generated registry maps hosts to independent Go muxes. The server does not trust forwarded host headers.

+page.alela handles GET, +404.alela handles missing pages, and +layout.alela surrounds descendant pages through <slot/>. Files such as +get.go and +post.go attach API methods to the same path grammar. Dynamic segments [slug] and [...path] use r.PathValue. Parenthesized groups are invisible in URLs. Route files are trusted Go source. API handlers use the standard http.HandlerFunc signature. A site may define package-level helpers in its server/ directory. Names in the same site share one Go package.

## Execution

Compile markup and Go expressions ahead of time. The server buffers HTML before writing headers. Literal markup belongs to the developer. Dynamic text, attributes and links have separate escaping requirements. Raw scripts are trusted source code. Local controls bind to explicit client actions without eval. Live state can be shared or keyed per session. A revisioned event stream sends text updates and an initial snapshot on reconnect. Untrusted updates never become HTML. Use HTTP endpoints for writes and reject cross-origin unsafe requests.

WASM islands are explicit. Each wasm/<name> Go main package is built once for js/wasm. A page opting into /_alela/wasm.js declares data-wasm on the island root. A shared Go loader starts one instance per module per document. Animation loops reuse buffers and expose timing metrics. WASM is optional for SSR, forms and live updates.

## Cutover

Keep the existing Rust tree and its uncommitted changes intact. Port web behavior incrementally and measure real pages. Acceptance needs isolated domains, HTML and API routing, escaped parameters, nested layouts, static content, live updates across two tabs, a running solar renderer, a standalone binary and the installed .alela grammar. Rust source syntax, native shells and automatic source conversion are outside this first implementation.
