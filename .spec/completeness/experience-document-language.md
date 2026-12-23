# Document language and title

Status: Opt-in

Readers need a useful page title and a declared language so browser tabs, history and assistive technology describe the document correctly.

## Current behavior

Alela renders authored `<html lang>` and `<title>` markup. The strict audit checks for nonempty values across each route and its layouts. See [the audit rules](../../pkg/audit/audit.go) and [the Notes layout](../../examples/sites/sites/notes/routes/+layout.alela).

## Release decision

Set a meaningful, route-specific title and the actual document language. Add `lang` to short passages in a different language when it affects pronunciation.

## Verification

Run `alela check --strict`. Open two routes and compare their tab titles. Inspect the document language and listen to a passage with a screen reader.
