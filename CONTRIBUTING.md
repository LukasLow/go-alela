# Contributing to Alela Go

Thank you for your interest in contributing to Alela Go.

## Prerequisites

- Go 1.27.4 or newer (see [`go.mod`](go.mod)).
- Standard library only: Alela Go and its examples have zero third-party Go
  dependencies. Please open an issue and discuss before proposing any external
  dependency.

## Repository layout

- `cmd/alela/` — CLI entrypoint, project initializer, dev server, and embedded
  offline docs (`cmd/alela/docs/`).
- `pkg/` — compiler, router, security profile, live SSE/WebSocket runtime,
  sessions, static/WASM bundler, and strict project auditor.
- `examples/` — runnable reference applications (`sites`, `solar`, `blockworld`,
  `werkraum`, `cosmos`, `web-security`, `ui-kit`, `saas`).
- `tests/` — contract fixtures and regression suite (see
  [tests/README.md](tests/README.md)).
- `benchmarks/` — local allocation checks and paired container benchmarks (see
  [benchmarks/README.md](benchmarks/README.md)).
- `.spec/` — web contract, port status, security and completeness checklists.

## Guidelines

- **Reproduce first:** When fixing a bug, add a focused failing test in `tests/`
  or the owning package before changing implementation code.
- **Keep authored source separate from generated output:** Modify templates or
  generators under `pkg/` rather than hand-editing generated artifacts, and
  verify the generated handlers.
- **Keep CLI documentation in sync:** Edit Markdown pages under
  `cmd/alela/docs/` and run `make build` to refresh `.bin/alela`.
- **Keep security invariants intact:** Never weaken CSP, nonce generation,
  origin validation, host routing, or upload/request limits for convenience or
  benchmark numbers.
- **Keep framework assets independent** of the Bun comparison fixture under
  `benchmarks/`.

## Checks before opening a pull request

Run the following from the repository root:

```sh
gofmt -l cmd pkg examples tests benchmarks
make test
GOOS=windows GOARCH=amd64 go vet ./...
make build
for site in sites solar blockworld werkraum cosmos web-security ui-kit saas; do
  .bin/alela check --strict "examples/$site"
done
```

`make test` runs `go vet ./...`, `go test -race ./...`, tagged SaaS server
tests, and `GOOS=js GOARCH=wasm go vet` for the WebAssembly examples.

## License

By contributing, you agree that your contributions will be licensed under the
Mozilla Public License, v. 2.0. See [LICENSE](LICENSE).
