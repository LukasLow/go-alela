# llms.txt

Status: Partial

Some products want a short machine-readable guide to their primary documentation. The [llms.txt proposal](https://llmstxt.org/) is optional.

## Current behavior

A nonempty public map automatically produces a Markdown heading and sorted links at `/llms.txt`. Titles are HTML-escaped. Markdown delimiters and the site name need further care. There is no independent opt-out switch.

[pkg/completeness/site.go](../../pkg/completeness/site.go) · [pkg/routes/dispatch.go](../../pkg/routes/dispatch.go)

## Release decision

Decide whether to publish a curated guide. Use a static override for sections, summaries and selected links. Never list temporary signed URLs or internal notes.

## Verification

Inspect the actual Markdown for brackets, multiline names and parentheses. Compare every link against the allowed public set. Confirm a private site serves no generated listing.
