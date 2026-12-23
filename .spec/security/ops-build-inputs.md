# Build input boundaries and symbolic links

Status: Partial

Following unexpected links can package unrelated local files into a server or public assets.

## Current behavior

The directory walker rejects symlinks in ordinary inputs, and component files must be regular files. Separate reads, module replacements and toolchain access have their own rules. This is not a filesystem sandbox.

[pkg/build/generate.go](../../pkg/build/generate.go) · [pkg/build/components.go](../../pkg/build/components.go) · [pkg/build/module.go](../../pkg/build/module.go)

## Release decision

Define permitted source roots. Review replacements, embedded assets and explicit entry files. Keep secrets outside source trees, including non-hidden subdirectories.

## Verification

Run the folder component symlink tests and inspect a generated tree with a controlled static fixture. Confirm only approved public files are served.
