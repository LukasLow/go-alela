# Private values in validation and error output

Status: Partial

## Risk

Error responses, invalid form redisplay and diagnostic records can expose secrets or data from another customer.

## Current behavior

Form state excludes fields marked secret and file data from the redisplay map. The error helper converts unknown errors into a generic response. [Form state](../../pkg/security/forms.go) · [Public errors](../../pkg/security/profile.go)

## Release decision

Classify fields before binding them. Redact serialized payloads and application logs, use safe incident identifiers and give support staff appropriately scoped access.

## Verification

Seed distinct markers in a credential field, upload, internal error and unrelated tenant record. Trigger validation errors and unexpected failures, then inspect HTML, JSON and logs for the markers.
