# Language alternates

Status: Open

Readers and search engines should be able to find equivalent localized content.

## Current behavior

Public entries contain a title and description. No locale grouping or alternate link builder exists.

[pkg/completeness/site.go](../../pkg/completeness/site.go)

## Release decision

Maintain translation groups and render reciprocal language links, including a fallback when appropriate. Keep each page canonical to its own localized version.

## Verification

For a translated pair, verify self-reference, reciprocal links, correct language codes and anonymous access. Remove an unavailable translation from the group.
