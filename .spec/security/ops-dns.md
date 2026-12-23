# DNS ownership and abandoned domains

Status: External

A stale DNS record or released provider binding can redirect users to a service outside the team's control.

## Current behavior

Alela checks configured request authorities but does not manage public DNS records, domain registration or provider ownership.

[pkg/routes/dispatch.go](../../pkg/routes/dispatch.go) · [pkg/web/server.go](../../pkg/web/server.go)

## Release decision

Assign domain owners, monitor renewal, inventory aliases and remove DNS references before relinquishing hosted resources. Review wildcard records and sibling trust.

## Verification

Match each deployed alias to a current service owner and certificate. After a controlled retirement, confirm no alias remains pointed at an unclaimed resource.
