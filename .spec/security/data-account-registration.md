# Account registration and address verification

Status: Open

## Risk

Unverified registration can reserve another person’s address or create an account with membership the registrant never earned.

## Current behavior

Typed forms can validate address syntax and signed claims can represent expiring state. Account provisioning and address-ownership verification are application features. [Form rules](../../pkg/security/forms.go) · [Signed claims](../../pkg/security/signed.go)

## Release decision

Use transactional uniqueness for account identifiers. Prove control of the destination before granting ownership and explicitly define how signup relates to tenant membership.

## Verification

Submit simultaneous registrations for the same normalized identifier, present an expired proof, and present a proof issued for a different address. Assert only the intended verified identity can become active.
