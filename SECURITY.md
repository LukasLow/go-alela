# Security Policy

## Supported versions

Alela Go is currently in early development (`0.0.x`). Security fixes are
applied to the latest release on `main`.

Keep the CLI, bundled runtime, application configuration and generated output
pinned to the same revision (see [Upgrades and deployment](cmd/alela/docs/release.md)).

## Reporting a vulnerability

Please do **not** report security vulnerabilities through public GitHub issues.

Use [GitHub Private Vulnerability Reporting](https://github.com/LukasLow/go-alela/security/advisories/new)
(`Security` → `Report a vulnerability`) to submit a confidential report.

When reporting, please include:

- Alela Go version/tag and exact commit SHA
- Go version and operating system
- Affected layout or package (for example compiler, router, security middleware,
  live runtime, or CLI)
- Minimal reproduction steps or a failing test case
- Assessment of impact and any suggested mitigation

Reports are reviewed on a best-effort basis by the maintainer. Please allow
time for triage and coordinated disclosure before publishing details.

## Security model and deployment boundaries

- **Trusted build inputs:** `.alela` templates, server Go code, site
  configuration and static scripts are treated as trusted author code.
  `alela check --strict` may also execute external module Makefiles.
- **Default HTTP hardening:** The built server binds to loopback by default and
  applies CSP with per-request nonces, `X-Frame-Options`,
  `X-Content-Type-Options`, origin checks and request body limits.
- **Production operation:** Deploy behind a TLS terminator with explicit host
  allowlists, enable `BehindTLSProxy` only when that proxy is the sole trusted
  ingress, configure authentication and rate limiting for your application, and
  keep secrets outside compiled binaries and public/static directories.

For detailed guidance see [Publication and security](.spec/03-publication.md),
[Security profile](pkg/security/README.md), [Upgrades and deployment](cmd/alela/docs/release.md)
and the [Security checklist](.spec/security/README.md).
