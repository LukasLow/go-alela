# Product contact and help

Status: External

People need a reachable support channel, especially when locked out or when payment fails.

## Current behavior

Layouts allow reusable navigation and footer links. No product support address or help workflow is provided.

[examples/sites/sites/notes/routes/+layout.alela](../../examples/sites/sites/notes/routes/+layout.alela)

## Release decision

Choose a monitored contact route independent of sign-in. Separate ordinary support from confidential security reports.

## Verification

From a logged-out error page, open help, submit a test request and verify delivery to the intended team.
