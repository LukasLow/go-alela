# Alela Go changelog

## 0.0.3

- Added GitHub Actions CI workflow (`.github/workflows/ci.yml`) running `gofmt`,
  `make test` (vet, race detector, tagged SaaS tests, WASM vet), Windows
  cross-vet and strict checks across all eight examples.
- Added a top-level `.alela` component example and status badges to `README.md`.
- Added `SECURITY.md` (vulnerability reporting and deployment boundaries) and
  `CONTRIBUTING.md` (contributor workflow and verification gates).
- Audited tracked files and Git history for private paths and credentials and
  replaced a local benchmark baseline path in `benchmarks/results/http-f5ea597/README.md`
  with a generic placeholder.

## 0.0.2

- Bundled runtime sources and client scripts carry MPL-2.0 notices. The VS Code
  extension (0.3.1) includes the license and declares MPL-2.0.
- Standalone init no longer takes a checkout path from compiler debug data.
- Strict project checks hold the lock through audit and compilation. Dev
  retries edits when another process temporarily owns the project lock.
- Managed servers allow active HTTP requests to finish during shutdown.
  Custom streams can observe shutdown with live.ServerStopping.
- Enhanced POST forms tolerate controls named after DOM properties, respect
  submitter overrides and leave other methods to the browser. The Go suite
  also exercises the client test when a supported Node version is available.

## 0.0.1

Initial development release based on the stabilization work through b73c5f5. Native Windows verification is outstanding.

### Changes

- Overlapping project publishers now fail early, including while external
  modules build or the CLI compiles an already checked bundle.
- Managed servers send a WebSocket close on shutdown and drain SSE requests.
  The Windows development supervisor closes a dedicated pipe to request exit.
- Enhanced forms resolve the native target when a control is named action.
  The browser fixture checks named submitters, scoped teardown, navigation,
  live slots and a real Go WASM instance.
- `alela init --multi-host team` creates three host mappings. Keep the default
  listener or run separate host-restricted processes. The default starter
  remains unchanged.
- See [upgrade and deployment](cmd/alela/docs/release.md), the [test map](tests/README.md)
  and [load checks](benchmarks/results/stability/README.md).

### Local evidence

Go 1.27.4 on macOS ARM64. The release gate used `go vet ./...` and
`GOFLAGS="-count=1 -p=2" make test`, including race checks, tagged SaaS
tests and WASM vet. The opt-in Chrome test and form cases ran with the
race detector. The Go test process is instrumented, its child builds use
ordinary flags. Earlier parallel WebSocket runs encountered loopback dial
timeouts before handshake. The isolated rerun and complete gate passed with
the original timeouts.

All eight examples passed strict checks. A standalone starter generated
with c02b5e8 passed after exchanging its runtime, regenerating, checking
and building it with the candidate. A live dev edit on loopback closed the
old WebSocket with code 1000, completed SSE, served the new page, allowed
both connections to reopen and drained them again on interrupt.

Windows amd64 vet, CLI build and cross-compilation of the web, CLI and
contract test binaries passed. Run the tests on Windows before relying on
its restart and filesystem behavior. The browser check covers Chromium.
The short local load tests cover memory-backed sessions and file-backed
storage. External databases, distributed state and prolonged production load
remain outside that evidence.

### Version and rollback

Use the version and exact source commit together when reporting
a failure. Keep CLI, runtime, application configuration and generated output
at matching revisions. A stable 1.0 release requires a separate decision
after platform checks. Preserve the previous deployment for rollback.
