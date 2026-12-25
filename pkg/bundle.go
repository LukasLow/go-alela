// Package bundle keeps the generated server independent of the CLI installation.
package bundle

import "embed"

//go:embed LICENSE web/server.go internal/shutdown/*.go completeness/*.go security/*.go routes/*.go live/*.go session/*.go client/*.js
var Files embed.FS
