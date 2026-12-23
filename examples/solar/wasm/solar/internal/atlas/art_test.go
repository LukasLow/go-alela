package atlas

import (
	"bytes"
	"testing"
)

func TestPlanetRasters(t *testing.T) {
	center := (SpriteSize/2*SpriteSize + SpriteSize/2) * 4
	lightSide := (SpriteSize/2*SpriteSize + SpriteSize/4) * 4
	darkSide := (SpriteSize/2*SpriteSize + SpriteSize*3/4) * 4
	var last []byte
	for index, b := range OrbitBodies {
		pixels := PlanetPixels(index)
		if len(pixels) != SpriteSize*SpriteSize*4 || pixels[3] != 0 || pixels[center+3] != 255 {
			t.Fatalf("%s has unexpected sprite geometry", b.Slug)
		}
		if bytes.Equal(pixels, last) {
			t.Fatalf("%s and preceding planet have identical sprites", b.Slug)
		}
		if index > 0 {
			sum := func(offset int) int {
				return int(pixels[offset]) + int(pixels[offset+1]) + int(pixels[offset+2])
			}
			if sum(lightSide) <= sum(darkSide) {
				t.Fatalf("%s has a brighter shadow side", b.Slug)
			}
		}
		last = pixels
	}
}

func TestSkyRasterDeterministic(t *testing.T) {
	const width, height = 60, 32
	first := SkyPixels(width, height)
	if len(first) != width*height*4 || !bytes.Equal(first, SkyPixels(width, height)) {
		t.Fatal("sky must yield a repeatable, full-size raster")
	}
	tones := map[byte]bool{}
	for i := 0; i < len(first); i += 4 {
		if first[i+3] != 255 {
			t.Fatal("sky must be opaque")
		}
		tones[first[i+2]] = true
	}
	if len(tones) < 10 {
		t.Fatalf("sky has only %d distinct blue levels", len(tones))
	}
}

func TestGlobeRotatesTexture(t *testing.T) {
	globe := NewGlobe(3)
	first := make([]byte, SpriteSize*SpriteSize*4)
	second := make([]byte, len(first))
	globe.Render(first, 3, 0, .34)
	globe.Render(second, 3, .7, .34)
	center := (SpriteSize/2*SpriteSize + SpriteSize/2) * 4
	if first[3] != 0 || first[center+3] != 255 || bytes.Equal(first, second) {
		t.Fatal("globe mask or rotation failed")
	}
}
