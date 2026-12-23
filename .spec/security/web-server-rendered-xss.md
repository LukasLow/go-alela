# Server-rendered cross-site scripting

Status: Default

Untrusted text in a rendered page can become executable markup and expose data available to that origin.

## Current behavior

Generated renderers HTML-escape text expressions and ordinary dynamic attributes. The compiler rejects several compound attribute contexts for which ordinary attribute escaping would be insufficient. [Template rendering](../../pkg/compiler/parse.go), [attribute compilation](../../pkg/compiler/attr.go)

## Release decision

Pass untrusted values as template data. Any handler that manually writes HTML or uses an independently implemented renderer must escape its own output.

## Verification

Verify with `go test ./pkg/compiler -run 'TestGeneratedRenderers|TestDiagnostics'`. Include a quoted string containing angle brackets and confirm it appears as text and creates no new DOM node.
