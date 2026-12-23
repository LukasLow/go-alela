package routes

const half, width, height = 16, 32, 12

type voxel struct {
	X, Y, Z int
	Kind    byte
}

func blockIndex(x, y, z int) (int, bool) {
	if x < -half || x >= half || z < -half || z >= half || y < 0 || y >= height {
		return 0, false
	}
	return (y*width+z+half)*width + x + half, true
}

func makeTerrain(world int64, biome int) []byte {
	blocks := make([]byte, width*width*height)
	put := func(x, y, z int, kind byte) {
		if index, ok := blockIndex(x, y, z); ok {
			blocks[index] = kind
		}
	}
	for z := -half; z < half; z++ {
		for x := -half; x < half; x++ {
			put(x, 0, z, 8)
			put(x, 1, z, 1)
		}
	}
	switch biome {
	case 0:
		for x := -6; x <= -2; x++ {
			for z := -6; z <= -2; z++ {
				for y := 2; y <= 4; y++ {
					side, end := x == -6 || x == -2, z == -6 || z == -2
					door, window := z == -2 && x == -4 && y < 4, side && z == -4 && y == 3
					if (side || end) && !door && !window {
						kind := byte(2)
						if side && end {
							kind = 7
						}
						put(x, y, z, kind)
					}
				}
				put(x, 5, z, 2)
				if x >= -5 && x <= -3 && z >= -5 && z <= -3 {
					put(x, 6, z, 2)
				}
			}
		}
		put(-4, 4, -1, 6)
		for y := 2; y <= 6; y++ {
			for _, x := range []int{5, 7} {
				for _, z := range []int{-7, -5} {
					put(x, y, z, 3)
				}
			}
		}
		for x := 5; x <= 7; x++ {
			for z := -7; z <= -5; z++ {
				put(x, 6, z, 3)
			}
		}
		put(6, 7, -6, 5)
		for _, tree := range [][2]int{{-10, 3}, {8, 3}, {-9, -10}, {10, -10}, {1, -10}} {
			x, z := tree[0], tree[1]
			for y := 2; y <= 4; y++ {
				put(x, y, z, 7)
			}
			for dx := -1; dx <= 1; dx++ {
				for dz := -1; dz <= 1; dz++ {
					put(x+dx, 5, z+dz, 4)
					if dx == 0 || dz == 0 {
						put(x+dx, 6, z+dz, 4)
					}
				}
			}
		}
	case 1:
		for layer := range 5 {
			r := 4 - layer
			for x := 1 - r; x <= 1+r; x++ {
				for z := -7 - r; z <= -7+r; z++ {
					if x == 1-r || x == 1+r || z == -7-r || z == -7+r || layer == 4 {
						kind := byte(2)
						if layer == 4 || layer == 2 && (x == 1 || z == -7) {
							kind = 6
						}
						put(x, 2+layer, z, kind)
					}
				}
			}
		}
		for _, p := range [][2]int{{-7, -3}, {-5, 5}, {8, 2}, {9, -4}} {
			for y := 2; y <= 4; y++ {
				put(p[0], y, p[1], 4)
			}
		}
		put(-6, 2, -6, 5)
		put(-5, 2, -6, 5)
		put(-6, 2, -5, 5)
	case 2:
		for x := -3; x <= 3; x++ {
			put(x, 2, -7, 3)
			put(x, 3, -7, 5)
			if x == -3 || x == 0 || x == 3 {
				for y := 4; y <= 6; y++ {
					put(x, y, -7, 5)
				}
				put(x, 7, -7, 6)
			}
		}
		for _, tree := range [][2]int{{-8, -2}, {8, -3}, {-7, 6}, {7, 6}} {
			x, z := tree[0], tree[1]
			for y := 2; y <= 4; y++ {
				put(x, y, z, 7)
			}
			for dx := -1; dx <= 1; dx++ {
				for dz := -1; dz <= 1; dz++ {
					put(x+dx, 4, z+dz, 4)
				}
			}
			put(x, 5, z, 5)
		}
	default:
		for y := 2; y <= 6; y++ {
			put(-3, y, -6, 3)
			put(3, y, -6, 3)
		}
		for x := -3; x <= 3; x++ {
			put(x, 6, -6, 3)
			if x >= -1 && x <= 1 {
				put(x, 7, -6, 6)
			}
		}
		for _, p := range [][2]int{{-8, -4}, {8, -4}, {-7, 5}, {7, 5}} {
			put(p[0], 2, p[1], 3)
			put(p[0], 3, p[1], 5)
			put(p[0], 4, p[1], 6)
		}
	}
	rng := uint64(world)*0x9E3779B97F4A7C15 + 0xD1B54A32D192ED03
	next := func() uint64 { rng = rng*6364136223846793005 + 1442695040888963407; return rng ^ (rng >> 33) }
	accents := [...]byte{2, 3, 5, 6, 4}
	for range 8 {
		x, z := int(next()%24)-12, int(next()%24)-12
		if x >= -4 && x <= 4 && z >= -3 && z <= 7 {
			continue
		}
		kind := accents[next()%uint64(len(accents))]
		if index, _ := blockIndex(x, 2, z); blocks[index] == 0 {
			blocks[index] = kind
		}
	}
	return blocks
}
