# Go modules and dependency inventory

Status: Partial

An application's dependency tree can change independently of the dependency-free framework.

## Current behavior

The framework currently uses the standard library. The builder stages application go.mod and go.sum, can preserve external replacements and substitutes its bundled runtime. WASM and benchmark tools have separate inputs.

[go.mod](../../go.mod) · [pkg/build/module.go](../../pkg/build/module.go) · [benchmarks/README.md](../../benchmarks/README.md)

## Release decision

Inventory each application and its WASM builds separately. Review resolved modules and replacements, maintain a bill of materials, and separate benchmark dependencies from deployable artifacts.

## Verification

Compare `go version -m` on a built executable with the expected modules and toolchain. Inspect every WASM module and flag unexpected local replacements.
