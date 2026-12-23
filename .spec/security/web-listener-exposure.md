# Network listener binding and reachability

Status: Default

A development listener exposed to external networks can make unreviewed content or local actions reachable.

## Current behavior

The generated convenience server uses loopback by default. The site entry point, `ALELA_ADDR`, and the `-addr` flag can choose a different bind address. It uses standard-library HTTP serving. [Server startup](../../pkg/web/server.go)

## Release decision

Review the effective listening address in containers and production. Put public exposure, private management routes, and access controls behind explicitly configured network rules.

## Verification

Verify reachability from the intended client network and rejection from a restricted network. Inspect the active socket address after all environment and flag overrides.
