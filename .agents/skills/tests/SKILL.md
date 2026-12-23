---
name: tests
description: Reproduce and fix go-alela regressions or add a project or HTTP contract to its Go test suite.
---

Read tests/README.md. Use a package test for an isolated function, testdata/routes for dispatch and testdata/apps for a compiled project. Copy the smallest applicable fixture and change one input. Only use a custom project test when a sequence of edits or CLI diagnostics matters.

Run the named case with `go test -count=1 -v ./tests -run '^TestProject$/^app-catalog$'` using the relevant name. Check that the intended assertion ran and failed for the expected reason. Preserve it while fixing the implementation. Run adjacent controls and then `go test -count=1 -race ./...`. Short mode omits compiled app cases.
