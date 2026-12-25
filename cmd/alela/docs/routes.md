# Domains, pages and shared HTTP APIs

In an initialized project each directory in alela/routes identifies a site. For multiple sites assign explicit hosts in alela/sites/<site>.json, for example {"hosts":["app.example.com"]}. Hosts share one listener.

A page at alela/routes/www/products/[id]/+page.alela can render

    <main>Product {r.PathValue("id")}</main>

To expose one API for a browser and a native client put this line in alela/routes/www/api/v1/status/+api.alela

    GET status.Show

Implement Show(w http.ResponseWriter, r *http.Request) in pkg/status. Add one declaration per method. Return explicit status codes and a Content-Type. Enforce authentication and resource ownership in the handler or middleware for every client.

Put public assets in alela/static/www or alela/static/+shared. Use /static/ for URLs. Keep /_alela/ for runtime assets. For configured sites, explicit literal handlers can override discovery endpoints. Matching discovery files precede wildcard routes. Test discovery and health responses on each host. Verify with alela routes DIR and HTTP tests.
