# Upgrades and deployment

## Pin the compiler and runtime together

Record the Go version, framework revision and CLI checksum in the release log.
Build the CLI from that revision with `make build`. Use the same revision for
the application runtime. Generated code may require newer helpers even when
the authored templates are unchanged. Keep the last working binary, sources,
runtime and generated files together for rollback.

For a checkout-based project, inspect `go.mod` before updating its local
replacement. Run the following in the application directory, adjusting the path.

    go mod edit -replace=github.com/LukasLow/go-alela=/absolute/path/to/go-alela
    alela bundle .
    alela check --strict .
    go test ./...
    alela build -o ./dist/server .

For a standalone project with a replacement pointing at `./alela/runtime`,
install the new CLI outside any framework checkout. From an unrelated empty
working directory, with ALELA_SOURCE unset, run `alela init fresh`. Confirm
that fresh/alela/runtime/go.mod exists. Compare the old runtime with any local
edits, back it up outside the project, and replace the entire runtime directory
with the fresh copy. Keep the application's own go.mod, routes, packages and
configuration. Run the four application commands above starting at bundle.
Review changes to the facade and registry together. CI can run strict check
before any regeneration to detect drift.

On Windows and other systems using a directory lock, even a strict check
needs a writable project root to create and remove .alela-bundle.lock.
A competing bundle, strict check or project build fails with "bundle in progress".
Let the active process finish, then retry. On Windows and other systems using
the directory fallback, an abrupt exit can leave an empty .alela-bundle.lock
in the project root. Only remove that empty directory after verifying that no
publisher is active. Plain Go commands and older CLIs do not honor this lock.
Strict checks can run trusted external Makefiles.

## Operate the binary

Run the binary as an unprivileged user on loopback behind a TLS terminator.
Keep a host allowlist, preserve the original Host and reject unexpected hosts.
Configure BehindTLSProxy only when the proxy is the sole trusted ingress.
Allow WebSocket upgrades and turn off buffering for SSE. Allow at least the
five-second shutdown window plus process exit time before forcing termination.
Send SIGTERM or interrupt on Unix. A managed Windows CLI child uses its stdin
pipe for shutdown. Leave ALELA_MANAGED_STDIN unset for ordinary deployments.

Probe an actual page and API using their configured host. Check the expected
status and MIME type, a fresh CSP nonce on consecutive responses, and private
cache policy on HTML. Test reconnection after a restart. Recreate subscriptions
from a fresh snapshot. Clients must handle dropped connections and timeouts.
An application using its own HTTP server owns shutdown of its upgraded sockets.

Keep secrets outside the binary and public directories. Set a writable data
directory when the application requires persistence. Back up and test restoring
that state separately. The demo credentials and process-local stores are
examples. Replicas require an explicit design for session revocation, rate
limits, storage and event delivery. Roll back the binary and its matching
configuration if probes fail. Check data compatibility before restoring state.
