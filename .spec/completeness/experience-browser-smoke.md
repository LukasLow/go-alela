# Browser smoke checks

Status: Partial

A release needs a short pass that catches failures visible to people using the actual website.

## Current behavior

`alela check` compiles the site, and strict mode adds source-level release checks. Example READMEs describe manual journeys. The command does not launch a browser or exercise runtime-generated behavior. See [CLI checks](../../cmd/alela/main.go), [strict audit coverage](../../pkg/audit/README.md) and [the Solar walkthrough](../../examples/solar/README.md).

## Release decision

Choose representative routes, browsers and devices. Include one successful and one recoverable failure path, keyboard use, responsive reflow and a check of client errors.

## Verification

Build and run the release locally. Open the home page and one deep link on desktop and a phone, complete the core form or interaction by keyboard, exercise the failure path, and inspect browser errors and failed requests.
