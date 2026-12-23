package atlas

import "math"

const SpriteSize = 192

type color struct{ r, g, b float64 }

func blend(a, b color, mix float64) color {
	return color{a.r + (b.r-a.r)*mix, a.g + (b.g-a.g)*mix, a.b + (b.b-a.b)*mix}
}

func NoiseHash(x, y, seed int) float64 {
	n := uint32(x)*0x9e3779b1 ^ uint32(y)*0x85ebca77 ^ uint32(seed)*0xc2b2ae3d
	n ^= n >> 16
	n *= 0x7feb352d
	n ^= n >> 15
	n *= 0x846ca68b
	n ^= n >> 16
	return float64(n) / float64(^uint32(0))
}

func noise(x, y float64, seed int) float64 {
	ix, iy := int(math.Floor(x)), int(math.Floor(y))
	dx, dy := x-float64(ix), y-float64(iy)
	dx, dy = dx*dx*(3-2*dx), dy*dy*(3-2*dy)
	a, b := NoiseHash(ix, iy, seed), NoiseHash(ix+1, iy, seed)
	c, d := NoiseHash(ix, iy+1, seed), NoiseHash(ix+1, iy+1, seed)
	top, bottom := a+(b-a)*dx, c+(d-c)*dx
	return top + (bottom-top)*dy
}

func clouds(x, y float64, seed int) float64 {
	return .53*noise(x, y, seed) + .27*noise(x*2.08+17, y*2.08, seed) +
		.14*noise(x*4.22, y*4.22+5, seed) + .06*noise(x*9.15, y*9.15, seed)
}

func surface(index int, u, v, x, y float64) color {
	fine := clouds(u*9, v*11, index+20)
	switch index {
	case 0:
		granules := clouds(u*10, v*10, 67)
		filament := math.Abs(noise(u*15+granules*2, v*15, 74) - .48)
		heat := Bounded(granules*1.35+filament*.8, 0, 0, 1)
		return blend(color{170, 45, 13}, color{255, 242, 144}, heat)
	case 1:
		rim := .0
		for crater := 0; crater < 12; crater++ {
			cx := NoiseHash(crater, 0, 4)*1.8 - .9
			cy := NoiseHash(crater, 1, 4)*1.7 - .85
			size := .045 + NoiseHash(crater, 2, 4)*.13
			d := math.Hypot((x-cx)*1.1, y-cy) / size
			if d < 1.3 {
				rim += .44*math.Exp(-math.Pow((d-1)*7, 2)) - .28*math.Max(0, 1-d)
			}
		}
		return blend(color{83, 82, 94}, color{203, 189, 175}, Bounded(fine+rim, .5, 0, 1))
	case 2:
		bands := .5 + .5*math.Sin(v*41+fine*4+math.Sin(u*5))
		return blend(color{156, 91, 47}, color{255, 224, 153}, .18+.53*fine+.21*bands)
	case 3:
		continent := clouds(u*4.2, v*4.9, 271) + .045*math.Sin(u*9+v*3)
		ocean := blend(color{12, 39, 118}, color{31, 136, 209}, fine)
		land := blend(color{109, 144, 67}, color{202, 177, 108}, fine)
		shallow := blend(ocean, color{43, 149, 149}, math.Max(0, 1-math.Abs(continent-.52)*60)*.55)
		terrain := blend(shallow, land, Bounded((continent-.52)*80, 0, 0, 1))
		mist := clouds((u+v*.45)*7, v*10, 98)
		ice := math.Max(0, math.Abs(y)-.81) * 4
		return blend(terrain, color{218, 237, 247}, Bounded((mist-.57)*4.3+ice, 0, 0, 1))
	case 4:
		rust := clouds(u*4, v*4, 102)
		iron := blend(color{89, 39, 47}, color{235, 119, 62}, Bounded(rust*1.13+fine*.15, 0, 0, 1))
		return blend(iron, color{236, 193, 159}, math.Max(0, math.Abs(y)-.85)*3)
	case 5, 6:
		tilt := v + x*.035
		bands := .5 + .5*math.Sin(tilt*36+math.Sin(tilt*11)*2+fine*1.6)
		threads := .5 + .5*math.Sin(tilt*111+fine*3)
		striped := .25 + bands*.50 + threads*.12 + fine*.09
		if index == 6 {
			return blend(color{157, 111, 73}, color{248, 219, 154}, striped)
		}
		gas := blend(color{128, 69, 54}, color{246, 219, 181}, striped)
		storm := math.Hypot((x-.3)/.27, (y-.32+x*.12)/.12)
		return blend(gas, color{181, 81, 60}, math.Max(0, 1.15-storm)*.72)
	case 7:
		bands := .5 + .5*math.Sin(v*29+fine*1.2)
		return blend(color{54, 140, 159}, color{182, 232, 225}, .32+bands*.22+fine*.25)
	default:
		bands := .5 + .5*math.Sin(v*40+fine*2)
		return blend(color{17, 47, 134}, color{93, 161, 245}, .22+bands*.27+fine*.35)
	}
}

