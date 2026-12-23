# Template and component trust boundary

Status: Default

A malicious template can run Go during rendering, or execute JavaScript in visitors' browsers.

## Current behavior

Templates are authored program input. The compiler preserves trusted inline scripts, accepts Go imports and render-time statements, and assigns the response nonce to trusted script and style elements. The build assembles the same sections from component folders. [Compiler trust contract](../../pkg/compiler/compiler.go), [folder assembly](../../pkg/build/components.go)

## Release decision

Restrict who can modify templates, script assets, and component folders. Store visitor-authored content as data and supply it through props.

## Verification

Verify that user-supplied values appear only as props or plain data in a representative page, and run `go test ./pkg/build -run TestFolderComponentRenders`.
