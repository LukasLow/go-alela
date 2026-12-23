# HTTP sessions

`session.Manager` wraps a Go HTTP handler and supplies a request-scoped session
through `session.From`. It keeps values in memory and sends the browser an opaque
random ID in a host-only, HttpOnly cookie. The browser receives a cookie on the
first successful write or explicit rotation.

```go
manager, err := session.New(session.Options{
    Secure: true,
    TTL:    30 * time.Minute,
})
if err != nil {
    return err
}
handler := manager.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    current, _ := session.From(r)
    if current.Get("visited") == "" {
        current.Set("visited", "yes")
    }
    fmt.Fprintln(w, "Welcome")
}))
```

Enable `Secure` on HTTPS deployments, including those terminating TLS at a
reverse proxy. The secure default cookie is named `__Host-alela_session` and
the default SameSite policy is Lax. A session is scoped to the request hostname.
Case, a trailing DNS dot, and the port do not affect that scope. Forwarded host
headers are ignored.

Call `Rotate` after authenticating the user and before storing elevated
privileges. Check its error before continuing. Rotation preserves values,
replaces the ID and starts a fresh lifetime. Call `Logout` to revoke the current
ID and expire the cookie. Call cookie-writing operations before the response
headers are committed. SameSite complements application CSRF checks on
state-changing authenticated routes.

The default fixed lifetime is 12 hours. Reads and updates leave that deadline
in place. The manager defaults to 1,024 sessions, each with up to 16 keys.
Keys and values default to 128 and 1,024 bytes. `Set` ignores a write beyond a
configured limit. `Rotate` returns an error when it cannot issue an ID. Sessions
are local to a manager in one process. A server restart discards them, and
instances do not share session data.

## Optional durable sessions

Use one provisioned store for one manager on macOS or Linux. Create a
dedicated owner-only directory on a local filesystem. Provision once and
then open the same path and options on each startup:

```go
options := session.Options{Secure: true, TTL: 30 * time.Minute}
path := "/srv/private/session/sessions.json"

// Run once during provisioning.
if err := session.ProvisionDisk(path, options); err != nil {
    return err
}

// Run on each startup after provisioning.
manager, err := session.OpenDisk(path, options)
if err != nil {
    return err
}
defer manager.Close()
```

The path must be absolute. The parent directory must be owned by the service
user with no group or other access. Keep the directory and its ancestors under
a trusted administrator's control. The database and advisory lock files are
owner-only. The advisory lock prevents another cooperating process or manager
from opening the same namespace. Keep the lock file and the database at the
provisioned location. Use separate files for independent trust boundaries.

Snapshots contain application values in plaintext and SHA-256 digests of the
random bearer IDs. Use protected storage and avoid storing credentials in
session values. Writes sync a temporary file, replace the snapshot atomically,
and sync the directory before publishing a cookie. Each session operation
commits independently. Authorization and transactions that include another
store remain the application's responsibility. Close the manager after the
HTTP server and its handlers stop.

Use `SetChecked` and `LogoutChecked` when committing application actions so
storage and validation failures reach the caller. A disk write failure makes the
manager unavailable. Before response headers commit, its middleware returns
503 and withholds pending cookies and handler output. It rejects later
requests from every session in that manager. Complete session mutations before
writing response headers. A storage error can leave the last durable state
uncertain. Before reopening, resolve storage errors and invalidate the store if
you cannot confirm a required revocation. Restoring an old snapshot can revive
sessions and is unsafe. Keep the system clock accurate.

Every mutation rewrites the snapshot and holds the manager lock. The storage
format is versioned, checks the options used for provisioning and has a
128 MiB snapshot ceiling. Use modest session counts and value sizes. The
backend is intended for a single server on a local filesystem with reliable
advisory locking, atomic rename and sync. The memory backend remains available
through `New` on all supported platforms.
