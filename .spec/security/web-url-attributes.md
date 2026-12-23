# URL attributes and executable schemes

Status: Default

A value safely escaped for HTML can still execute in a navigation context if the browser interprets it as a script URL.

## Current behavior

The compiler filters dynamic values in recognized URL attributes and substitutes `#ZgotmplZ` for disallowed schemes. Web-mode script attributes must be static. Relative URLs and the supported HTTP, HTTPS, mail, and telephone schemes remain available. [URL handling](../../pkg/compiler/attr.go)

## Release decision

Validate destination hosts separately when links or resource URLs must stay within a trusted domain. Literal template markup remains trusted code.

## Verification

Verify by compiling a link with a dynamic `javascript:` value and inspecting the rendered href. Repeat with a relative link that must remain usable. [Compiler tests](../../pkg/compiler/compiler_test.go)
