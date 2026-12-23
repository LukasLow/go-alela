# Third-party scripts and integrity

Status: Partial

A trusted external script can act with the privileges of the document, including access to its DOM.

## Current behavior

The compiler requires static script attributes and generates nonces. A nonce can authorize an external script. The compiler does not pin vendor bytes or generate integrity metadata.

[pkg/compiler/parse.go](../../pkg/compiler/parse.go) · [pkg/security/profile.go](../../pkg/security/profile.go)

## Release decision

Prefer reviewed local assets. For external versions pin content where supported, configure appropriate cross-origin behavior and minimize the information sent to vendors.

## Verification

Inspect emitted scripts and the actual browser network log. In a controlled fixture change the pinned resource and confirm the integrity check blocks it.
