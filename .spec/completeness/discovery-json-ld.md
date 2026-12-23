# Structured data with JSON-LD

Status: Partial

Machine-readable descriptions should match the visible page and remain valid JSON.

## Current behavior

The `json_ld` switch emits a nonce-bearing WebPage object with name and URL using encoding/json. Richer schemas and schema validation are absent.

[pkg/completeness/site.go](../../pkg/completeness/site.go) · [pkg/security/profile.go](../../pkg/security/profile.go)

## Release decision

Choose additional types only when the corresponding content is visible. Serialize with a JSON encoder and preserve the CSP nonce.

## Verification

Parse each application/ld+json element, compare name and canonical URL and test titles containing script delimiters.
