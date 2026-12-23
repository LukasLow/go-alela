# Typed input and application invariants

Status: Opt-in

## Risk

Malformed or ambiguous inputs can reach sensitive actions when validation is limited to interface controls.

## Current behavior

Form schemas parse and validate declared field kinds, sizes, patterns, choices and requiredness before decoding an application type. The Puls JSON handlers bound decoding and reject unknown fields. [Typed forms](../../pkg/security/forms.go) · [Puls JSON parsing](../../examples/saas/server/http.go)

## Release decision

Validate semantic constraints such as quantities, money units, plan transitions and cross-field rules. Use normalized forms deliberately and enforce durable constraints at commit.

## Verification

Submit duplicate fields, boundary lengths, malformed encoding, unknown JSON fields, trailing documents and invalid field combinations. Confirm input rejection occurs before a mutation.
