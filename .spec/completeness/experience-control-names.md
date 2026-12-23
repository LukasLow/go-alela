# Control names, roles and states

Status: Opt-in

A user should be able to identify a control and understand its current state before activating it.

## Current behavior

The live runtime can update `aria-*` attributes alongside visibility. The disclosure example uses a native button and synchronizes `aria-expanded` with `hidden`. See [the live runtime](../../pkg/client/live.js) and [the disclosure markup](../../examples/ui-kit/components/disclosure.alela/view.html).

## Release decision

Supply accessible names for icon-only controls, expose toggle and selection states, and preserve native button or link semantics. Dynamic ARIA values must describe the actual behavior.

## Verification

Inspect the accessibility tree for accessible names and roles. Operate the disclosure by keyboard and verify that the expanded state changes with the visible content.
