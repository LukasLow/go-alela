# Trusted reverse proxies and forwarded metadata

Status: Opt-in

Trusting a caller-supplied forwarding header can bypass origin checks, spoof the public hostname, or expose an unencrypted upstream listener.

## Current behavior

`BehindTLSProxy` uses explicit server configuration when comparing browser origins. The check reads the request Host authority and takes the external HTTPS setting from the configured profile. [Proxy option](../../pkg/security/profile.go), [origin comparison](../../pkg/security/origin.go)

## Release decision

Preserve the expected Host at the proxy, keep the backend reachable only from authorized upstreams, and strip or overwrite forwarded headers if application code consumes them.

## Verification

Verify that a public HTTPS origin succeeds with proxy configuration, an HTTP or unrelated origin fails, and direct client access to the private backend is blocked.
