# File-based web routes

Pass the application directory to `routes.Scan`, then pass the returned sites
and the generated handler resolver to `routes.New`. The latter returns an
`http.Handler` suitable for `http.Server`.

| Application file | Route |
| --- | --- |
| `routes/+page.alela` | `GET /` |
| `routes/(journal)/posts/[slug]/+page.alela` | `GET /posts/{slug}` |
| `routes/posts/[slug]/+post.go` | `POST /posts/{slug}` |
| `routes/docs/[...rest]/+get.go` | `GET /docs/{rest...}` |
| `routes/+404.alela` | Custom 404 page |

The scanner assigns every handler an exported Go identifier and returns its
absolute source path. API source files use `package routes` and declare
`func Handle(w http.ResponseWriter, r *http.Request)`. Read dynamic segments
with `r.PathValue("slug")`. Parenthesized groups are excluded from the URL.
The router uses Go ServeMux specificity, method handling, and redirects.
Conflicting patterns fail during discovery.

For multiple domains, move each site's `routes` and `static` directories into
`sites/<id>/` and add a `site.json` with `{"hosts":["blog.example","localhost"]}`.
The dispatcher reads the request Host authority, strips the port, and matches
DNS names case-insensitively. Unknown hosts receive 421. A single application
root with `routes/` accepts any valid host.

Regular files under each site's `static/` directory are available under
`/static/`. Populate `Site.Static` with an embedded filesystem rooted at that
directory for deployment without the source tree. Populate `Site.Assets` with
generated files to serve under `/_alela/`.
