# Federated sign-in

Status: External

## Risk

An unbound sign-in callback can attach the wrong provider account to a local session.

## Current behavior

The signed-claim helper can carry purpose-bound state. It supplies no provider discovery, authorization code exchange, identity-token validation or account linking. [Claims guide](../../pkg/security/CLAIMS.md)

## Release decision

Use a maintained provider client. Bind the callback to the initiating browser and provider, validate the issuer and identity through the provider library and require explicit authorization for linking accounts.

## Verification

Replay a consumed callback, swap callback state between two browsers, and sign in with provider identities that share an email address. Only the pre-authorized local account should be established.
