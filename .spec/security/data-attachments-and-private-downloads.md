# Attachment quarantine and private downloads

Status: Open

## Risk

An uploaded attachment can execute with application authority or remain downloadable after a viewer loses permission.

## Current behavior

The upload package returns bounded bytes and a sanitized display filename. It supplies no quarantine, scanning, attachment storage or authenticated download service. [Upload type](../../pkg/security/upload.go)

## Release decision

Assign server-generated storage keys, isolate active content, enforce tenant and record access at download, and define release, expiry and deletion states.

## Verification

Attempt download before approval, after access revocation and from a second tenant. Verify upload bytes cannot be reached through a public static URL.
