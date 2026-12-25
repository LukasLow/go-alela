# Alela Go 1.0.0-rc.1

Local candidate from main at ee6390c, 25 December 2026. This is a validation
build. Native Windows verification is outstanding. No remote release or
migration of existing applications is implied.

## Changes to exercise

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

## Local evidence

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

## Version and rollback

Use the candidate identifier and exact source commit together when reporting
a failure. Keep CLI, runtime, application configuration and generated output
at matching revisions. A stable 1.0 release requires a separate decision
after platform checks. Preserve the previous deployment for rollback.
