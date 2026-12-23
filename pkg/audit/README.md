# Release audit

Run the strict check from an Alela project or pass the project directory.

```sh
alela check --strict .
alela check --strict --secret-env RELEASE_TOKEN --secret-env SIGNING_KEY .
```

The check reports the site, source path, line and rule for each finding. It
exits unsuccessfully if the audit or release build fails. Ordinary
`alela check` continues to check the build without the release rules.

- **Local references.** Checks literal links, source attributes, image
  candidates, CSS URLs and WASM module names against each site's route and
  asset inventory. Explicit hosts can link across sites. The audit checks
  same-page anchors where markup determines them and accounts for page layouts.
- **Accessibility.** Checks document language and title, image alternatives
  and canvas labels. An empty image `alt` marks decoration. Explicitly hidden
  or presentational images and canvases are exempt.
- **Credentials and scripts.** Flags inline event handlers, JavaScript URLs,
  and recognizable private key and service-token formats in build inputs.
  Each repeatable `--secret-env` names a required, nonempty environment
  variable. Its literal value is checked against build inputs and the raw
  release executable, including matches across read boundaries. Diagnostics
  omit URL and secret values and redact filenames that contain a secret.

The audit uses the route inventory without executing page loaders or API
handlers. It checks authored templates, layouts, components and static
documents. Links computed at runtime, external sites, dynamically generated
anchors and Go-authored response bodies require runtime testing. Secret
checks use literal matching and known signatures. They do not decode
compressed or encoded contents.
