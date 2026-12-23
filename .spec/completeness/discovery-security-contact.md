# security.txt

Status: Opt-in

Researchers need a working private reporting channel with a maintained lifetime.

## Current behavior

A configured `security_contact` plus RFC 3339 `security_expires` emits Contact and Expires at `/.well-known/security.txt`. Parsing the timestamp does not ensure freshness.

[pkg/completeness/site.go](../../pkg/completeness/site.go) · [pkg/completeness/site_test.go](../../pkg/completeness/site_test.go)

## Release decision

Name an owner, test delivery and schedule renewal before expiry. Add optional policy or encryption fields through a deliberate override if needed. See [RFC 9116](https://www.rfc-editor.org/rfc/rfc9116.html).

## Verification

GET the HTTPS URL per origin, parse both fields, verify future expiry and confirm the receiving team can respond.
