package main

import (
	"fmt"
	"math"
	"syscall/js"
)

type explorer struct {
	bob                      float64
	held                     js.Value
	doc, canvas, context     js.Value
	quality, state           js.Value
	body                     body
	endpoint, token          string
	playerID, sequence       int
	lastSent                 avatar
	lastSend                 float64
	remotes                  map[int]avatar
	world                    *world
	camera                   camera
	keys                     map[string]bool
	material                 material
	motion, preview          frameBuffer
	budget                   frameBudget
	aspect                   float64
	dirty, refined, dragging bool
	pointerID                int
	pointerX, pointerY       float64

	previewRow int
	callbacks  []js.Func
}

type frameBuffer struct {
	width, height int
	image         js.Value
	pixels        []byte
	depth         []float32
}

func main() {
	doc := js.Global().Get("document")
	canvas := doc.Call("querySelector", `canvas[data-wasm="world"]`)
	if canvas.IsNull() {
		return
	}
	context := canvas.Call("getContext", "2d", map[string]any{"alpha": false})
	if context.IsNull() {
		doc.Call("getElementById", "world-state").Set("textContent", "Canvas unavailable")
		return
	}
	game := &explorer{
		doc: doc, canvas: canvas, context: context, world: generate(), held: doc.Call("getElementById", "held-block"),

		quality: doc.Call("getElementById", "world-frame"),
		state:   doc.Call("getElementById", "world-state"),
		camera:  startingCamera(),
		keys:    make(map[string]bool), material: wood, dirty: true,
		budget: frameBudget{pixels: initialPixelBudget},
	}
	game.bind()
	game.resize()
	game.connect()
	game.selectMaterial(wood)
	game.frame()
	select {}
}

func (e *explorer) bind() {
	e.listen(js.Global(), "resize", func(js.Value) { e.resize() })
	e.listen(js.Global(), "blur", func(js.Value) { clear(e.keys) })
	e.listen(e.doc, "pointerlockchange", func(js.Value) {
		clear(e.keys)
		if e.locked() {
			e.canvas.Call("setAttribute", "aria-label", "Blockworld · Maussteuerung aktiv")
		} else {
			e.canvas.Call("setAttribute", "aria-label", "Interaktive Blockwelt")
		}
	})
	e.listen(e.doc, "keydown", func(event js.Value) {
		key := event.Get("code").String()
		active := e.doc.Get("activeElement")
		if !e.locked() && !active.Equal(e.canvas) {
			return
		}
		switch key {
		case "KeyW", "KeyA", "KeyS", "KeyD", "Space",
			"ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown":
			e.keys[key] = true
		case "Digit1", "Digit2", "Digit3", "Digit4", "Digit5", "Digit6":
			e.selectMaterial(material(key[len(key)-1] - '0'))
		case "KeyQ":
			e.edit(false)
		case "KeyE", "KeyF":
			e.edit(true)
		default:
			return
		}
		event.Call("preventDefault")
	})
	e.listen(e.doc, "keyup", func(event js.Value) {
		delete(e.keys, event.Get("code").String())
	})
	e.listen(e.canvas, "blur", func(js.Value) { clear(e.keys) })
	e.listen(e.canvas, "contextmenu", func(event js.Value) { event.Call("preventDefault") })
	e.listen(e.canvas, "wheel", func(event js.Value) {
		step := 1
		if event.Get("deltaY").Float() < 0 {
			step = -1
		}
		e.selectMaterial(material((int(e.material)-1+step+6)%6 + 1))
		event.Call("preventDefault")
	})
	e.listen(e.doc.Call("getElementById", "reset-world"), "click", func(js.Value) { e.send(action{Type: "reset"}) })
	e.listen(e.canvas, "pointerdown", func(event js.Value) {
		e.canvas.Call("focus")
		if e.locked() {
			if button := event.Get("button").Int(); button == 0 || button == 2 {
				e.edit(button == 2)
			}
			return
		}
		e.dragging = true
		e.pointerID = event.Get("pointerId").Int()
		e.pointerX = event.Get("clientX").Float()
		e.pointerY = event.Get("clientY").Float()
		e.canvas.Call("setPointerCapture", event.Get("pointerId"))
		if event.Get("pointerType").String() == "mouse" {
			lock := e.canvas.Get("requestPointerLock")
			if lock.Type() == js.TypeFunction {
				result := e.canvas.Call("requestPointerLock")
				if result.Type() == js.TypeObject && result.Get("catch").Type() == js.TypeFunction {
					result.Call("catch", js.Global().Get("Boolean"))
				}
			}
		}
	})
	for _, event := range []string{"pointerup", "pointercancel", "lostpointercapture"} {
		e.listen(e.canvas, event, func(event js.Value) {
			if event.Get("pointerId").Int() == e.pointerID {
				e.dragging = false
			}
		})
	}
	e.listen(e.doc, "pointermove", func(event js.Value) {
		if e.locked() {
			e.look(event.Get("movementX").Float()*0.003, -event.Get("movementY").Float()*0.003)
		} else if e.dragging && event.Get("pointerId").Int() == e.pointerID {
			x, y := event.Get("clientX").Float(), event.Get("clientY").Float()
			e.look((x-e.pointerX)*0.004, (e.pointerY-y)*0.004)
			e.pointerX, e.pointerY = x, y
		}
	})
	items := e.doc.Call("querySelectorAll", "[data-material]")
	for index := 0; index < items.Get("length").Int(); index++ {
		button := items.Index(index)
		e.listen(button, "click", func(js.Value) {
			e.selectMaterial(material(button.Get("dataset").Get("material").String()[0] - '0'))
		})
	}
	e.listen(e.doc.Call("getElementById", "remove-block"), "click", func(js.Value) { e.edit(false) })
	e.listen(e.doc.Call("getElementById", "place-block"), "click", func(js.Value) { e.edit(true) })
	controls := e.doc.Call("querySelectorAll", "[data-move]")
	for index := 0; index < controls.Get("length").Int(); index++ {
		button := controls.Index(index)
		key := button.Get("dataset").Get("move").String()
		e.listen(button, "pointerdown", func(event js.Value) {
			button.Call("setPointerCapture", event.Get("pointerId"))
			e.keys[key] = true
		})
		for _, action := range []string{"pointerup", "pointercancel", "lostpointercapture"} {
			e.listen(button, action, func(js.Value) { delete(e.keys, key) })
		}
		e.listen(button, "click", func(event js.Value) {
			if event.Get("detail").Int() == 0 {
				e.keys[key] = true
				e.move(0.05)
				delete(e.keys, key)
			}
		})
	}
}

