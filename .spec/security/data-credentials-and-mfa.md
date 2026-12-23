# Password, passkey and multifactor credentials

Status: External

## Risk

Weak verifiers, lost factor challenges and reusable enrollment codes expose accounts even when session cookies are protected.

## Current behavior

Alela supplies typed forms and a session store. Password storage, passkey ceremonies, enrollment and second-factor requirements belong to the application or its chosen identity provider. [Typed forms](../../pkg/security/forms.go) · [HTTP session manager](../../pkg/session/session.go)

## Release decision

Use an established credential provider or implementation. Bind each factor challenge to the correct account and operation, expire it promptly and require recent verification for sensitive changes.

## Verification

Exercise incorrect factors, reused enrollment proofs, concurrent recovery and factor removal. Confirm a password-only session cannot enter a flow that requires a stronger authentication level.
