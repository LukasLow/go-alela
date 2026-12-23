//go:build js && wasm

// Command digest demonstrates Go's SHA-256 implementation in a browser module.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"syscall/js"
)

func main() {
	digest := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return nil
		}
		hash := sha256.Sum256([]byte(args[0].String()))
		return hex.EncodeToString(hash[:])
	})
	js.Global().Set("alelaDigestSHA256", digest)
	select {}
}
