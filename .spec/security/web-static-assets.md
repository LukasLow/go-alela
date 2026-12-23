# Static asset path confinement

Status: Default

A traversal path or a symlink can expose files outside the intended asset root.

## Current behavior

The route handler validates path segments, rejects hidden paths, serves regular files without directory listings, and uses an embedded site filesystem in generated builds. Its disk fallback opens the site static directory through a rooted filesystem. [Asset handler](../../pkg/routes/assets.go), [embedded build](../../pkg/build/main.tmpl)

## Release decision

Treat everything placed in a public static tree as publishable. Keep private files and private download rules outside these public namespaces.

## Verification

Verify with `go test ./pkg/routes -run TestStaticAssets`. Confirm that traversal, a hidden file, a directory URL, and a symlink that leaves the static root cannot expose data.
