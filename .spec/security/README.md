# Security review

Start with the boundaries of each site. Test host selection, session revocation, object ownership, cookie writes and private live subscriptions before deployment. Review recovery and incident handling with the operator.

Use [OWASP ASVS](https://owasp.org/www-project-application-security-verification-standard/) as a broader verification reference. This inventory is a code review aid, without certification or a claim of exhaustive coverage.

## How to read the 86 topics

Each topic describes current behavior, a release decision and a suggested verification. These checks are a plan for the target deployment. Status describes framework support, independent of severity or whether an application passes. Reassess after framework changes.

- **Default** (17) — automatic within the scope described.
- **Opt-in** (19) — available through explicit configuration or a helper.
- **Partial** (18) — some controls exist and gaps remain.
- **Open** (10) — no dedicated implementation identified.
- **External** (22) — owned by the application, infrastructure or organization.

[Current publication model](../03-publication.md) · [Layout proposal](../04-project-layout.md)

## Browser, HTTP and live connections

| Topic | Support |
| --- | --- |
| [Site-specific static and runtime assets](web-asset-isolation.md) | Default |
| [Browser cookie scope and flags](web-browser-cookies.md) | Opt-in |
| [Clickjacking and embedded pages](web-clickjacking.md) | Default |
| [Cross-origin resource sharing](web-cors.md) | Open |
| [Cross-origin opener and resource policies](web-cross-origin-isolation.md) | Default |
| [CSP report-only and violation collection](web-csp-reporting.md) | Opt-in |
| [Content Security Policy and response nonces](web-csp.md) | Default |
| [CSRF tokens for cookie-authenticated forms and fetches](web-csrf-tokens.md) | Opt-in |
| [DOM updates and client-side cross-site scripting](web-dom-xss.md) | Opt-in |
| [Host routing and virtual-host boundaries](web-host-routing.md) | Default |
| [Public HTTP errors and panic disclosure](web-http-error-disclosure.md) | Default |
| [HTTP read deadlines and slow requests](web-http-timeouts.md) | Partial |
| [Browser JavaScript resource trust](web-javascript-resources.md) | Partial |
| [Network listener binding and reachability](web-listener-exposure.md) | Default |
| [Content type and MIME sniffing](web-mime-sniffing.md) | Default |
| [Origin checks on state-changing requests](web-origin-checks.md) | Default |
| [Browser feature permissions](web-permissions-policy.md) | Default |
| [Referrer disclosure](web-referrer-policy.md) | Default |
| [Browser and intermediary response caching](web-response-caching.md) | Default |
| [Route matching and HTTP method boundaries](web-route-matching.md) | Default |
| [Open redirects and safe destinations](web-safe-redirects.md) | Opt-in |
| [Server-rendered cross-site scripting](web-server-rendered-xss.md) | Default |
| [Server-sent-event framing and transport](web-sse-framing.md) | Opt-in |
| [Server-sent-event subscriber and reconnect scope](web-sse-subscriber-scope.md) | Partial |
| [Static asset path confinement](web-static-assets.md) | Default |
| [Template and component trust boundary](web-template-trust.md) | Default |
| [Public TLS and HSTS](web-tls.md) | External |
| [Trusted reverse proxies and forwarded metadata](web-trusted-proxy.md) | Opt-in |
| [Trusted Types for browser injection sinks](web-trusted-types.md) | Opt-in |
| [URL attributes and executable schemes](web-url-attributes.md) | Default |
| [WebAssembly module delivery and encoding](web-wasm-delivery.md) | Opt-in |
| [WebAssembly CSP and browser execution](web-wasm-policy.md) | Opt-in |
| [WebSocket framing and connection lifetime](web-websocket-frames.md) | Opt-in |
| [WebSocket handshake and same-origin policy](web-websocket-upgrade.md) | Opt-in |

## Identity, authorization and data

| Topic | Support |
| --- | --- |
| [Account and tenant audit history](data-account-audit-history.md) | External |
| [Account recovery and credential reset](data-account-recovery.md) | Open |
| [Account registration and address verification](data-account-registration.md) | Open |
| [Account suspension and deletion](data-account-suspension-and-deletion.md) | Open |
| [Application abuse and tenant quotas](data-app-abuse-and-quotas.md) | Partial |
| [Native app API authentication](data-app-api-authentication.md) | Partial |
| [Attachment quarantine and private downloads](data-attachments-and-private-downloads.md) | Open |
| [Authentication and principals](data-authentication-principals.md) | Partial |
| [Resource ownership and object-level authorization](data-authorization-resource-ownership.md) | Partial |
| [Roles, delegation and privilege changes](data-authorization-roles-and-delegation.md) | Open |
| [Billing state and product entitlements](data-billing-entitlements.md) | Open |
| [Billing webhook authenticity and idempotency](data-billing-webhooks.md) | External |
| [Password, passkey and multifactor credentials](data-credentials-and-mfa.md) | External |
| [Data retention and erasure](data-data-retention-and-erasure.md) | External |
| [Database query and identity scoping](data-database-query-safety.md) | External |
| [Transactional checks and concurrent writes](data-database-transactions-and-concurrency.md) | External |
| [Private values in validation and error output](data-error-and-secret-redaction.md) | Partial |
| [Federated sign-in](data-federated-sign-in.md) | External |
| [File upload acceptance limits](data-file-upload-acceptance.md) | Opt-in |
| [Injection at template, query and command sinks](data-injection-at-data-sinks.md) | Partial |
| [Outbound fetch and server-side request forgery](data-outbound-fetch-and-ssrf.md) | External |
| [Privacy minimization and user data exports](data-privacy-minimization-and-data-exports.md) | External |
| [Service credentials and scoped API tokens](data-service-tokens-and-scopes.md) | Open |
| [Session expiration and revocation](data-session-expiration-and-revocation.md) | Opt-in |
| [Session identifiers and fixation](data-session-identifiers.md) | Opt-in |
| [Durable sessions and restart behavior](data-session-persistence.md) | Opt-in |
| [Signed tokens and purpose boundaries](data-signed-token-scope.md) | Opt-in |
| [Tenant invitations and membership acceptance](data-tenant-invitations.md) | Open |
| [Tenant isolation for SaaS data](data-tenant-isolation.md) | Partial |
| [Tenant offboarding and ownership transfer](data-tenant-offboarding.md) | External |
| [Replay and single-use proofs](data-token-replay-and-single-use.md) | Partial |
| [Typed input and application invariants](data-typed-input-validation.md) | Opt-in |

## Deployment and build integrity

| Topic | Support |
| --- | --- |
| [Backups and safe recovery](ops-backup-restore.md) | External |
| [Build input boundaries and symbolic links](ops-build-inputs.md) | Partial |
| [Untrusted projects and build execution](ops-build-trust.md) | External |
| [Automated release security checks](ops-ci-gates.md) | Partial |
| [Resource exhaustion and overload](ops-ddos.md) | Partial |
| [Debug endpoints and source maps](ops-debug-endpoints.md) | External |
| [Go modules and dependency inventory](ops-dependency-inventory.md) | Partial |
| [DNS ownership and abandoned domains](ops-dns.md) | External |
| [Generated source and cache integrity](ops-generated-cache.md) | Partial |
| [Incident response and disclosure](ops-incident-response.md) | External |
| [Runtime isolation and least privilege](ops-least-privilege.md) | External |
| [Logs and sensitive diagnostic data](ops-log-hygiene.md) | Partial |
| [Security monitoring and alerting](ops-observability.md) | External |
| [Secret detection in sources and artifacts](ops-secret-scan.md) | Opt-in |
| [Runtime secret storage and rotation](ops-secret-storage.md) | External |
| [Service worker origin privileges](ops-service-workers.md) | Open |
| [Artifact provenance and signing](ops-supply-chain.md) | External |
| [Third-party scripts and integrity](ops-third-party-assets.md) | Partial |
| [Threat model and trust boundaries](ops-threat-model.md) | External |
| [Security updates and vulnerability triage](ops-toolchain-updates.md) | External |
