# Browser feature permissions

Status: Default

A document or its embedded content may request access to camera, microphone, location, payment, USB, or other privileged APIs.

## Current behavior

The response profile disables camera, microphone, geolocation, payment, and USB through Permissions-Policy. [Header construction](../../pkg/security/profile.go)

## Release decision

Review other powerful APIs used by the application and verify the effective restrictions in supported browsers. Keep the public proxy from weakening the response.

## Verification

Verify the configured feature list at the public endpoint. A browser feature-permission test should show that a listed feature is blocked by policy.