func (e *explorer) listen(target js.Value, event string, handler func(js.Value)) {
	callback := js.FuncOf(func(_ js.Value, args []js.Value) any {
		handler(args[0])
		return nil
	})
	e.callbacks = append(e.callbacks, callback)
	target.Call("addEventListener", event, callback)
}

func (e *explorer) locked() bool {
	return e.doc.Get("pointerLockElement").Equal(e.canvas)
}

func (e *explorer) look(yaw, pitch float64) {
	e.camera.yaw = math.Mod(e.camera.yaw+yaw, 2*math.Pi)
	e.camera.pitch = max(-1.43, min(1.43, e.camera.pitch+pitch))
	e.dirty = true
}

func (e *explorer) resize() {
	rect := e.canvas.Call("getBoundingClientRect")
	width, height := rect.Get("width").Float(), rect.Get("height").Float()
	if width <= 0 || height <= 0 {
		return
	}
	e.aspect = width / height
	e.dirty = true
}

func (e *explorer) prepare(buffer *frameBuffer, pixels int) {
	width, height := frameDimensions(pixels, e.aspect)
	if buffer.width != width || buffer.height != height {
		buffer.width, buffer.height = width, height
		buffer.pixels = make([]byte, width*height*4)
		buffer.depth = make([]float32, width*height)
		buffer.image = e.context.Call("createImageData", width, height)
	}
}

func (e *explorer) upload(buffer *frameBuffer) {
	if e.canvas.Get("width").Int() != buffer.width || e.canvas.Get("height").Int() != buffer.height {
		e.canvas.Set("width", buffer.width)
		e.canvas.Set("height", buffer.height)
	}
	js.CopyBytesToJS(buffer.image.Get("data"), buffer.pixels)
	e.context.Call("putImageData", buffer.image, 0, 0)
}

func (e *explorer) drawMotion() {
	e.prepare(&e.motion, e.budget.pixels)
	hit, ok := trace(e.world, e.camera.position, e.camera.forward(), reach)
	e.camera.drawRows(e.world, e.motion.pixels, e.motion.depth, e.motion.width, e.motion.height, 0, e.motion.height, hit.cell, ok)
	e.camera.drawAvatars(e.world, e.motion.pixels, e.motion.depth, e.motion.width, e.motion.height)
	e.upload(&e.motion)
	e.held.Get("style").Set("transform", fmt.Sprintf("translate(%gpx, %gpx)", math.Sin(e.bob*.5)*3, math.Sin(e.bob)*6))
}

