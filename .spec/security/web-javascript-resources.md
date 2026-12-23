# Browser JavaScript resource trust

Status: Partial

A compromised executable dependency or user-writable same-origin script can run with application privileges.

## Current behavior

Generated pages can use a locally served runtime. The compiler requires static script attributes in web mode and the CSP permits same-origin script resources and trusted nonced scripts. Asset provenance and third-party script pinning depend on application controls. [Compiler](../../pkg/compiler/attr.go), [script policy](../../pkg/security/profile.go), [runtime embedding](../../pkg/build/build.go)

## Release decision

Review browser dependencies, keep user uploads away from trusted script URLs, and specify integrity and deployment controls for dependencies you introduce.

## Verification

Verify the browser network waterfall on a representative page and confirm the executable requests match the expected local assets and approved versioned dependencies.
