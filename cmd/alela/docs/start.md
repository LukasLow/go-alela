# Start a Go application

Run these commands from a checkout of go-alela with Go 1.27.4 or newer.

    go build -trimpath -o .bin/alela ./cmd/alela
    .bin/alela init /tmp/catalog
    .bin/alela dev -addr 127.0.0.1:8080 /tmp/catalog

The checkout and new applications require Go 1.27.4. The bundled runtime module retains its Go 1.25 directive for existing consumers.

Choose an empty directory. Set ALELA_SOURCE to an absolute path to select a checkout explicitly. Without an available checkout, init uses a copy of the bundled runtime under alela/runtime. Check the local replace in go.mod after moving the checkout.

Edit main.go for server setup and alela/routes/www/+page.alela for the homepage. Run alela bundle DIR after editing route declarations or templates. Commit alela/bundle.go and alela/zz_output together if using plain go build. Never edit generated Go by hand.

Use alela routes DIR to inspect dispatch and alela build DIR to produce .alela/server. Flags precede DIR. The original alela new layout uses routes/ and server/ directly. Keep each project's existing layout.

## Several hosts

Use `alela init --multi-host team` to create www.localhost, app.localhost and api.localhost. Run `alela dev team` to share one listener. Open http://www.localhost:8080/ and http://app.localhost:8080/. The API host serves /v1/status. To test multiple listeners, build once with `alela build team` and start each command in its own terminal.

    ALELA_SITE=www team/.alela/server -addr 127.0.0.1:8081
    ALELA_SITE=app team/.alela/server -addr 127.0.0.1:8082
    ALELA_SITE=api team/.alela/server -addr 127.0.0.1:8083

Each process rejects other hosts with 421 and owns separate in-memory state. The starter defines ALELA_SITE in main.go. Update its host allowlist alongside the site JSON files when changing domains. Run `alela docs release` for upgrade, locking and deployment details.
