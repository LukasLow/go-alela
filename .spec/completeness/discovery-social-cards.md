# Platform-specific sharing cards

Status: Open

Some sharing clients require platform-specific card fields or a different image composition.

## Current behavior

There is no dedicated card generator. The site author can write head elements in the layout.

[pkg/completeness/site.go](../../pkg/completeness/site.go)

## Release decision

Select supported sharing platforms. Maintain a single data source for card titles, summaries and images with explicit overrides where necessary.

## Verification

Preview an article, the home page and a private deep link. Check that card metadata does not disclose workspace names on protected URLs.
