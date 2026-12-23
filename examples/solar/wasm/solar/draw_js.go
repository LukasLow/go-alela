package main

import (
	"fmt"
	"math"
	"slices"
	"syscall/js"

	"github.com/LukasLow/go-alela/examples/solar/wasm/solar/internal/atlas"
)

type moon struct {
	Name                              string
	Orbit, Radius, Speed, Phase, Tilt float64
	Color                             [3]uint8
}

type drawable struct {
	pos    atlas.Vector
	px, py float64
	depth  float64
	radius float64
	index  int
	moon   int
	ring   [3]float64
}

type scene struct {
	canvas, ctx, document   js.Value
	background, glow        js.Value
	sprites                 [len(atlas.OrbitBodies)]js.Value
	width, height, dpr      float64
	yaw, pitch, distance    float64
	selected                int
	moons                   []moon
	moonColors              []string
	drawables               []drawable
	globe                   *atlas.Globe
	globeCanvas, globeImage js.Value
	globePixels             []byte
	globeTime               float64
	projection              atlas.Projection
	hits                    [len(atlas.OrbitBodies)]drawable
}

func makeScene(document, canvas, ctx js.Value, selected int, moons []moon) *scene {
	s := &scene{
		canvas: canvas, ctx: ctx, document: document, selected: selected, moons: moons,
		yaw: .45, pitch: .44, distance: 21.5, globeTime: math.Inf(-1),
		drawables: make([]drawable, 0, len(atlas.OrbitBodies)+len(moons)+1),
	}
	if selected >= 0 {
		s.yaw, s.pitch, s.distance = .55, .34, 8.6
		switch selected {
		case 0:
			s.yaw, s.pitch, s.distance = .30, .24, 9.2
		case 5, 6:
			s.distance = 11.2
		case 7, 8:
			s.distance = 10
		}
		s.globe = atlas.NewGlobe(selected)
		s.globePixels = make([]byte, atlas.SpriteSize*atlas.SpriteSize*4)
		s.globeCanvas = s.raster(atlas.SpriteSize, atlas.SpriteSize, s.globePixels)
		globeCtx := s.globeCanvas.Call("getContext", "2d")
		s.globeImage = globeCtx.Call("createImageData", atlas.SpriteSize, atlas.SpriteSize)
	}
	s.background = document.Call("createElement", "canvas")
	for i := range atlas.OrbitBodies {
		if selected < 0 || (selected == 0 && i == 1) {
			s.sprites[i] = s.raster(atlas.SpriteSize, atlas.SpriteSize, atlas.PlanetPixels(i))
		}
	}
	s.glow = s.makeGlow()
	for _, m := range moons {
		s.moonColors = append(s.moonColors, fmt.Sprintf("rgb(%d,%d,%d)", m.Color[0], m.Color[1], m.Color[2]))
	}
	return s
}

func (s *scene) raster(width, height int, rgba []byte) js.Value {
	canvas := s.document.Call("createElement", "canvas")
	canvas.Set("width", width)
	canvas.Set("height", height)
	ctx := canvas.Call("getContext", "2d")
	pixels := ctx.Call("createImageData", width, height)
	js.CopyBytesToJS(pixels.Get("data"), rgba)
	ctx.Call("putImageData", pixels, 0, 0)
	return canvas
}

func (s *scene) makeGlow() js.Value {
	glow := s.document.Call("createElement", "canvas")
	glow.Set("width", 320)
	glow.Set("height", 320)
	ctx := glow.Call("getContext", "2d")
	gradient := ctx.Call("createRadialGradient", 160, 160, 0, 160, 160, 160)
	gradient.Call("addColorStop", 0, "#ffe8a6")
	gradient.Call("addColorStop", .32, "#ffc16bdf")
	gradient.Call("addColorStop", .40, "#ff9c4578")
	gradient.Call("addColorStop", .58, "#fa773136")
	gradient.Call("addColorStop", .82, "#e65c2410")
	gradient.Call("addColorStop", 1, "#e65c2400")
	ctx.Set("fillStyle", gradient)
	ctx.Call("fillRect", 0, 0, 320, 320)
	return glow
}

