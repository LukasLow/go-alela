package galaxy

import "math"

type Camera struct{ Yaw, Pitch, Zoom float64 }

type projection struct{ sy, cy, sp, cp, cx, centerY, focal float64 }

func (p projection) rotate(v point) (float64, float64, float64) {
	x := v.x*p.cy - v.z*p.sy
	z := v.x*p.sy + v.z*p.cy
	return x, v.y*p.cp - z*p.sp, v.y*p.sp + z*p.cp
}

func (g *Galaxy) Render(cam Camera, time float64) {
	if g.Width < 2 || g.Height < 2 {
		return
	}
	copy(g.Pixels, g.backdrop)
	sy, cy := math.Sincos(cam.Yaw)
	sp, cp := math.Sincos(cam.Pitch)
	w, h := float64(g.Width), float64(g.Height)
	p := projection{sy, cy, sp, cp, w * .5, h * .52, min(w, h) * .92 * cam.Zoom}
	bgSin, bgCos := math.Sincos(time * 1.9)
	for _, s := range g.background {
		rx, ry, d := p.rotate(s.p)
		if d <= .4 {
			continue
		}
		scale := p.focal / (d * 2.1)
		x, y := int(p.cx+rx*scale), int(p.centerY-ry*scale)
		if x >= 0 && x < g.Width && y >= 0 && y < g.Height {
			f := s.bright * (.82 + .18*(bgSin*s.phaseCos+bgCos*s.phaseSin))
			g.add((y*g.Width+x)*4, s.c, f)
		}
	}
	const distance = 4.65
	for _, n := range g.nebulae {
		rx, ry, d := p.rotate(n.p)
		d += distance
		if d <= .4 {
			continue
		}
		scale := p.focal / d
		g.glow(p.cx+rx*scale, p.centerY-ry*scale, clamp(n.radius*scale, 3, 96), n.c)
	}
	scale := p.focal / distance
	g.glow(p.cx, p.centerY, clamp(.68*scale, 22, 160), color{64, 44, 22})
	g.glow(p.cx, p.centerY, clamp(.32*scale, 12, 82), color{128, 96, 54})
	g.glow(p.cx, p.centerY, clamp(.12*scale, 6, 32), color{185, 158, 115})
	starSin, starCos := math.Sincos(time * 2.4)
	stride := g.Width * 4
	for _, s := range g.stars {
		rx, ry, d := p.rotate(s.p)
		d += distance
		if d <= .35 {
			continue
		}
		scale := p.focal / d
		x, y := int(p.cx+rx*scale), int(p.centerY-ry*scale)
		if x < 1 || x >= g.Width-1 || y < 1 || y >= g.Height-1 {
			continue
		}
		f := s.bright * clamp(3.8/d, .45, 1.35) * (.90 + .10*(starSin*s.phaseCos+starCos*s.phaseSin))
		index := y*stride + x*4
		g.add(index, s.c, f)
		if s.large {
			g.add(index-4, s.c, f*.5)
			g.add(index+4, s.c, f*.5)
			g.add(index-stride, s.c, f*.5)
			g.add(index+stride, s.c, f*.5)
		}
	}
}

func (g *Galaxy) add(index int, c color, f float64) {
	g.Pixels[index] = byte(min(255, int(g.Pixels[index])+int(c.r*f)))
	g.Pixels[index+1] = byte(min(255, int(g.Pixels[index+1])+int(c.g*f)))
	g.Pixels[index+2] = byte(min(255, int(g.Pixels[index+2])+int(c.b*f)))
}

func (g *Galaxy) glow(cx, cy, radius float64, c color) {
	left, right := max(int(cx-radius), 0), min(int(cx+radius)+1, g.Width)
	top, bottom := max(int(cy-radius), 0), min(int(cy+radius)+1, g.Height)
	inv := 1 / (radius * radius)
	for y := top; y < bottom; y++ {
		dy := float64(y) + .5 - cy
		y2 := dy * dy * inv
		for x := left; x < right; x++ {
			dx := float64(x) + .5 - cx
			f := 1 - y2 - dx*dx*inv
			if f > 0 {
				g.add((y*g.Width+x)*4, c, f*f)
			}
		}
	}
}
