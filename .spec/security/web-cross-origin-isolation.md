# Cross-origin opener and resource policies

Status: Default

A page opened by or embedded in another origin can expose relationships across browsing contexts or allow cross-origin resource inclusion.

## Current behavior

The profile sets Cross-Origin-Opener-Policy and Cross-Origin-Resource-Policy to `same-origin`. The deployment controls Cross-Origin-Embedder-Policy. [Response policies](../../pkg/security/profile.go)

## Release decision

Review pop-up, federated login, and embedding flows for compatibility. Applications that require browser cross-origin isolation must configure and verify the full policy combination.

## Verification

Verify the two headers on a generated response and use a separate origin to exercise the intended pop-up or resource-loading flow. Check `crossOriginIsolated` separately if the application requires it.
