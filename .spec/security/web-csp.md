# Content Security Policy and response nonces

Status: Default

Injection can turn script and style elements into execution paths when the browser accepts arbitrary inline content.

## Current behavior

The generated server wraps routes in a strict policy with a fresh response nonce, same-origin restrictions for scripts and connections, and disabled inline script attributes. The compiler inserts the response nonce into trusted script and style elements. [Generated server wiring](../../pkg/build/main.tmpl), [policy](../../pkg/security/profile.go), [nonce binding](../../pkg/compiler/parse.go)

## Release decision

Keep trusted scripts reviewed and preserve the CSP through ingress and CDN rules. Same-origin scripts permitted by the policy are trusted, so avoid serving user-controlled active content on the application origin.

## Verification

Verify with `go test ./pkg/security -run TestStrictAndReportOnlyProfiles`. Fetch the same HTML twice and compare the nonces in its headers and markup.
