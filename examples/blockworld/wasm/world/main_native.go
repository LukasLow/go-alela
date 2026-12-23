//go:build !js || !wasm

package main

import (
	"image"
	"image/png"
	"log"
	"os"
)

func main() {
	frame := image.NewRGBA(image.Rect(0, 0, 256, 144))
	view := startingCamera()
	view.draw(generate(), frame.Pix, frame.Bounds().Dx(), frame.Bounds().Dy(), point{}, false)
	if err := png.Encode(os.Stdout, frame); err != nil {
		log.Fatal(err)
	}
}