func (s *scene) resize() {
	bounds := s.canvas.Call("getBoundingClientRect")
	s.width, s.height = bounds.Get("width").Float(), bounds.Get("height").Float()
	s.dpr = atlas.Bounded(js.Global().Get("devicePixelRatio").Float(), 1, 1, 2)
	if s.width < 1 || s.height < 1 {
		return
	}
	pixelWidth, pixelHeight := int(s.width*s.dpr+.5), int(s.height*s.dpr+.5)
	s.canvas.Set("width", pixelWidth)
	s.canvas.Set("height", pixelHeight)
	s.background.Set("width", pixelWidth)
	s.background.Set("height", pixelHeight)
	s.ctx.Call("setTransform", s.dpr, 0, 0, s.dpr, 0, 0)
	s.paintBackground()
}

func (s *scene) paintBackground() {
	ctx := s.background.Call("getContext", "2d")
	ctx.Call("setTransform", s.dpr, 0, 0, s.dpr, 0, 0)
	gradient := ctx.Call("createLinearGradient", 0, 0, 0, s.height)
	gradient.Call("addColorStop", 0, "#030510")
	gradient.Call("addColorStop", 1, "#060918")
	if s.selected == 0 {
		gradient.Call("addColorStop", .45, "#0b0615")
	}
	ctx.Set("fillStyle", gradient)
	ctx.Call("fillRect", 0, 0, s.width, s.height)
	for i := 0; i < 240; i++ {
		x, y := s.width*atlas.NoiseHash(i, 0, 777+s.selected), s.height*atlas.NoiseHash(i, 1, 777+s.selected)
		shine := atlas.NoiseHash(i, 2, 777+s.selected)
		ctx.Set("globalAlpha", .20+.55*shine)
		switch i % 4 {
		case 0:
			ctx.Set("fillStyle", "#ffd9b1")
		case 1:
			ctx.Set("fillStyle", "#a9c8ff")
		default:
			ctx.Set("fillStyle", "#e7eeff")
		}
		ctx.Call("fillRect", x, y, 1, 1)
		if i%9 == 0 {
			ctx.Set("globalAlpha", .14+shine*.20)
			ctx.Call("fillRect", x-1, y, 3, 1)
			ctx.Call("fillRect", x, y-1, 1, 3)
		}
	}
}

func (s *scene) body(pos atlas.Vector, index, satellite int, radius float64, ring [3]float64) {
	x, y, depth := s.projection.Project(pos)
	if depth > .05 {
		item := drawable{pos: pos, px: x, py: y, depth: depth, radius: radius * s.projection.Focal / depth, index: index, moon: satellite, ring: ring}
		s.drawables = append(s.drawables, item)
		if s.selected < 0 {
			s.hits[index] = item
		}
	}
}

func (s *scene) orbitRing(radius, tilt float64, color string) {
	s.ctx.Set("strokeStyle", color)
	s.ctx.Set("lineWidth", .85)
	s.ctx.Call("beginPath")
	draw := false
	for i := 0; i <= 76; i++ {
		x, y, d := s.projection.Project(atlas.Orbit(radius, float64(i)*atlas.Tau/76, tilt))
		if d < .1 {
			draw = false
			continue
		}
		if draw {
			s.ctx.Call("lineTo", x, y)
		} else {
			s.ctx.Call("moveTo", x, y)
			draw = true
		}
	}
	s.ctx.Call("stroke")
}

func (s *scene) arrange(elapsed float64) {
	if s.selected < 0 {
		for i, b := range atlas.OrbitBodies {
			if i != 0 {
				color := "#586c9848"
				if i == 3 {
					color = "#48a8ff48"
				}
				s.orbitRing(b.Orbit, 0, color)
			}
			pos := atlas.Orbit(b.Orbit, elapsed*b.Speed*.45+float64(i-1)*1.15, 0)
			scale := b.Radius / b.Closeup
			s.body(pos, i, -1, b.Radius, [3]float64{b.RingInner * scale, b.RingOuter * scale, b.RingTilt})
		}
		return
	}
	b := atlas.OrbitBodies[s.selected]
	s.body(atlas.Vector{}, s.selected, -1, b.Closeup, [3]float64{b.RingInner, b.RingOuter, b.RingTilt})
	if s.selected == 0 {
		s.orbitRing(3.95, .18, "#ffc68044")
		s.body(atlas.Orbit(3.95, elapsed*.65, .18), 1, -1, .24, [3]float64{})
	}
	for i, m := range s.moons {
		s.orbitRing(m.Orbit, m.Tilt, "#82a5dc40")
		s.body(atlas.Orbit(m.Orbit, elapsed*m.Speed*.65+m.Phase, m.Tilt), -1, i, m.Radius, [3]float64{})
	}
}

