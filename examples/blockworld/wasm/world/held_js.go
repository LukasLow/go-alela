package main

import "syscall/js"

func (e *explorer) drawHeldBlock() {
	canvas := e.doc.Call("getElementById", "held-block")
	context := canvas.Call("getContext", "2d")
	context.Call("clearRect", 0, 0, 72, 72)
	context.Set("imageSmoothingEnabled", false)
	tile := e.doc.Call("createElement", "canvas")
	tile.Set("width", 16)
	tile.Set("height", 16)
	tileContext := tile.Call("getContext", "2d")
	pixels := make([]byte, 16*16*4)
	faces := []struct {
		side   int
		affine [6]float64
		shade  float64
	}{
		{1, [6]float64{1.7, -.85, 1.7, .85, 7, 26}, 1},
		{0, [6]float64{1.7, -.85, 0, 1.7, 34, 40}, .78},
		{0, [6]float64{1.7, .85, 0, 1.7, 7, 26}, .63},
	}
	for _, face := range faces {
		image := tileContext.Call("createImageData", 16, 16)
		for index, color := range textures[e.world.biome][e.material][face.side+1] {
			offset := index * 4
			pixels[offset] = uint8(min(255, color.r*face.shade))
			pixels[offset+1] = uint8(min(255, color.g*face.shade))
			pixels[offset+2] = uint8(min(255, color.b*face.shade))
			pixels[offset+3] = 255
		}
		js.CopyBytesToJS(image.Get("data"), pixels)
		tileContext.Call("putImageData", image, 0, 0)
		m := face.affine
		context.Call("setTransform", m[0], m[1], m[2], m[3], m[4], m[5])
		context.Call("drawImage", tile, 0, 0)
	}
	context.Call("resetTransform")
}
