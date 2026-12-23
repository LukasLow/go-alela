package main

import "math"

const eyeHeight = 1.62
const reach = 6.5

type body struct {
	feet     vector
	vy       float64
	grounded bool
}

func collides(w *world, feet vector) bool {
	low := feet.offset(vector{-0.28, .001, -.28}, 1).cell()
	high := feet.offset(vector{.28, 1.78, .28}, 1).cell()
	for y := low.y; y <= high.y; y++ {
		for z := low.z; z <= high.z; z++ {
			for x := low.x; x <= high.x; x++ {
				if w.get(point{x, y, z}) != air {
					return true
				}
			}
		}
	}
	return false
}

func (b *body) step(w *world, direction vector, jump bool, dt float64) bool {
	old := b.feet
	for axis := range 2 {
		pos := b.feet
		if axis == 0 {
			pos.x = max(-15.55, min(15.55, pos.x+direction.x*dt*5.2))
		}
		if axis == 1 {
			pos.z = max(-15.55, min(15.55, pos.z+direction.z*dt*5.2))
		}
		if !collides(w, pos) {
			b.feet = pos
		}
	}
	if jump && b.grounded {
		b.vy = 6.9
		b.grounded = false
	}
	b.vy = max(-18, b.vy-dt*18.5)
	pos := b.feet
	pos.y += b.vy * dt
	if !collides(w, pos) {
		b.feet = pos
		b.grounded = false
	} else {
		if b.vy < 0 {
			b.feet.y = math.Floor(b.feet.y + .001)
			b.grounded = true
		}
		b.vy = 0
	}
	if b.feet.y < .95 {
		b.feet.y = 2
		b.vy = 0
		b.grounded = true
	}
	return old != b.feet
}
