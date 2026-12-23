# Manifest icon variants

Status: Partial

Installed products need icons that survive scaling, masking and platform-specific cropping.

## Current behavior

The generated manifest can include one configured source with `sizes: any`. The code does not inspect its format or generate sizes, maskable or monochrome variants.

[pkg/completeness/site.go](../../pkg/completeness/site.go) · [pkg/routes/assets.go](../../pkg/routes/assets.go)

## Release decision

For a production install surface supply a reviewed manifest with real asset sizes and purposes. Keep critical artwork inside the safe area.

## Verification

Fetch every manifest icon, compare decoded dimensions against declarations and preview launcher masks on target devices. Check the fallback when the primary format is unsupported.
