package main

import "math"

type avatar struct {
	ID                  int
	Walk                float64 `json:"-"`
	X, Y, Z, Yaw, Pitch float64
}

var shirts = [...]rgb{{58, 168, 255}, {246, 92, 114}, {82, 218, 134}, {252, 194, 62}, {188, 118, 252}, {62, 220, 224}, {255, 138, 68}, {242, 118, 206}}

type meshPoint struct{ x, y, z float64 }

func dot(a, b vector) float64 { return a.x*b.x + a.y*b.y + a.z*b.z }

func (c camera) drawAvatars(w *world, pixels []byte, depth []float32, width, height int) {
	forward := c.forward()
	right := vector{math.Cos(c.yaw), 0, math.Sin(c.yaw)}
	up := vector{-math.Sin(c.yaw) * math.Sin(c.pitch), math.Cos(c.pitch), math.Cos(c.yaw) * math.Sin(c.pitch)}
	focal := float64(height) / 1.16
	project := func(p vector) meshPoint {
		delta := vector{p.x - c.position.x, p.y - c.position.y, p.z - c.position.z}
		z := dot(delta, forward)
		if z <= .05 {
			return meshPoint{z: z}
		}
		return meshPoint{float64(width)*.5 + dot(delta, right)*focal/z, float64(height)*.5 - dot(delta, up)*focal/z, z}
	}
	for _, p := range w.avatars {
		shirt := shirts[(p.ID-1)%len(shirts)]
		pants, skin, hair := rgb{52, 74, 138}, rgb{242, 204, 174}, rgb{78, 52, 36}
		cs, sn := math.Cos(p.Yaw), math.Sin(p.Yaw)
		worldPoint := func(x, y, z float64) vector { return vector{p.X + x*cs - z*sn, p.Y + y, p.Z + x*sn + z*cs} }
		draw := func(x, y, z, sx, sy, sz float64, color rgb) {
			var points [8]meshPoint
			for i := range points {
				xx, yy, zz := x-sx, y-sy, z-sz
				if i&1 != 0 {
					xx += 2 * sx
				}
				if i&2 != 0 {
					yy += 2 * sy
				}
				if i&4 != 0 {
					zz += 2 * sz
				}
				points[i] = project(worldPoint(xx, yy, zz))
				if points[i].z <= .05 {
					return
				}
			}
			faces := [...]struct {
				corners [4]int
				shade   float64
			}{
				{[4]int{0, 1, 3, 2}, 1}, {[4]int{4, 5, 7, 6}, .88}, {[4]int{0, 2, 6, 4}, .76},
				{[4]int{1, 3, 7, 5}, .8}, {[4]int{2, 3, 7, 6}, 1.08}, {[4]int{0, 1, 5, 4}, .62},
			}
			for _, face := range faces {
				a, b, c, d := points[face.corners[0]], points[face.corners[1]], points[face.corners[2]], points[face.corners[3]]
				col := color.mix(rgb{}, 1-face.shade)
				drawTriangle(pixels, depth, width, height, a, b, c, col)
				drawTriangle(pixels, depth, width, height, a, c, d, col)
			}
		}
		swing := math.Sin(p.Walk) * .14
		draw(-.12, .34, swing, .1, .34, .11, pants)
		draw(.12, .34, -swing, .1, .34, .11, pants)
		draw(0, .98, 0, .22, .32, .13, shirt)
		draw(-.31, .99, -swing, .08, .28, .09, shirt)
		draw(.31, .99, swing, .08, .28, .09, shirt)
		draw(-.31, .69, -swing, .08, .09, .09, skin)
		draw(.31, .69, swing, .08, .09, .09, skin)
		draw(0, 1.52, 0, .22, .2, .22, skin)
		draw(0, 1.71, 0, .23, .06, .23, hair)
		draw(-.09, 1.57, -.224, .025, .026, .008, rgb{28, 34, 48})
		draw(.09, 1.57, -.224, .025, .026, .008, rgb{28, 34, 48})
		beacon := project(worldPoint(0, 2.05, 0))
		if beacon.z > .05 {
			for dy := -3; dy <= 3; dy++ {
				for dx := -3; dx <= 3; dx++ {
					if absolute(dx)+absolute(dy) <= 3 {
						putAvatarPixel(pixels, depth, width, height, int(beacon.x)+dx, int(beacon.y)+dy, beacon.z, shirt)
					}
				}
			}
		}
	}
}

func edge(a, b meshPoint, x, y float64) float64 { return (b.x-a.x)*(y-a.y) - (b.y-a.y)*(x-a.x) }

func drawTriangle(pixels []byte, depth []float32, width, height int, a, b, c meshPoint, color rgb) {
	area := edge(a, b, c.x, c.y)
	if math.Abs(area) < .01 {
		return
	}
	minX := max(0, int(math.Floor(min(a.x, b.x, c.x))))
	maxX := min(width-1, int(math.Ceil(max(a.x, b.x, c.x))))
	minY := max(0, int(math.Floor(min(a.y, b.y, c.y))))
	maxY := min(height-1, int(math.Ceil(max(a.y, b.y, c.y))))
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+.5, float64(y)+.5
			u, v := edge(b, c, px, py)/area, edge(c, a, px, py)/area
			t := 1 - u - v
			if u >= 0 && v >= 0 && t >= 0 {
				putAvatarPixel(pixels, depth, width, height, x, y, 1/(u/a.z+v/b.z+t/c.z), color)
			}
		}
	}
}

func putAvatarPixel(pixels []byte, depth []float32, width, height, x, y int, z float64, color rgb) {
	if uint(x) >= uint(width) || uint(y) >= uint(height) {
		return
	}
	index := y*width + x
	if float32(z) >= depth[index] {
		return
	}
	depth[index] = float32(z)
	offset := index * 4
	pixels[offset] = uint8(min(255, color.r))
	pixels[offset+1] = uint8(min(255, color.g))
	pixels[offset+2] = uint8(min(255, color.b))
}
