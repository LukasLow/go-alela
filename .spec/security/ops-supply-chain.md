# Artifact provenance and signing

Status: External

A binary with an unknown origin can include altered templates, middleware or an unexpected runtime.

## Current behavior

Generated sources include the embedded runtime and the builder uses trimpath. There is no signing service or production artifact verification gate.

[pkg/build/build.go](../../pkg/build/build.go) · [pkg/bundle.go](../../pkg/bundle.go)

## Release decision

Record compiler version, source revision, reviewed configuration, resolved inputs and output digest. Sign release artifacts using the deployment platform and verify before activation.

## Verification

Verify the deployed digest against release records. Demonstrate rejection of an unapproved artifact in a staging environment.
