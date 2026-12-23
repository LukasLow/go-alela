package galaxy

import "math"

const tau = 2 * math.Pi

type point struct{ x, y, z float64 }
type color struct{ r, g, b float64 }
type star struct {
	p                          point
	c                          color
	bright, phaseSin, phaseCos float64
	large                      bool
}
type nebula struct {
	p      point
	c      color
	radius float64
}

type rng uint64

func (r *rng) event() uint32 {
	x := uint64(*r)
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	*r = rng(x)
	return uint32(x >> 32)
}
func (r *rng) uniform() float64 { return float64(r.event()) / 4294967296 }
func (r *rng) normal() float64 {
	return (r.uniform() + r.uniform() + r.uniform() + r.uniform() - 2) * 1.15
}

func clamp(x, low, high float64) float64 { return max(low, min(x, high)) }

func position(radius, angle, y float64) point {
	sin, cos := math.Sincos(angle)
	return point{radius * cos, y, radius * sin}
}

func createStar(p point, tint color, bright float64, large bool, phase float64) star {
	s, c := math.Sincos(phase)
	return star{p, tint, bright, s, c, large}
}

func spiral(radius float64, arm, arms int) float64 {
	return float64(arm)/float64(arms)*tau + 2.65*math.Log(radius+.14)
}

type Galaxy struct {
	stars, background []star
	nebulae           []nebula
	Width, Height     int
	Pixels, backdrop  []byte
}

func New(count, arms int) *Galaxy {
	count, arms = max(2000, min(count, 32000)), max(2, min(arms, 6))
	g := &Galaxy{stars: make([]star, 0, count), background: make([]star, 0, 1400), nebulae: make([]nebula, 0, 340)}
	random := rng(0xA1E1_A000_2026 ^ 0x9e37_79b9_7f4a_7c15)
	for i := 0; i < count; i++ {
		u := random.uniform()
		if i < count/5 {
			radius := math.Pow(random.uniform(), 1.8) * .42
			p := position(radius, random.uniform()*tau, random.normal()*.075*max(.25, 1-radius*1.4))
			p.x, p.z = p.x*1.45, p.z*.72
			core := clamp(1-radius*2.1, 0, 1)
			brightness := .55 + random.uniform()*.85
			g.stars = append(g.stars, createStar(p, color{255, 212 + core*36, 148 + core*62}, brightness, random.uniform() > .96, random.uniform()*tau))
			continue
		}
		radius := .14 + math.Pow(u, 1.22)*2.25
		arm := int(random.event() % uint32(arms))
		spread := random.normal() * (.14 + .12*radius)
		thickness := .035 + .055*math.Exp(-radius*.9) + .018*radius
		p := position(radius, spiral(radius, arm, arms)+spread, random.normal()*thickness)
		ridge, spectral := math.Exp(-spread*spread*6), random.uniform()
		tint := color{255, 184, 128}
		switch {
		case ridge > .55 && spectral < .48:
			tint = color{155 + spectral*160, 198 + spectral*80, 255}
		case ridge > .6 && spectral > .91:
			tint = color{255, 118, 186}
		case spectral < .72:
			tint = color{242, 224, 196}
		}
		y := random.uniform()
		brightness := (.35 + y*y*1.15) * clamp(1.18-radius*.34, .28, 1.15)
		large := (brightness > 1.05 && random.uniform() > .84) || (brightness > .75 && random.uniform() > .72)
		g.stars = append(g.stars, createStar(p, tint, brightness, large, random.uniform()*tau))
	}
	for i := 0; i < 24; i++ {
		f := float64(i) / 24
		angle, radius := random.uniform()*tau, random.uniform()*.36
		p := position(radius, angle, random.normal()*.035)
		p.x, p.z = p.x*1.45, p.z*.72
		g.nebulae = append(g.nebulae, nebula{p, color{18 - f*4, 13 - f*3, 7}, .24 + random.uniform()*.26})
	}
	for i := 0; i < 316; i++ {
		radius := .26 + math.Pow(random.uniform(), 1.15)*1.95
		angle := spiral(radius, int(random.event()%uint32(arms)), arms) + random.normal()*.22
		kind := random.uniform()
		tint := color{16, 6, 13}
		switch {
		case kind < .50:
			tint = color{5.5, 9.5, 21}
		case kind < .76:
			tint = color{11, 9, 7}
		case kind < .90:
			tint = color{6, 12.5, 19}
		}
		p := position(radius, angle, random.normal()*.032)
		g.nebulae = append(g.nebulae, nebula{p, tint, .14 + random.uniform()*.20})
	}
	for i := 0; i < 1400; i++ {
		z, angle := random.uniform()*2-1, random.uniform()*tau
		p := position(12*math.Sqrt(max(0, 1-z*z)), angle, z*12)
		tint := color{255, 215, 175}
		switch v := random.uniform(); {
		case v < .3:
			tint = color{170, 200, 255}
		case v < .8:
			tint = color{235, 238, 250}
		}
		g.background = append(g.background, createStar(p, tint, .22+math.Pow(random.uniform(), 2.4)*.78, false, random.uniform()*tau))
	}
	return g
}

func (g *Galaxy) Resize(width, height int) {
	if width == g.Width && height == g.Height {
		return
	}
	g.Width, g.Height = width, height
	g.Pixels, g.backdrop = make([]byte, width*height*4), make([]byte, width*height*4)
	w, h := float64(width), float64(height)
	for y := 0; y < height; y++ {
		dy := 2*float64(y)/h - 1
		for x := 0; x < width; x++ {
			dx := 2*float64(x)/w - 1
			f := max(0, 1-min(dx*dx+dy*dy, 1.8)*.52)
			i := (y*width + x) * 4
			g.backdrop[i], g.backdrop[i+1], g.backdrop[i+2], g.backdrop[i+3] = byte(3+f*f*11), byte(5+f*f*14), byte(13+f*f*28), 255
		}
	}
}
