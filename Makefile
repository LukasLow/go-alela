.PHONY: build test examples editor
build:
	go build -trimpath -o .bin/alela ./cmd/alela

test:
	go vet ./...
	go test -race ./...
	go test -race -tags alela ./examples/saas/server
	GOOS=js GOARCH=wasm go vet ./examples/cosmos/wasm/cosmos ./examples/solar/wasm/solar ./examples/blockworld/wasm/world

examples: build
	@set -e; for site in sites solar blockworld werkraum cosmos web-security ui-kit saas; do .bin/alela build examples/$$site; done

editor:
	go run ./cmd/vsix
	code --install-extension "$(CURDIR)/alela-go.vsix" --force
