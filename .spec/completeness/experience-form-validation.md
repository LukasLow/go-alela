# Validation and recoverable field errors

Status: Opt-in

An invalid submission should explain what needs correction and preserve entered information that is safe to redisplay.

## Current behavior

`security.Schema` supports typed validation. `FormState` carries field errors and safe redisplay values, and the example renders associated messages. See [typed forms](../../pkg/security/README.md) and [the runnable form](../../examples/web-security/server/lab.go).

## Release decision

Author clear field-level errors and a useful summary. Mark invalid fields, move focus appropriately, and avoid returning passwords or sensitive data in the response.

## Verification

Submit a form with two invalid fields and one valid value. Verify status 422, the preserved safe value, accessible descriptions and successful submission after correction.
