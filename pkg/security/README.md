# Web security

`security.Wrap` wraps an HTTP handler once, at the trust boundary. The zero
profile enforces Content Security Policy, same-origin browser writes, security
headers and a 64 KiB request body limit. `ReportOnly` changes the browser's CSP
disposition while keeping host, origin and request limits active. Set
`ReportURI` to an origin-relative reporting endpoint when collecting violations.
Treat reports as untrusted input.

```go
handler := security.Wrap(routes, security.Options{
    Hosts: []string{"example.com"},
    HSTS: true,
})
```

The profile writes its own headers as the response commits. It permits
same-origin static files and per-request nonces on developer-owned script and
style elements. `Nonce(r)` returns that nonce. JavaScript string evaluation,
inline event handlers, inline style attributes, objects, base URL overrides,
foreign form targets and framing are excluded from the policy. Before
committing a particular response, call `EnableWASM(w)` to allow WebAssembly
compilation in that document. A site with an independent, uniformly WASM-based
document scope can configure `AllowWASM`. `RequireTrustedTypes` is suitable for
documents whose scripts already confine trusted DOM sinks to the `alela`
policy. HTML responses and cookie-bearing or authorized responses are private
and uncacheable. Use hashed assets for publicly cacheable static responses.

Serve production traffic over HTTPS. With TLS termination at a trusted proxy,
preserve the original Host. Configure `BehindTLSProxy` to treat the browser
origin as HTTPS when HSTS is configured elsewhere. The middleware ignores
forwarded authority headers. `Hosts` provides exact or single-label wildcard
restrictions when routing does not already enforce host ownership.
`SafeRedirect` approves root-relative targets and HTTPS authorities from an
explicit list. App authorization remains responsible for principals and objects.

## Forms and sessions

A native form obtains a token with `CSRFToken(w, r)` and renders it into an
escaped hidden `_csrf` field. Fetch actions can use `X-Alela-CSRF` with
`CheckCSRF`. Tokens are host-scoped Secure cookies. Missing, mismatched and
duplicated tokens fail. Typed `ParseForm` actions also require a same-origin
Origin header. The router-level check without form parsing admits clients that
send neither browser header. Authenticate those requests at the application
boundary.

Define a `Schema[T]` from typed rules and a decoder for validated fields.
Validation supports required values, length, pattern, choices, email,
integer and checkbox fields. Native and JSON forms can render an escaped
422 response using `FormState`. `WriteValidationJSON` emits that format
directly. Secret values and uploads are excluded from the redisplay map.
Pass protocol and security errors to `WriteError`. It emits a safe status and
stable code.

Multipart is opt-in. The overall request, decoded fields, file counts and
individual files are capped. File rules require an allowlist and check
sniffed media. The filename is display data. For persistence, assign a new
server-generated name, validate the full file format, and keep untrusted
uploads outside executable origins.

`SecureSessions` wraps the process-local session manager with HTTPS-only
cookies and duplicate-cookie rejection. Install its middleware inside
`Wrap` and use `session.From(r)` inside an action. Rotate the ID and CSRF token
on privilege changes, revoke on logout, and enforce resource permissions on
every action. [The runnable example](../../examples/web-security) shows this flow
without using real credentials.

## Coverage

Tests cover enforced and report-only policies, nonce variation, per-response
WebAssembly permission, host and origin guards, body budgets, streaming,
panic responses, redirects, CSRF, typed validation, redaction, bounded
uploads, and secure session rotation and revocation. A panic before headers
produces a generic incident reference. A panic after a stream starts aborts
the connection.

HTTP server read and header deadlines are configured by the host. A raw
handler reading a streamed request body must handle `http.MaxBytesError`
or return it through `WriteError`. Session storage is process-local and
has a fixed expiry. Application-side transactions, durable shared sessions,
resource authorization, scoped credentials, upload quarantine, trusted-rich
HTML, output secret scanning, and deployment-specific time or rate budgets
remain separate controls.
