package galaxy

import (
	"bytes"
	"testing"
)

func TestGalaxyFrame(t *testing.T) {
	g := New(16000, 4)
	if len(g.stars) != 16000 || len(g.background) != 1400 || len(g.nebulae) != 340 {
		t.Fatal("galaxy omitted an authored layer")
	}
	cam := Camera{Yaw: .45, Pitch: .62, Zoom: 1}
	const w, h = 480, 280
	g.Resize(w, h)
	g.Render(cam, 0)
	still := append([]byte(nil), g.Pixels...)
	if len(still) != w*h*4 || still[3] != 255 {
		t.Fatal("invalid framebuffer")
	}
	core := (h*52/100*w + w/2) * 4
	if still[core] < 180 || still[core+1] < 150 {
		t.Fatalf("core did not bloom: %v", still[core:core+4])
	}
	g.Render(cam, 0)
	if !bytes.Equal(still, g.Pixels) {
		t.Fatal("identical inputs produced different frames")
	}
	cam.Yaw += .5
	g.Render(cam, 0)
	if bytes.Equal(still, g.Pixels) {
		t.Fatal("rotation left the projected galaxy unchanged")
	}
	if allocs := testing.AllocsPerRun(5, func() { g.Render(cam, 1) }); allocs != 0 {
		t.Fatalf("render allocated %.1f times per frame", allocs)
	}
	g.Resize(220, 140)
	g.Render(cam, 1)
	if len(g.Pixels) != 220*140*4 {
		t.Fatal("resizing retained the old framebuffer length")
	}
}

func TestRegionNavigation(t *testing.T) {
	var state Inspector
	if state.Distance() != "26670 Lichtjahre" {
		t.Fatal(state.Distance())
	}
	state.Parsecs = true
	if state.Distance() != "8177 Parsec" {
		t.Fatal(state.Distance())
	}
	state.Step(-1)
	if state.Index != 4 || state.Distance() != "136 Parsec" {
		t.Fatalf("backward wrap: %+v, %s", state, state.Distance())
	}
	state.Step(2)
	if state.Index != 1 || state.Distance() != "0 (Sonnensystem)" {
		t.Fatalf("solar region: %+v, %s", state, state.Distance())
	}
}
