# Publication and security

Each site has its own optional `site.json`. In a multi-site project each site
must declare explicit hostnames. See [Feldnotizen](../examples/sites/sites/notes/site.json).
A site without a configuration uses ordinary routing without generated discovery.

- `hosts` selects domains. `canonical_url` is a trusted HTTPS origin. Forwarded
  headers and request authorities never supply public URLs.
- `public` maps exact paths to a title and optional description. Each path must
  match a page. Enumerate concrete parameter values. Check data availability
  separately because scanning never executes loaders. A configured site's
  other rendered pages receive an HTTP noindex directive. Access control is
  independent. Keep account data out of public routes even when authenticated.
- One inventory feeds robots.txt, sitemap.xml, llms.txt, canonical URLs and
  Open Graph metadata. Explicit GET routes and then corresponding root files
  in static/ take precedence. Review overrides separately.
- `icon` points to a file under /static/. `manifest` requires a name and a
  public root. `json_ld` opts into structured page data. `health` enables
  /healthz. `change_password` sets a local redirect from the well-known URL.
  Supply both `security_contact` and RFC 3339 `security_expires` to publish
  security.txt. Renew the contact before expiry.
- Use [strict checks](../pkg/audit/README.md) before release. Verify live
  responses, redirects, user permissions, keyboard controls and assistive
  technology separately. An install manifest alone provides no offline support.

The generated server wraps application middleware in the [security profile](../pkg/security/README.md).
Configure it once through `web.Options.Security`. Set `BehindTLSProxy` only
behind a trusted HTTPS terminator preserving Host and blocking direct access.
Use [signed claims](../pkg/security/CLAIMS.md) for readable expiring state and
[server sessions](../pkg/session/README.md) for private data. Enable CSRF
validation on write actions. The default origin guard permits clients with
no browser origin metadata, so it cannot establish a caller's identity.

## Review guides

Use the [security checklist](security/README.md) and [site completeness checklist](completeness/README.md) for a release review. The [SaaS layout and incremental build proposal](04-project-layout.md) describes future conventions.
