package main

import "math"

type rgb struct {
	r, g, b float64
}

func (c rgb) mix(other rgb, fraction float64) rgb {
	return rgb{
		c.r + (other.r-c.r)*fraction,
		c.g + (other.g-c.g)*fraction,
		c.b + (other.b-c.b)*fraction,
	}
}

type camera struct {
	position   vector
	yaw, pitch float64
}

func startingCamera() camera {
	return camera{position: vector{.5, 2 + eyeHeight, 5.5}, pitch: -.06}
}

func (c camera) forward() vector {
	return vector{
		math.Sin(c.yaw) * math.Cos(c.pitch),
		math.Sin(c.pitch),
		-math.Cos(c.yaw) * math.Cos(c.pitch),
	}
}

func (c camera) draw(w *world, pixels []byte, width, height int, selected point, hasTarget bool) {
	c.drawRows(w, pixels, nil, width, height, 0, height, selected, hasTarget)
}

func (c camera) drawRows(w *world, pixels []byte, depth []float32, width, height, first, last int, selected point, hasTarget bool) {
	forward := c.forward()
	right := vector{math.Cos(c.yaw), 0, math.Sin(c.yaw)}
	up := vector{-math.Sin(c.yaw) * math.Sin(c.pitch), math.Cos(c.pitch), math.Cos(c.yaw) * math.Sin(c.pitch)}
	step := 1.16 / float64(height)
	start := c.position.cell()
	fog := skies[w.biome].horizon
	for y := first; y < last; y++ {
		lift := (float64(height)*0.5 - float64(y) - 0.5) * step
		row := forward.offset(up, lift)
		for x := range width {
			lateral := (float64(x) + 0.5 - float64(width)*0.5) * step
			ray := row.offset(right, lateral)
			var color rgb
			distance := float32(1000)
			if hit, ok := traceFrom(w, c.position, start, ray, 44); ok {
				distance = float32(hit.distance)
				color = shade(w, c.position, ray, hit)
				haze := max(0, min(.72, (hit.distance-16)/26))
				color = color.mix(fog, haze)
				if hasTarget && hit.cell == selected && isEdge(c.position, ray, hit) {
					color = rgb{24, 28, 36}
				}
			} else {
				color = sky(w.biome, c.position, ray)
			}
			index := y*width + x
			if depth != nil {
				depth[index] = distance
			}
			offset := index * 4
			pixels[offset] = uint8(min(255, color.r))
			pixels[offset+1] = uint8(min(255, color.g))
			pixels[offset+2] = uint8(min(255, color.b))
			pixels[offset+3] = 255
		}
	}
}

type skyColors struct{ zenith, horizon, sun rgb }

var skies = [...]skyColors{
	{rgb{58, 134, 232}, rgb{176, 224, 252}, rgb{255, 250, 200}},
	{rgb{118, 58, 112}, rgb{246, 178, 114}, rgb{255, 228, 150}},
	{rgb{22, 44, 94}, rgb{118, 182, 226}, rgb{210, 244, 255}},
	{rgb{28, 14, 34}, rgb{124, 44, 44}, rgb{255, 146, 72}},
}

func sky(biome int, eye, ray vector) rgb {
	p := skies[biome]
	if math.Abs(ray.x-.45) < .085 && math.Abs(ray.y-.55) < .085 && math.Abs(ray.z+.70) < .14 {
		return p.sun
	}
	t := 1 - max(0, min(1, ray.y))
	color := p.zenith.mix(p.horizon, t*t)
	if ray.y > .09 {
		d := 16 / ray.y
		column := eye.offset(ray, d)
		if hash(int(math.Floor(column.x*.14)), 0, int(math.Floor(column.z*.14)))&7 == 0 {
			cloud := rgb{252, 254, 255}
			if biome == 3 {
				cloud = rgb{160, 82, 74}
			}
			color = color.mix(cloud, min(.82, 1-d/180))
		}
	}
	if ray.y < 0 {
		color = color.mix(rgb{0, 0, 0}, min(.32, -ray.y))
	}
	return color
}

func shade(w *world, origin, ray vector, hit rayHit) rgb {
	onFace := origin.offset(ray, hit.distance)
	u, v := onFace.x, onFace.z
	if hit.face.y == 0 {
		v = -onFace.y
		if hit.face.x != 0 {
			u = onFace.z
		}
	}
	x, y := int((u-math.Floor(u))*16), int((v-math.Floor(v))*16)
	color := textures[w.biome][hit.block][hit.face.y+1][y*16+x]
	light := .7
	switch {
	case hit.face.y > 0:
		light = 1
	case hit.face.y < 0:
		light = .52
	case hit.face.x != 0:
		light = .84
	}
	if hit.face.y > 0 && w.get(point{hit.cell.x + 1, hit.cell.y + 2, hit.cell.z - 1}) != air {
		light *= .78
	}
	if hit.face.y == 0 && w.get(point{hit.cell.x + hit.face.x, hit.cell.y + 1, hit.cell.z + hit.face.z}) != air {
		light *= .82
	}
	if x == 0 || y == 0 {
		light *= 1.04
	} else if x == 15 || y == 15 {
		light *= .93
	}
	return color.mix(rgb{}, 1-light)
}

func isEdge(origin, ray vector, hit rayHit) bool {
	position := origin.offset(ray, hit.distance)
	return hit.face.x == 0 && nearBoundary(position.x) ||
		hit.face.y == 0 && nearBoundary(position.y) ||
		hit.face.z == 0 && nearBoundary(position.z)
}

func nearBoundary(value float64) bool {
	fraction := value - math.Floor(value)
	return fraction < 0.075 || fraction > 0.925
}

const (
	initialPixelBudget = 8400
	minimumPixelBudget = 2700
	maximumPixelBudget = 24000
)

type frameBudget struct {
	pixels     int
	fastFrames int
}

func (b *frameBudget) observe(milliseconds float64) {
	switch {
	case milliseconds > 26:
		ratio := max(0.45, min(0.85, 21/milliseconds))
		b.pixels = max(minimumPixelBudget, int(float64(b.pixels)*ratio))
		b.fastFrames = 0
	case milliseconds < 13:
		b.fastFrames++
		if b.fastFrames >= 10 {
			b.pixels = min(maximumPixelBudget, b.pixels+b.pixels/6)
			b.fastFrames = 0
		}
	default:
		b.fastFrames = 0
	}
}

func frameDimensions(pixels int, aspect float64) (int, int) {
	width := max(32, int(math.Sqrt(float64(pixels)*aspect))/4*4)
	height := max(32, int(float64(width)/aspect))
	return width, height
}
