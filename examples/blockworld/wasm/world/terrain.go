package main

import "math"

const (
	worldWidth  = 32
	worldHalf   = 16
	worldHeight = 12
)

type material uint8

const (
	air material = iota
	grass
	wood
	stone
	leaves
	crystal
	gold
	logBlock
	bedrock
)

type point struct {
	x, y, z int
}

type vector struct {
	x, y, z float64
}

func (v vector) offset(direction vector, distance float64) vector {
	return vector{v.x + direction.x*distance, v.y + direction.y*distance, v.z + direction.z*distance}
}

func (v vector) cell() point {
	return point{int(math.Floor(v.x)), int(math.Floor(v.y)), int(math.Floor(v.z))}
}

type world struct {
	blocks  [worldWidth * worldHeight * worldWidth]byte
	biome   int
	avatars []avatar
}

func (w *world) get(p point) material {
	index, ok := blockIndex(p)
	if !ok {
		return air
	}
	return material(w.blocks[index])
}

func blockIndex(p point) (int, bool) {
	if uint(p.x+worldHalf) >= worldWidth || uint(p.y) >= worldHeight || uint(p.z+worldHalf) >= worldWidth {
		return 0, false
	}
	return (p.y*worldWidth+p.z+worldHalf)*worldWidth + p.x + worldHalf, true
}

func (w *world) set(p point, block material) bool {
	index, ok := blockIndex(p)
	if !ok {
		return false
	}
	w.blocks[index] = byte(block)
	return true
}

func generate() *world {
	w := new(world)
	for x := -worldHalf; x < worldHalf; x++ {
		for z := -worldHalf; z < worldHalf; z++ {
			w.set(point{x, 0, z}, bedrock)
			w.set(point{x, 1, z}, grass)
		}
	}
	return w
}

func hash(x, y, z int) uint32 {
	value := uint32(x)*0x1f123bb5 ^ uint32(y)*0x5f356495 ^ uint32(z)*0x6c50b47c
	value ^= value >> 16
	value *= 0x7feb352d
	value ^= value >> 15
	return value
}

type rayHit struct {
	cell, before point
	block        material
	distance     float64
	face         point
}

func trace(w *world, origin, ray vector, reach float64) (rayHit, bool) {
	return traceFrom(w, origin, origin.cell(), ray, reach)
}

func traceFrom(w *world, origin vector, cell point, ray vector, reach float64) (rayHit, bool) {
	dx, sx, tx := rayAxis(origin.x, ray.x, cell.x)
	dy, sy, ty := rayAxis(origin.y, ray.y, cell.y)
	dz, sz, tz := rayAxis(origin.z, ray.z, cell.z)
	before := cell
	face := point{}
	distance := 0.0
	for distance <= reach {
		block := w.get(cell)
		if block != air {
			return rayHit{cell, before, block, distance, face}, true
		}
		before = cell
		switch {
		case tx <= ty && tx <= tz:
			cell.x += sx
			face = point{x: -sx}
			distance = tx
			tx += dx
		case ty <= tz:
			cell.y += sy
			face = point{y: -sy}
			distance = ty
			ty += dy
		default:
			cell.z += sz
			face = point{z: -sz}
			distance = tz
			tz += dz
		}
	}
	return rayHit{}, false
}

func rayAxis(origin, direction float64, cell int) (stride float64, step int, next float64) {
	switch {
	case direction > 0:
		return 1 / direction, 1, (float64(cell+1) - origin) / direction
	case direction < 0:
		return -1 / direction, -1, (origin - float64(cell)) / -direction
	default:
		return math.Inf(1), 0, math.Inf(1)
	}
}
