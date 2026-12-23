# Start a Go application

Run these commands from a checkout of go-alela with Go 1.27.4 or newer.

    go build -o .bin/alela ./cmd/alela
    .bin/alela init /tmp/catalog
    .bin/alela dev -addr 127.0.0.1:8080 /tmp/catalog

Choose an empty directory. Set ALELA_SOURCE to an absolute path to select a checkout explicitly. Without an available checkout, init uses a copy of the bundled runtime under alela/runtime. Check the local replace in go.mod after moving the checkout.

Edit main.go for server setup and alela/routes/www/+page.alela for the homepage. Run alela bundle DIR after editing route declarations or templates. Commit alela/bundle.go and alela/zz_output together if using plain go build. Never edit generated Go by hand.

Use alela routes DIR to inspect dispatch and alela build DIR to produce .alela/server. Flags precede DIR. The original alela new layout uses routes/ and server/ directly. Keep each project's existing layout.
