# Secret detection in sources and artifacts

Status: Opt-in

Accidental credentials in client files, generated code or distributable binaries can outlive a deployment.

## Current behavior

Strict checks identify some key and token signatures. Repeatable `--secret-env` scans for named literal values in selected sources and the executable. The source walk is selective. Encoded, compressed and transformed data may be missed.

[pkg/audit/audit.go](../../pkg/audit/audit.go) · [pkg/audit/secrets.go](../../pkg/audit/secrets.go) · [pkg/audit/README.md](../../pkg/audit/README.md)

## Release decision

Run checks with synthetic canaries, scan repository history separately, inspect unpacked browser bundles and rotate confirmed exposures. Avoid providing live production secrets to an untrusted build.

## Verification

Use a disposable marker across a scanner chunk boundary. Expect failure without the marker in output. Test the uncompressed WASM payload separately.
