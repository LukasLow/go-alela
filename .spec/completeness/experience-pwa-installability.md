# Browser installation and standalone launch

Status: Partial

Someone who installs a site needs an application that launches into the intended view and navigates sensibly outside a browser tab.

## Current behavior

Alela can publish a linked manifest with standalone display. The framework does not coordinate browser install prompts, launch flows or lifecycle updates. See [manifest configuration and output](../../pkg/completeness/site.go).

## Release decision

Serve the production site over HTTPS. Check browser-specific install requirements, test account and deep-link behavior in standalone mode, and make any install guidance optional.

## Verification

Use a fresh profile in each target browser. Inspect install eligibility, install through the browser, close the tab, and launch the installed application from the operating system.
