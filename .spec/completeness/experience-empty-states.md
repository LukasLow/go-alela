# Empty collections and no search results

Status: Opt-in

An empty view should explain whether there is no data, no match for the current filter, or data has yet to load.

## Current behavior

Templates support server-side conditionals and collection loops. Puls toggles a no-match message as filters change. See [template control flow](../../pkg/compiler/README.md) and [Puls list rendering](../../examples/saas/static/puls.js).

## Release decision

Distinguish a first-use empty collection from a filtered result and a failed fetch. Offer a relevant next action such as adding an item or clearing filters.

## Verification

Test a new empty workspace, a populated workspace with a filter that matches nothing and an unavailable data source. Verify distinct explanations and next actions.
