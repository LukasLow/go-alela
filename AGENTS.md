# Working on go-alela

Run commands from the directory containing go.mod for github.com/LukasLow/go-alela. The framework uses the Go standard library. Ask before adding third-party dependencies. Keep framework assets independent of the Bun comparison fixture.

* [Alela](.agents/skills/alela/SKILL.md) leads to the offline manual. Edit pages in cmd/alela/docs and run make build to refresh .bin/alela.
* [Tests](.agents/skills/tests/SKILL.md) covers contract fixtures and regression work. The original review is in .todo/. Reproduce the selected case before changing code. Preserve unrelated work and report remaining failures.
* [Benchmarks](.agents/skills/benchmarks/SKILL.md) covers local allocation checks and paired container runs. Never remove security checks to improve numbers.

Keep application source separate from generated output. Change templates or generators and verify their generated handlers. Use gofmt and go vet ./... before handoff. Run make test for release validation. It includes the race detector, tagged SaaS tests and WASM vet. Run later checks separately if an earlier step fails.
