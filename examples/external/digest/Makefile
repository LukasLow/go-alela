.PHONY: wasm
wasm:
	mkdir -p .out
	GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o .out/digest.wasm .
	cat "$$(go env GOROOT)/lib/wasm/wasm_exec.js" loader.mjs > .out/digest.mjs