func (s *scene) paint(elapsed float64, refreshGlobe bool) {
	if s.width < 1 || s.height < 1 {
		return
	}
	ctx := s.ctx
	ctx.Call("drawImage", s.background, 0, 0, s.width, s.height)
	distance := s.distance
	if s.selected < 0 && s.width < s.height {
		distance *= math.Pow(s.height/s.width, .48)
	}
	s.projection = atlas.Camera(s.yaw, s.pitch, distance, s.width, s.height)
	s.drawables = s.drawables[:0]
	clear(s.hits[:])
	s.arrange(elapsed)
	slices.SortFunc(s.drawables, func(a, b drawable) int {
		if a.depth < b.depth {
			return 1
		}
		if a.depth > b.depth {
			return -1
		}
		return 0
	})
	if s.globe != nil && (refreshGlobe || elapsed-s.globeTime >= .05) {
		s.globe.Render(s.globePixels, s.selected, s.yaw+elapsed*.48, s.pitch)
		js.CopyBytesToJS(s.globeImage.Get("data"), s.globePixels)
		s.globeCanvas.Call("getContext", "2d").Call("putImageData", s.globeImage, 0, 0)
		s.globeTime = elapsed
	}
	for _, item := range s.drawables {
		s.drawBody(item)
	}
}

func (s *scene) drawBody(d drawable) {
	x, y, r := d.px, d.py, d.radius
	if x < -r*2 || y < -r*2 || x > s.width+r*2 || y > s.height+r*2 {
		return
	}
	if d.index == 0 {
		glow := r * 2.5
		s.ctx.Call("drawImage", s.glow, x-glow, y-glow, glow*2, glow*2)
	}
	if d.ring[1] > 0 {
		s.drawRings(d, false)
	}
	switch {
	case d.moon >= 0:
		gradient := s.ctx.Call("createRadialGradient", x-r*.40, y-r*.42, 0, x, y, r)
		gradient.Call("addColorStop", 0, s.moonColors[d.moon])
		gradient.Call("addColorStop", 1, "#1c2031")
		s.ctx.Set("fillStyle", gradient)
		s.ctx.Call("beginPath")
		s.ctx.Call("arc", x, y, r, 0, atlas.Tau)
		s.ctx.Call("fill")
	case d.index == s.selected:
		s.ctx.Call("drawImage", s.globeCanvas, x-r, y-r, r*2, r*2)
	default:
		angle := math.Atan2(y-s.projection.CenterY, x-s.projection.CenterX)
		s.ctx.Call("save")
		s.ctx.Call("translate", x, y)
		s.ctx.Call("rotate", angle)
		s.ctx.Call("drawImage", s.sprites[d.index], -r, -r, r*2, r*2)
		s.ctx.Call("restore")
	}
	if d.ring[1] > 0 {
		s.drawRings(d, true)
	}
}

func (s *scene) drawRings(d drawable, front bool) {
	colors := [...]string{"#a48b6cca", "#d9be98df", "#e8d2adc9", "#a58765d6", "#d8bc8e86"}
	if d.index == 7 {
		colors = [...]string{"#89cad828", "#9ee2ee48", "#9ee2ee35", "#9ee2ee60", "#8dbbcf40"}
	}
	for band, color := range colors {
		width := (d.ring[1] - d.ring[0]) / float64(len(colors))
		radius := d.ring[0] + width*(.5+float64(band))
		s.ctx.Set("lineWidth", width*s.projection.Focal/d.depth*.82)
		s.ctx.Set("strokeStyle", color)
		s.ctx.Call("beginPath")
		drawing := false
		for i := 0; i <= 52; i++ {
			azimuth := float64(i) * atlas.Tau / 52
			offset := atlas.Orbit(radius, azimuth, d.ring[2])
			x, y, depth := s.projection.Project(atlas.Vector{X: d.pos.X + offset.X, Y: d.pos.Y + offset.Y, Z: d.pos.Z + offset.Z})
			if depth < .05 || (depth <= d.depth) != front {
				drawing = false
				continue
			}
			if drawing {
				s.ctx.Call("lineTo", x, y)
			} else {
				s.ctx.Call("moveTo", x, y)
				drawing = true
			}
		}
		s.ctx.Call("stroke")
	}
}

func (s *scene) pick(x, y float64) string {
	best, distance := "", math.Inf(1)
	for i, d := range s.hits {
		if d.depth <= .05 {
			continue
		}
		hit := math.Hypot(d.px-x, d.py-y)
		if hit < distance && hit <= math.Max(10, d.radius) {
			distance, best = hit, atlas.OrbitBodies[i].Slug
		}
	}
	return best
}
