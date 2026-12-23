# Injection at template, query and command sinks

Status: Partial

## Risk

Untrusted data can become executable markup, query syntax, a command argument or a storage path when passed through the wrong boundary.

## Current behavior

Generated templates escape expressions and handle URL attributes separately. Uploads represent filenames as display data. Application-written query, execution and filesystem code still controls its own sinks. [Compiler contract](../../pkg/compiler/README.md) · [Upload handling](../../pkg/security/upload.go)

## Release decision

Keep data as parameters in queries and structured arguments when invoking reviewed executables. Use fixed storage roots and server-generated object names, and reserve raw templates for trusted code.

## Verification

Pass distinctive strings containing markup, query punctuation, argument separators and alternate path syntax through each relevant feature. Check the stored value and any observable side effects.