// planetPixels prepares a sphere in a fixed orientation. During drawing the
// sprite rotates to keep its illuminated side facing the sun.
func PlanetPixels(index int) []byte {
	pixels := make([]byte, SpriteSize*SpriteSize*4)
	for row := 0; row < SpriteSize; row++ {
		y := (float64(row)+.5)/SpriteSize*2 - 1
		for col := 0; col < SpriteSize; col++ {
			x := (float64(col)+.5)/SpriteSize*2 - 1
			radiusSquared := x*x + y*y
			if radiusSquared >= 1 {
				continue
			}
			z := math.Sqrt(1 - radiusSquared)
			u, v := math.Asin(Bounded(x/math.Sqrt(1-y*y), 0, -1, 1)), math.Asin(y)
			c := surface(index, u, v, x, y)
			light := .15 + .85*math.Max(0, -.77*x-.17*y+.61*z)
			atmosphere := color{95, 169, 250}
			limb := math.Pow(1-z, 3.3) * math.Max(0, -.6*x-.1*y+.3)
			switch index {
			case 0:
				atmosphere = color{255, 172, 50}
				limb = math.Pow(1-z, 2.5) * .85
				light = .88 + .18*z
			case 3, 7, 8:
				limb *= .8
			default:
				atmosphere = color{248, 187, 129}
				limb *= .4
			}
			c = blend(color{c.r * light, c.g * light, c.b * light}, atmosphere, limb)
			offset := (row*SpriteSize + col) * 4
			pixels[offset] = uint8(math.Min(c.r, 255))
			pixels[offset+1] = uint8(math.Min(c.g, 255))
			pixels[offset+2] = uint8(math.Min(c.b, 255))
			pixels[offset+3] = uint8(math.Min((1-math.Sqrt(radiusSquared))*SpriteSize*.5, 1) * 255)
		}
	}
	return pixels
}

// skyPixels bakes the nebular dust and the star field into a single raster.
func SkyPixels(width, height int) []byte {
	data := make([]byte, width*height*4)
	for y := 0; y < height; y++ {
		ny := float64(y) / float64(height)
		for x := 0; x < width; x++ {
			nx := float64(x) / float64(width)
			band := ny - .78 + nx*.57 + .08*math.Sin(nx*8.6)
			ribbon := math.Exp(-band * band * 18)
			wisp := clouds(nx*4.8, ny*4.1, 84)
			fine := clouds(nx*10.1+3*wisp, ny*9.6, 102)
			dust := math.Pow(wisp*fine*2, 1.8) * ribbon
			warm := math.Exp(-math.Pow(nx-.77, 2)*12) * dust
			vignette := .58 + .42*math.Max(0, 1-math.Hypot(nx-.52, ny-.52))
			of := (y*width + x) * 4
			data[of] = uint8((6 + dust*36 + warm*35) * vignette)
			data[of+1] = uint8((10 + dust*37 + warm*16) * vignette)
			data[of+2] = uint8((22 + dust*69 + warm*8) * vignette)
			data[of+3] = 255
		}
	}
	return data
}

const textureWidth, textureHeight = 384, 192

// SurfaceMap samples the procedural texture once into an equirectangular map.
func SurfaceMap(index int) []byte {
	pixels := make([]byte, textureWidth*textureHeight*3)
	for j := 0; j < textureHeight; j++ {
		v := (float64(j)/textureHeight - .5) * math.Pi
		for i := 0; i < textureWidth; i++ {
			u := (float64(i)/textureWidth - .5) * Tau
			c := surface(index, u, v, math.Sin(u)*math.Cos(v), math.Sin(v))
			offset := (j*textureWidth + i) * 3
			pixels[offset] = uint8(c.r)
			pixels[offset+1] = uint8(c.g)
			pixels[offset+2] = uint8(c.b)
		}
	}
	return pixels
}

// Globe shades a rotating sphere using camera-space surface normals and
// samples its texture in planet coordinates.
type Globe struct {
	Texture []byte
	samples []surfacePoint
}

type surfacePoint struct {
	x, y, z, alpha float64
	offset         int
}

func NewGlobe(index int) *Globe {
	g := &Globe{Texture: SurfaceMap(index), samples: make([]surfacePoint, 0, SpriteSize*SpriteSize)}
	for row := 0; row < SpriteSize; row++ {
		y := (float64(row)+.5)/SpriteSize*2 - 1
		for col := 0; col < SpriteSize; col++ {
			x := (float64(col)+.5)/SpriteSize*2 - 1
			squared := x*x + y*y
			if squared < 1 {
				g.samples = append(g.samples, surfacePoint{x, y, math.Sqrt(1 - squared),
					math.Min((1-math.Sqrt(squared))*SpriteSize*.5, 1) * 255, (row*SpriteSize + col) * 4})
			}
		}
	}
	return g
}

func (g *Globe) Render(dst []byte, index int, yaw, pitch float64) {
	sy, cy := math.Sincos(yaw)
	sp, cp := math.Sincos(pitch)
	for _, p := range g.samples {
		lat := p.y*cp + p.z*sp
		depth := p.z*cp - p.y*sp
		longitude := math.Atan2(p.x*cy+depth*sy, depth*cy-p.x*sy)
		u := int((longitude/Tau+.5)*textureWidth) % textureWidth
		v := min(int((.5-math.Asin(Bounded(lat, 0, -1, 1))/math.Pi)*textureHeight), textureHeight-1)
		i := (v*textureWidth + u) * 3
		light := .15 + .85*math.Max(0, -.54*p.x+.31*p.y+.78*p.z)
		if index == 0 {
			light = .83 + .23*p.z
		}
		dst[p.offset] = uint8(math.Min(255, float64(g.Texture[i])*light))
		dst[p.offset+1] = uint8(math.Min(255, float64(g.Texture[i+1])*light))
		dst[p.offset+2] = uint8(math.Min(255, float64(g.Texture[i+2])*light))
		dst[p.offset+3] = uint8(p.alpha)
	}
}
