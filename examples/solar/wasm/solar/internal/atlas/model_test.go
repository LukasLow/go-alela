package atlas

import (
	"math"
	"testing"
)

func TestProjection(t *testing.T) {
	p := Camera(.45, .44, 21.5, 1200, 600)
	x, y, distance := p.Project(Vector{})
	if math.Abs(x-600) > 1e-8 || math.Abs(y-300) > 1e-8 || math.Abs(distance-21.5) > 1e-8 {
		t.Fatalf("camera target projected to %v, %v, depth %v", x, y, distance)
	}
	for i := 1; i < len(OrbitBodies); i++ {
		r := OrbitBodies[i].Orbit
		pos := Orbit(r, float64(i), .55)
		if got := math.Sqrt(pos.dot(pos)); math.Abs(got-r) > 1e-9 {
			t.Fatalf("orbit radius %v, want %v", got, r)
		}
	}
	behind := Vector{p.Eye.X * 1.5, p.Eye.Y * 1.5, p.Eye.Z * 1.5}
	if _, _, d := p.Project(behind); d >= 0 {
		t.Fatal("camera projected a point behind it")
	}
}
