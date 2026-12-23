# Security Lab

Run from the repository root:

```sh
go run ./examples/web-security
```

Open [the local lab](http://127.0.0.1:8805/). Enter a fictional name such as
River, the address `river@example.test`, and a throwaway word. Attach an
optional PNG or JPEG up to 32 KiB. Saving the sample rotates the session ID
and CSRF token. The result shows the stored name, email and uploaded byte
count. **Clear session** revokes the ID and expires both cookies.

The example uses Secure cookies and is intended for loopback or HTTPS.
There is no identity verification. The word and image contents are discarded.
Sessions expire after 30 minutes and exist only in the server process.

Build a standalone executable:

```sh
go run ./cmd/alela build -o /tmp/alela-web-security ./examples/web-security
/tmp/alela-web-security -addr 127.0.0.1:8805
```

Both forms work with native HTML. A same-origin client can request
`Accept: application/json` for JSON validation responses (422) and
`{"redirect":"/"}` after a successful operation. Supply the original
`Origin` and matching CSRF cookie and field or header on every POST.
