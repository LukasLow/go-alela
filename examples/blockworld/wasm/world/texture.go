package main

var textures = func() (out [4][9][3][256]rgb) {
	for biome := range out {
		for kind := grass; kind <= bedrock; kind++ {
			for side := -1; side <= 1; side++ {
				for y := range 16 {
					for x := range 16 {
						out[biome][kind][side+1][y*16+x] = texture(kind, side, x, y, biome)
					}
				}
			}
		}
	}
	return
}()

func texture(kind material, side, x, y, biome int) rgb {
	n := hash(x, 0, y)
	jitter := func(r, g, b, a float64) rgb {
		d := (float64(n&15) - 8) * a / 8
		return rgb{r + d, g + d, b + d}
	}
	switch kind {
	case grass:
		switch biome {
		case 0:
			if side > 0 || side == 0 && y < 3+int(hash(x, 0, 3)&3)%3 {
				return jitter(96, 178, 72, 16)
			}
			return jitter(134, 96, 66, 16)
		case 1:
			return jitter(232, 202, 134, 12)
		case 2:
			if side > 0 || y < 4 {
				return jitter(232, 242, 250, 5)
			}
			return jitter(128, 146, 166, 14)
		default:
			if n&31 == 0 {
				return rgb{224, 92, 42}
			}
			return jitter(62, 54, 68, 12)
		}
	case wood:
		if y%4 == 0 || x == 8 && y/4%2 == 0 || x == 0 && y/4%2 == 1 {
			return jitter(132, 92, 54, 8)
		}
		return jitter(188, 142, 88, 12)
	case stone:
		if y%5 == 0 || (x+y/5*3)%6 == 0 {
			return jitter(104, 108, 118, 8)
		}
		return jitter(152, 158, 168, 16)
	case leaves:
		if n&3 == 0 {
			return jitter(42, 112, 48, 14)
		}
		return jitter(68, 162, 72, 18)
	case crystal:
		if (x+y)%7 == 0 || x == 2 || y == 2 {
			return rgb{198, 248, 255}
		}
		return jitter(88, 210, 248, 14)
	case gold:
		if x <= 1 || x >= 14 || y <= 1 || y >= 14 {
			return rgb{212, 158, 36}
		}
		if x+y < 10 {
			return jitter(255, 232, 118, 6)
		}
		return jitter(242, 194, 58, 12)
	case logBlock:
		if side != 0 {
			if max(absolute(x-8), absolute(y-8))%3 == 0 {
				return rgb{124, 88, 52}
			}
			return rgb{174, 134, 84}
		}
		if x%3 == 0 {
			return jitter(86, 58, 36, 10)
		}
		return jitter(114, 80, 48, 12)
	default:
		return jitter(54, 54, 62, 24)
	}
}

func absolute(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
