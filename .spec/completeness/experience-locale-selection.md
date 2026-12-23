# Locale selection and language URLs

Status: External

A reader needs a direct way to choose a language and reopen a link in the same language.

## Current behavior

File routes support locale path segments and host-based site separation. Route handlers can read request data and path values. See [route configuration](../../pkg/routes/README.md) and [the route loader](../../pkg/live/page.go).

## Release decision

Define stable locale URLs, validate the locale path, and honor explicit language choice. Add negotiation or persistence only where useful. Keep direct URLs usable without a stored preference.

## Verification

Open a deep link with a fresh browser profile, change language, and reload. Test an unsupported locale and verify the intended fallback or 404 behavior.