func (e *explorer) refinePreview() {
	e.prepare(&e.preview, 32000)
	rows := max(1, e.budget.pixels/(2*e.preview.width))
	end := min(e.previewRow+rows, e.preview.height)
	hit, ok := trace(e.world, e.camera.position, e.camera.forward(), reach)
	e.camera.drawRows(e.world, e.preview.pixels, e.preview.depth, e.preview.width, e.preview.height, e.previewRow, end, hit.cell, ok)
	e.previewRow = end
	if end == e.preview.height {
		e.camera.drawAvatars(e.world, e.preview.pixels, e.preview.depth, e.preview.width, e.preview.height)
		e.upload(&e.preview)
		e.refined = true
	}
}

func (e *explorer) frame() {
	performance := js.Global().Get("performance")
	last, lastMotion, lastMetric := 0.0, 0.0, -1000.0
	var next js.Func
	next = js.FuncOf(func(_ js.Value, args []js.Value) any {
		now := args[0].Float()
		dt := min(0.05, (now-last)/1000)
		e.move(dt)
		e.moveAvatars(dt)
		e.syncPosition(now)
		last = now
		if e.aspect > 0 && e.dirty {
			before := performance.Call("now").Float()
			e.drawMotion()
			elapsed := performance.Call("now").Float() - before
			e.budget.observe(elapsed)
			if now-lastMetric >= 240 {
				e.quality.Set("textContent", fmt.Sprintf("%.1f ms · %d × %d", elapsed, e.motion.width, e.motion.height))
				lastMetric = now
			}
			e.dirty = false
			e.refined = false
			e.previewRow = 0
			lastMotion = now
		} else if e.aspect > 0 && !e.refined && len(e.keys) == 0 && !e.dragging && now-lastMotion >= 420 {
			e.refinePreview()
		}
		js.Global().Call("requestAnimationFrame", next)
		return nil
	})
	e.callbacks = append(e.callbacks, next)
	js.Global().Call("requestAnimationFrame", next)
}

func (e *explorer) move(dt float64) {
	if e.playerID == 0 || dt <= 0 {
		return
	}
	yaw := e.camera.yaw
	forward := vector{math.Sin(yaw), 0, -math.Cos(yaw)}
	right := vector{math.Cos(yaw), 0, math.Sin(yaw)}
	heading := keyAxis(e.keys, "KeyW", "KeyS")
	strafing := keyAxis(e.keys, "KeyD", "KeyA")
	direction := vector{forward.x*heading + right.x*strafing, 0, forward.z*heading + right.z*strafing}
	if speed := math.Hypot(direction.x, direction.z); speed > 1 {
		direction.x /= speed
		direction.z /= speed
	}
	if e.body.step(e.world, direction, e.keys["Space"], dt) {
		if heading != 0 || strafing != 0 {
			e.bob += dt * 11
		}
		e.camera.position = e.body.feet.offset(vector{y: eyeHeight}, 1)
		e.dirty = true
	}
	turn := keyAxis(e.keys, "ArrowRight", "ArrowLeft")
	tilt := keyAxis(e.keys, "ArrowUp", "ArrowDown")
	if turn != 0 || tilt != 0 {
		e.look(turn*dt*2.1, tilt*dt*1.47)
	}
}

func keyAxis(keys map[string]bool, positive, negative string) float64 {
	var axis float64
	if keys[positive] {
		axis++
	}
	if keys[negative] {
		axis--
	}
	return axis
}

func (e *explorer) selectMaterial(selected material) {
	changed := selected != e.material
	e.material = selected
	items := e.doc.Call("querySelectorAll", "[data-material]")
	for index := 0; index < items.Get("length").Int(); index++ {
		button := items.Index(index)
		value := button.Get("dataset").Get("material").String()[0] - '0'
		button.Call("setAttribute", "aria-pressed", material(value) == selected)
	}
	e.drawHeldBlock()
	if changed {
		e.send(action{Type: "material", Block: editBlock{Kind: selected}})
	}
}

func (e *explorer) edit(place bool) {
	hit, ok := trace(e.world, e.camera.position, e.camera.forward(), reach)
	if !ok {
		return
	}
	cell, kind := hit.cell, air
	if place {
		if hit.before == e.camera.position.cell() || hit.before == e.body.feet.cell() || hit.before == hit.cell {
			return
		}
		cell, kind = hit.before, e.material
	}
	if cell.y > 0 {
		e.send(action{Type: "edit", Block: editBlock{X: cell.x, Y: cell.y, Z: cell.z, Kind: kind}})
	}
}
