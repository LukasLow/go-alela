# Native app API authentication

Status: Partial

## Risk

An app can accidentally transmit a reusable credential through ordinary URLs or bind a request to an unintended browser session.

## Current behavior

Puls demonstrates an explicitly requested bearer response, strict bearer parsing, and separate browser login based on an HttpOnly cookie. The framework supplies no native credential vault or production login broker. [Puls login endpoints](../../examples/saas/server/http.go) · [Credential recognition](../../examples/saas/server/session.go)

## Release decision

Store app credentials through the platform’s secure storage. Attach them deliberately to the intended API requests, scope them to the application and reject credentials supplied through URLs.

## Verification

Compare browser and app sign-in responses. Try missing, duplicated, invalid and revoked credentials, then inspect client logs and diagnostic output for bearer values.
