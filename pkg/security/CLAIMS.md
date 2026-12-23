# Signed tokens and authorization

`security.Signer` implements Rust Alela's `security::signed` v1 wire format.
It uses Go's standard HMAC-SHA256 implementation and preserves the Rust domain
separation, big-endian byte lengths, unpadded base64url, and exclusive Unix
expiry. For rotation, call `security.NewSigner(current, previous)` or pass a slice
of secrets as variadic arguments. Put the newest secret first. `SingleSigner`
takes one secret. Use independently generated random secrets of at least 32 bytes and
keep the old secret available until its tokens expire. `EphemeralSigner` uses
a fresh random secret that lives for the lifetime of that signer.

`Sign` and `Verify` use the system clock. `SignUntil` and `VerifyAt` take
explicit Unix seconds. Verification checks the MAC before reporting expiration.
Signed payloads are readable, and a valid token can be replayed until expiry.
Use server-side nonce or version checks when an action requires single-use
semantics. Bound token length at the input boundary for untrusted requests.

The server-side `security.Authorize` helper works with the request session
provided by `session.From`. Pass its errors to `security.WriteError` to send
HTTP 401 for a missing or blank principal and HTTP 403 when the supplied policy
denies access. The caller
establishes identity after authentication, supplies the resource policy, and
rechecks mutable permission inside the write transaction.

The Go tests compare fixed fixtures computed independently from the Rust wire
definition. They cover empty and binary payloads, a UTF-8 purpose, the full
unsigned expiry range, key rotation, and malformed input. The fixtures verify
wire interoperability by specification. The tests ran in Go.
