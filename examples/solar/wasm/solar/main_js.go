package main

import (
	"encoding/json"
	"fmt"
	"math"
	"runtime"
	"syscall/js"

	"github.com/LukasLow/go-alela/examples/solar/wasm/solar/internal/atlas"
)

type explorer struct {
	window, document                 js.Value
	scene                            *scene
	dragging, moved, reduced, dirty  bool
	x, y, yawVelocity, pitchVelocity float64
	last, elapsed                    float64
	metrics, metricsPanel            js.Value
	metricsStart                     float64
	frames                           int
}

func main() {
	w := js.Global()
	document := w.Get("document")
	canvas := document.Call("getElementById", "solar-canvas")
	if !canvas.Truthy() {
		return
	}
	ctx := canvas.Call("getContext", "2d", map[string]any{"alpha": false})
	if !ctx.Truthy() {
		return
	}
	selected := -1
	slug := canvas.Get("dataset").Get("body")
	if slug.Type() == js.TypeString {
		for i, b := range atlas.OrbitBodies {
			if b.Slug == slug.String() {
				selected = i
				break
			}
		}
	}
	var moons []moon
	moonData := canvas.Get("dataset").Get("moons")
	if moonData.Type() == js.TypeString {
		if err := json.Unmarshal([]byte(moonData.String()), &moons); err != nil {
			moons = nil
		}
	}
	e := &explorer{window: w, document: document, reduced: w.Call("matchMedia", "(prefers-reduced-motion: reduce)").Get("matches").Bool(), dirty: true}
	e.scene = makeScene(document, canvas, ctx, selected, moons)
	e.setup()
	e.scene.resize()
	if selected >= 0 {
		e.telemetry(selected)
	}
	canvas.Get("dataset").Set("solarReady", "true")
	e.animate()
	select {}
}

func listen(target js.Value, event string, handler func(js.Value)) {
	target.Call("addEventListener", event, js.FuncOf(func(_ js.Value, args []js.Value) any {
		handler(args[0])
		return nil
	}))
}

func (e *explorer) setup() {
	c := e.scene.canvas
	e.metrics = e.document.Call("getElementById", "solar-metrics")
	if e.metrics.Truthy() {
		e.metricsPanel = e.metrics.Get("parentElement")
	}
	listen(c, "pointerdown", func(ev js.Value) {
		if ev.Get("button").Int() != 0 || e.dragging {
			return
		}
		e.dragging, e.moved = true, false
		e.x, e.y = ev.Get("clientX").Float(), ev.Get("clientY").Float()
		e.yawVelocity, e.pitchVelocity = 0, 0
		c.Call("setPointerCapture", ev.Get("pointerId"))
	})
	listen(c, "pointermove", func(ev js.Value) {
		if !e.dragging {
			return
		}
		x, y := ev.Get("clientX").Float(), ev.Get("clientY").Float()
		dx, dy := x-e.x, y-e.y
		e.x, e.y = x, y
		if math.Abs(dx)+math.Abs(dy) > 2 {
			e.moved = true
		}
		e.yawVelocity, e.pitchVelocity = -dx*.006, dy*.005
		e.rotate(e.yawVelocity, e.pitchVelocity)
	})
	listen(c, "pointerup", func(js.Value) { e.dragging = false })
	listen(c, "pointercancel", func(js.Value) { e.dragging, e.moved = false, true })
	listen(c, "click", func(ev js.Value) {
		if e.scene.selected >= 0 || e.moved {
			return
		}
		bounds := c.Call("getBoundingClientRect")
		x := ev.Get("clientX").Float() - bounds.Get("left").Float()
		y := ev.Get("clientY").Float() - bounds.Get("top").Float()
		if slug := e.scene.pick(x, y); slug != "" {
			e.window.Get("location").Call("assign", "/p/"+slug)
		}
	})
	listen(c, "keydown", func(ev js.Value) {
		switch ev.Get("key").String() {
		case "ArrowLeft":
			e.rotate(-.08, 0)
		case "ArrowRight":
			e.rotate(.08, 0)
		case "ArrowUp":
			e.rotate(0, .08)
		case "ArrowDown":
			e.rotate(0, -.08)
		case "+", "=":
			e.zoom(.92)
		case "-":
			e.zoom(1.08)
		default:
			return
		}
		ev.Call("preventDefault")
	})
	c.Call("addEventListener", "wheel", js.FuncOf(func(_ js.Value, args []js.Value) any {
		ev := args[0]
		if ev.Get("ctrlKey").Bool() {
			return nil
		}
		ev.Call("preventDefault")
		if ev.Get("deltaY").Float() > 0 {
			e.zoom(1.08)
		} else {
			e.zoom(.92)
		}
		return nil
	}), map[string]any{"passive": false})
	if observer := e.window.Get("ResizeObserver"); observer.Truthy() {
		callback := js.FuncOf(func(js.Value, []js.Value) any {
			e.scene.resize()
			e.dirty = true
			return nil
		})
		observer.New(callback).Call("observe", c)
	} else {
		listen(e.window, "resize", func(js.Value) {
			e.scene.resize()
			e.dirty = true
		})
	}
}

