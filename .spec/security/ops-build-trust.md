# Untrusted projects and build execution

Status: External

A project can contain executable Go, generated code, browser code and arbitrary build inputs.

## Current behavior

Build and dev invoke Go tools and dev starts the generated server. Running the authored main can also trigger a source build. No project sandbox is provided.

[pkg/build/build.go](../../pkg/build/build.go) · [pkg/web/source.go](../../pkg/web/source.go) · [cmd/alela/main.go](../../cmd/alela/main.go)

## Release decision

Only build trusted projects on a developer host. Isolate untrusted reviews with minimal credentials, writable paths and network access. Separate build and deployment identities.

## Verification

Review a CI job for inherited tokens and write permissions. Verify a pull-request build cannot read deployment secrets or publish artifacts.
