# Public TLS and HSTS

Status: External

Plain HTTP exposes credentials and response content to network observers and modification in transit.

## Current behavior

The generated convenience server opens a plain TCP HTTP listener. The security profile can emit HSTS, with subdomains included, when enabled. HTTPS may be supplied by a trusted external terminator or by embedding the handler in an HTTPS server. [Listener](../../pkg/web/server.go), [HSTS and origin profile](../../pkg/security/profile.go)

## Release decision

Operate valid certificates and HTTPS at the public edge, and redirect public HTTP to HTTPS there. Enable HSTS only after verifying the affected subdomains can remain HTTPS-only.

## Verification

Verify certificate and hostname validity from outside the deployment, the HTTP redirect, and the HSTS header on HTTPS. Test browser cookies and WebSocket connections over the same public origin.