func (e *explorer) rotate(yaw, pitch float64) {
	e.scene.yaw += yaw
	e.scene.pitch = atlas.Bounded(e.scene.pitch+pitch, .44, -1.35, 1.35)
	e.dirty = true
}

func (e *explorer) zoom(factor float64) {
	low, high := 8., 38.
	if e.scene.selected >= 0 {
		low, high = 4.8, 22
	}
	e.scene.distance = atlas.Bounded(e.scene.distance*factor, e.scene.distance, low, high)
	e.dirty = true
}

func (e *explorer) telemetry(index int) {
	body := atlas.OrbitBodies[index]
	mass := 75
	massLabel := e.document.Call("getElementById", "solar-mass")
	weight := e.document.Call("getElementById", "solar-weight")
	hash := e.document.Call("getElementById", "solar-hash")
	update := func() {
		massLabel.Set("textContent", fmt.Sprintf("%d kg", mass))
		weight.Set("textContent", fmt.Sprintf("%.1f kg", atlas.Weight(body.Gravity, mass)))
		hash.Set("textContent", atlas.Fingerprint(body.Slug, mass))
	}
	listen(e.document.Call("getElementById", "solar-mass-down"), "click", func(js.Value) { mass = max(mass-10, 10); update() })
	listen(e.document.Call("getElementById", "solar-mass-up"), "click", func(js.Value) { mass = min(mass+10, 500); update() })
	update()
}

func (e *explorer) animate() {
	var frame js.Func
	frame = js.FuncOf(func(_ js.Value, args []js.Value) any {
		time := args[0].Float()
		dt := atlas.Bounded((time-e.last)/1000, 0, 0, .05)
		e.last = time
		if !e.reduced {
			e.elapsed += dt
			if !e.dragging {
				auto := .06
				if e.scene.selected >= 0 {
					auto = .12
				}
				e.scene.yaw += e.yawVelocity + dt*auto
				e.scene.pitch = atlas.Bounded(e.scene.pitch+e.pitchVelocity, .44, -1.35, 1.35)
				damping := math.Exp(-dt * 8)
				e.yawVelocity *= damping
				e.pitchVelocity *= damping
			}
		}
		if e.dirty || !e.reduced {
			e.scene.paint(e.elapsed, e.dirty && e.reduced)
			e.dirty = false
			e.frames++
		}
		if time-e.metricsStart >= 1000 {
			if e.metrics.Truthy() && e.metricsPanel.Get("open").Bool() {
				var memory runtime.MemStats
				runtime.ReadMemStats(&memory)
				e.metrics.Set("textContent", fmt.Sprintf("%.0f FPS · Go-Heap: %.1f MiB · GC-Läufe: %d", float64(e.frames)*1000/(time-e.metricsStart), float64(memory.HeapAlloc)/1048576, memory.NumGC))
			}
			e.metricsStart, e.frames = time, 0
		}
		e.window.Call("requestAnimationFrame", frame)
		return nil
	})
	e.window.Call("requestAnimationFrame", frame)
}
