# Form labels and autofill

Status: Opt-in

People need to know what each field asks for and benefit from their browser's input assistance.

## Current behavior

Alela accepts ordinary labels, descriptions, types and autofill attributes. The security example shows visible labels and `aria-describedby` for instructions and errors. See [the form markup](../../examples/web-security/server/lab.go) and [template attributes](../../pkg/compiler/README.md).

## Release decision

Associate labels with controls, choose suitable `type`, `inputmode` and `autocomplete` values, and group related inputs. Present persistent instructions separately from placeholder hints.

## Verification

Use a screen reader to read the name and description of each field. Tap the fields on a phone and verify the keyboard layout and expected autofill behavior.
