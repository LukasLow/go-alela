# Canonical URLs and aliases

Status: Opt-in

A document shared through several hostnames or tracking URLs should identify one stable public URL.

## Current behavior

`canonical_url` must be an HTTPS origin for public entries. Document joins it with the path, ignoring request authority and query. Configured hostnames constrain the base when supplied. Duplicate suppression uses literal markup markers.

[pkg/completeness/site.go](../../pkg/completeness/site.go) · [pkg/completeness/site_test.go](../../pkg/completeness/site_test.go)

## Release decision

Choose the primary host and a policy for query-dependent content. Supply a custom head for alternate canonicals and test the resulting tags.

## Verification

Load the same article on two aliases with different tracking parameters. Count exactly one canonical tag, then verify its URL returns the intended page.
