# Headings and landmarks

Status: External

People who navigate by headings or landmarks need the page structure to reflect its purpose.

## Current behavior

Templates support native HTML sections and reusable layouts. The Solar detail view uses a page heading, navigation, supporting content and a telemetry section. See [the template compiler](../../pkg/compiler/README.md) and [the Solar detail template](../../examples/solar/routes/p/%5Bslug%5D/+page.alela).

## Release decision

Choose heading levels from the content hierarchy. Use native landmarks and label repeated navigation regions so users can distinguish them. The strict audit does not assess this structure.

## Verification

Use a screen reader's heading and landmark lists to reach the main content, page navigation and a named secondary section without tabbing through every control.
