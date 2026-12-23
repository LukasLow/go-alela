# File upload acceptance limits

Status: Opt-in

## Risk

Large or mislabeled uploads can consume memory and deliver unexpected file types to a decoder.

## Current behavior

Multipart forms support total, file, field and count limits. File rules require an allowlist and compare sniffed content with claimed media types. Filename handling produces a display name. [Multipart parser](../../pkg/security/forms.go) · [Upload type checks](../../pkg/security/upload.go)

## Release decision

Choose endpoint-specific limits and validate actual file structure, dimensions and expansion before transformation. Treat displayed names and client-supplied media metadata as input.

## Verification

Send excessive files and fields, a file with mismatched media, a misleading extension, a truncated multipart boundary and a traversal-shaped filename. Verify bounded error responses and storage behavior.
