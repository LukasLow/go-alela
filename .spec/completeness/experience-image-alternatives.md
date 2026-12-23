# Text alternatives for images

Status: Opt-in

People who cannot see an image need its purpose and important information in text.

## Current behavior

The strict audit checks authored images for an alternative or an explicit decorative marker. Templates support empty `alt` and escaped expressions for alternatives. See [the audit rules](../../pkg/audit/README.md) and [the Werkraum template](../../examples/werkraum/routes/+page.alela).

## Release decision

Write an alternative that fits the surrounding content. Mark decorative images with `alt=""`. Give complex illustrations an adjacent explanation and provide names for image-only controls.

## Verification

Run `alela check --strict`, then disable images and inspect the accessibility tree. Confirm that important information remains available and decorative images do not add redundant announcements.
