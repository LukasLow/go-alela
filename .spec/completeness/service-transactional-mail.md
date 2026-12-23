# Transactional email delivery

Status: External

Registration, invitations and recovery need a dependable path to the user.

## Current behavior

The demo creates sessions directly and has no mail queue, templates, bounce handling or sender setup.

[examples/saas/server/session.go](../../examples/saas/server/session.go)

## Release decision

Provide retryable delivery, sender authentication, localization, accessible plain text and time-limited action links. Keep operational mail distinct from subscriptions.

## Verification

Exercise delayed delivery, duplicate jobs, expired links and a hard bounce. Confirm the application offers a useful recovery path.
