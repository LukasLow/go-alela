# Browser chrome and theme color

Status: Open

System UI and app launch backgrounds should remain readable across color schemes.

## Current behavior

An authored theme-color tag works. Blockworld uses one. The generated manifest does not declare theme_color or background_color.

[pkg/completeness/site.go](../../pkg/completeness/site.go) · [examples/blockworld/routes/+page.alela](../../examples/blockworld/routes/+page.alela)

## Release decision

Align browser and install colors. Specify deliberate dark-mode behavior and test the transition into loaded content.

## Verification

Open in light and dark modes, reload with throttling and launch from a saved shortcut. Check the status bar and splash background.
