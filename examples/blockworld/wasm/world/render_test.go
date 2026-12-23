package main

import (
	"bytes"
	"fmt"
	"testing"
)

func BenchmarkRender(b *testing.B) {
	terrain := generate()
	view := startingCamera()
	for _, width := range []int{256, 176, 128, 96} {
		height := width * 9 / 16
		b.Run(fmt.Sprintf("%dx%d", width, height), func(b *testing.B) {
			pixels := make([]byte, width*height*4)
			for b.Loop() {
				view.draw(terrain, pixels, width, height, point{}, false)
			}
		})
	}
}

func TestFrameBudgetAdaptsToRenderTime(t *testing.T) {
	budget := frameBudget{pixels: initialPixelBudget}
	budget.observe(180)
	reduced := budget.pixels
	if reduced >= initialPixelBudget {
		t.Fatal("slow frames must reduce the pixel budget")
	}
	for range 9 {
		budget.observe(8)
	}
	if budget.pixels != reduced {
		t.Fatal("brief fast streak must leave the pixel budget stable")
	}
	budget.observe(8)
	if budget.pixels <= reduced {
		t.Fatal("sustained fast frames must restore resolution")
	}
	for range 20 {
		budget.observe(100)
	}
	if budget.pixels != minimumPixelBudget {
		t.Fatalf("budget went past its minimum: %d", budget.pixels)
	}
}

func TestRenderRowsMatchFullFrame(t *testing.T) {
	terrain, view := generate(), startingCamera()
	const width, height = 80, 46
	full := make([]byte, width*height*4)
	stripes := make([]byte, len(full))
	view.draw(terrain, full, width, height, point{}, false)
	for first := 0; first < height; first += 5 {
		view.drawRows(terrain, stripes, nil, width, height, first, min(first+5, height), point{}, false)
	}
	if !bytes.Equal(full, stripes) {
		t.Fatal("progressive frame differs from full render")
	}
}

func TestAvatarOccludedByTerrain(t *testing.T) {
	view := startingCamera()
	const width, height = 120, 72
	terrain := generate()
	pixels := make([]byte, width*height*4)
	depth := make([]float32, width*height)
	terrain.avatars = []avatar{{ID: 2, X: .5, Y: 2, Z: 1.5}}
	view.drawRows(terrain, pixels, depth, width, height, 0, height, point{}, false)
	base := bytes.Clone(pixels)
	view.drawAvatars(terrain, pixels, depth, width, height)
	if bytes.Equal(pixels, base) {
		t.Fatal("remote player was not drawn")
	}
	for x := -1; x <= 1; x++ {
		for y := 2; y <= 5; y++ {
			terrain.set(point{x, y, 3}, stone)
		}
	}
	view.drawRows(terrain, pixels, depth, width, height, 0, height, point{}, false)
	base = bytes.Clone(pixels)
	view.drawAvatars(terrain, pixels, depth, width, height)
	if !bytes.Equal(pixels, base) {
		t.Fatal("remote player drew through terrain")
	}
}
