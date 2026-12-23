package main

import (
	"fmt"
	"math"
	"syscall/js"

	"github.com/LukasLow/go-alela/examples/cosmos/wasm/cosmos/internal/galaxy"
)

type view struct {
	canvas, ctx, image, target                   js.Value
	galaxy                                       *galaxy.Galaxy
	camera                                       galaxy.Camera
	x, y, yawVelocity, pitchVelocity, targetZoom float64
	last, elapsed                                float64
	dragging, reduced, dirty                     bool
}

func main() {
	w := js.Global()
	document := w.Get("document")
	canvas := document.Call("getElementById", "cosmos-canvas")
	if !canvas.Truthy() {
		return
	}
	const stars, arms = 16000, 4
	ctx := canvas.Call("getContext", "2d", map[string]any{"alpha": false})
	if !ctx.Truthy() {
		return
	}
	v := &view{
		canvas: canvas, ctx: ctx, galaxy: galaxy.New(stars, arms),
		camera: galaxy.Camera{Yaw: .45, Pitch: .62, Zoom: 1}, targetZoom: 1,
		reduced: w.Call("matchMedia", "(prefers-reduced-motion: reduce)").Get("matches").Bool(),
	}
	v.resize()
	v.connect(w)
	setupInspector(document)
	canvas.Get("dataset").Set("cosmosReady", "true")
	v.animate(w)
	select {}
}

func listen(target js.Value, event string, handler func(js.Value)) {
	target.Call("addEventListener", event, js.FuncOf(func(_ js.Value, args []js.Value) any { handler(args[0]); return nil }))
}

func (v *view) resize() {
	bounds := v.canvas.Call("getBoundingClientRect")
	w, h := bounds.Get("width").Float(), bounds.Get("height").Float()
	scale := min(1., 1200/max(w, 1), 700/max(h, 1))
	width, height := max(1, int(w*scale+.5)), max(1, int(h*scale+.5))
	if width == v.galaxy.Width && height == v.galaxy.Height {
		return
	}
	v.canvas.Set("width", width)
	v.canvas.Set("height", height)
	v.galaxy.Resize(width, height)
	v.image = v.ctx.Call("createImageData", width, height)
	v.target = v.image.Get("data")
	v.dirty = true
}

func (v *view) connect(w js.Value) {
	c := v.canvas
	listen(c, "pointerdown", func(ev js.Value) {
		if ev.Get("button").Int() != 0 || v.dragging {
			return
		}
		v.dragging = true
		v.x, v.y = ev.Get("clientX").Float(), ev.Get("clientY").Float()
		v.yawVelocity, v.pitchVelocity = 0, 0
		c.Call("setPointerCapture", ev.Get("pointerId"))
	})
	listen(c, "pointermove", func(ev js.Value) {
		if !v.dragging {
			return
		}
		x, y := ev.Get("clientX").Float(), ev.Get("clientY").Float()
		dyaw, dpitch := (x-v.x)*.0055, (y-v.y)*.0055
		v.x, v.y = x, y
		v.rotate(dyaw, dpitch)
		v.yawVelocity, v.pitchVelocity = dyaw*38, dpitch*38
	})
	listen(c, "pointerup", func(js.Value) { v.dragging = false })
	listen(c, "pointercancel", func(js.Value) {
		v.dragging = false
		v.yawVelocity, v.pitchVelocity = 0, 0
	})
	listen(c, "keydown", func(ev js.Value) {
		switch ev.Get("key").String() {
		case "ArrowLeft":
			v.rotate(-.08, 0)
		case "ArrowRight":
			v.rotate(.08, 0)
		case "ArrowUp":
			v.rotate(0, .08)
		case "ArrowDown":
			v.rotate(0, -.08)
		case "+", "=":
			v.zoom(1.10)
		case "-":
			v.zoom(.91)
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
			v.zoom(.92)
		} else {
			v.zoom(1.08)
		}
		return nil
	}), map[string]any{"passive": false})
	if observer := w.Get("ResizeObserver"); observer.Truthy() {
		callback := js.FuncOf(func(js.Value, []js.Value) any { v.resize(); return nil })
		observer.New(callback).Call("observe", c)
	} else {
		listen(w, "resize", func(js.Value) { v.resize() })
	}
}

func (v *view) rotate(yaw, pitch float64) {
	v.camera.Yaw += yaw
	v.camera.Pitch = max(-1.48, min(1.48, v.camera.Pitch+pitch))
	v.dirty = true
}

func (v *view) zoom(factor float64) {
	v.targetZoom = max(.5, min(2.7, v.targetZoom*factor))
	if v.reduced {
		v.camera.Zoom = v.targetZoom
	}
	v.dirty = true
}

func (v *view) animate(w js.Value) {
	var frame js.Func
	frame = js.FuncOf(func(_ js.Value, args []js.Value) any {
		timestamp := args[0].Float()
		dt := max(0, min(.05, (timestamp-v.last)/1000))
		v.last = timestamp
		if !v.reduced {
			v.elapsed += dt
			if !v.dragging {
				damping := math.Exp(-dt * 3.2)
				v.yawVelocity *= damping
				v.pitchVelocity *= damping
				v.rotate((.085+v.yawVelocity)*dt, v.pitchVelocity*dt)
			}
			v.camera.Zoom += (v.targetZoom - v.camera.Zoom) * (1 - math.Exp(-dt*8))
		}
		if v.dirty || !v.reduced {
			v.galaxy.Render(v.camera, v.elapsed)
			js.CopyBytesToJS(v.target, v.galaxy.Pixels)
			v.ctx.Call("putImageData", v.image, 0, 0)
			v.dirty = false
		}
		w.Call("requestAnimationFrame", frame)
		return nil
	})
	w.Call("requestAnimationFrame", frame)
}

func setupInspector(document js.Value) {
	node := func(id string) js.Value { return document.Call("getElementById", "cosmos-"+id) }
	region, distance, summary, counter, unit := node("region"), node("distance"), node("summary"), node("count"), node("unit")
	var state galaxy.Inspector
	update := func() {
		entry := galaxy.Regions[state.Index]
		region.Set("textContent", entry.Name)
		summary.Set("textContent", entry.Summary)
		distance.Set("textContent", state.Distance())
		counter.Set("textContent", fmt.Sprintf("%d / %d", state.Index+1, len(galaxy.Regions)))
		label := "In Parsec anzeigen"
		if state.Parsecs {
			label = "In Lichtjahren anzeigen"
		}
		unit.Set("textContent", label)
	}
	listen(node("prev"), "click", func(js.Value) { state.Step(-1); update() })
	listen(node("next"), "click", func(js.Value) { state.Step(1); update() })
	listen(unit, "click", func(js.Value) { state.Parsecs = !state.Parsecs; update() })
	update()
}
