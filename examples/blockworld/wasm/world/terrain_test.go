package main

import "testing"

func TestBaseTerrainAndBounds(t *testing.T) {
	w := generate()
	for x := -worldHalf; x < worldHalf; x++ {
		for z := -worldHalf; z < worldHalf; z++ {
			if w.get(point{x, 0, z}) != bedrock || w.get(point{x, 1, z}) != grass || w.get(point{x, 2, z}) != air {
				t.Fatalf("unexpected block layers at %d,%d", x, z)
			}
		}
	}
	if w.set(point{-worldHalf - 1, 0, 0}, wood) || w.get(point{worldHalf, 0, 0}) != air {
		t.Fatal("out-of-bounds terrain was accepted")
	}
}

func TestTrace(t *testing.T) {
	w := new(world)
	w.set(point{5, 2, 1}, stone)
	origin := vector{1.5, 2.5, 1.5}
	direction := vector{x: 1}
	hit, ok := trace(w, origin, direction, 4)
	if !ok || hit != (rayHit{point{5, 2, 1}, point{4, 2, 1}, stone, 3.5, point{x: -1}}) {
		t.Fatalf("solid hit = %+v, %v", hit, ok)
	}
	if _, ok := trace(w, origin, direction, 3); ok {
		t.Fatal("trace hit a block beyond its reach")
	}
	if hit, ok := trace(w, vector{5.5, 2.5, 4.5}, vector{z: -1}, 5); !ok || hit.face.z != 1 {
		t.Fatalf("negative axis ray = %+v, %v", hit, ok)
	}
}

func TestJumpGravityAndWallCollision(t *testing.T) {
	w := generate()
	b := body{feet: vector{.5, 2, .5}, grounded: true}
	for y := 2; y <= 4; y++ {
		w.set(point{1, y, 0}, stone)
	}
	b.step(w, vector{x: 1}, true, .05)
	if b.grounded || b.feet.y <= 2 {
		t.Fatalf("did not jump: %+v", b)
	}
	for range 50 {
		b.step(w, vector{x: 1}, false, .02)
	}
	if b.feet.x >= .73 || !b.grounded || b.feet.y != 2 {
		t.Fatalf("failed wall collision or landing: %+v", b)
	}
}
