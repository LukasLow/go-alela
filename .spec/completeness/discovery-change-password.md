# Password manager discovery

Status: Opt-in

Users should reach the correct password-change workflow from a password manager.

## Current behavior

`change_password` enables a 302 from `/.well-known/change-password` to a validated local path. Configuration does not prove that the target exists or changes credentials.

[pkg/completeness/site.go](../../pkg/completeness/site.go)

## Release decision

Enable only for accounts with a real password workflow. Preserve the intended destination through reauthentication.

## Verification

Follow the redirect signed out and signed in. Verify the correct account flow and ensure an arbitrary nonexistent path does not imitate the same success response.
