package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"syscall/js"
)

type liveState struct {
	Self    int
	Token   string
	Players []avatar
	Blocks  []byte
	Count   int
	Event   string
}

type editBlock struct {
	X, Y, Z int
	Kind    material
}

type action struct {
	ID       int
	Token    string
	Sequence int
	Type     string
	Position avatar
	Block    editBlock
}

func (e *explorer) connect() {
	worldID := e.canvas.Get("dataset").Get("world").String()
	parsed, _ := strconv.ParseInt(worldID, 10, 64)
	e.world.biome = int((parsed%4 + 3) % 4)
	e.endpoint = "/api/world?world=" + url.QueryEscape(worldID)
	e.remotes = make(map[int]avatar)
	connection := js.Global().Get("EventSource").New(e.endpoint)
	e.listen(connection, "message", func(event js.Value) {
		var update liveState
		if err := json.Unmarshal([]byte(event.Get("data").String()), &update); err != nil {
			return
		}
		e.applyState(update)
	})
	e.listen(connection, "error", func(js.Value) {
		e.state.Set("textContent", "Verbindung unterbrochen · neuer Versuch")
	})
}

func (e *explorer) applyState(update liveState) {
	if len(update.Blocks) == len(e.world.blocks) {
		copy(e.world.blocks[:], update.Blocks)
		e.dirty = true
	}
	e.token = update.Token
	old := e.remotes
	e.remotes = make(map[int]avatar, len(update.Players))
	for _, p := range update.Players {
		if p.ID == update.Self {
			if e.playerID != p.ID {
				e.playerID = p.ID
				e.body = body{feet: vector{p.X, p.Y, p.Z}, grounded: true}
				e.camera = camera{position: vector{p.X, p.Y + eyeHeight, p.Z}, yaw: p.Yaw, pitch: p.Pitch}
				e.lastSent = p
				e.dirty = true
			}
			continue
		}
		e.remotes[p.ID] = p
		if _, exists := old[p.ID]; !exists {
			e.world.avatars = append(e.world.avatars, p)
			e.dirty = true
		}
	}
	players := e.world.avatars[:0]
	for _, p := range e.world.avatars {
		if _, exists := e.remotes[p.ID]; exists {
			players = append(players, p)
		} else {
			e.dirty = true
		}
	}
	e.world.avatars = players
	e.doc.Call("getElementById", "player-id").Set("textContent", fmt.Sprintf("Spieler #%d", e.playerID))
	e.doc.Call("getElementById", "player-count").Set("textContent", len(update.Players))
	e.doc.Call("getElementById", "block-count").Set("textContent", update.Count)
	if e.state.Get("textContent").String() != update.Event {
		e.state.Set("textContent", update.Event)
	}
}

func (e *explorer) moveAvatars(dt float64) {
	for index, p := range e.world.avatars {
		target := e.remotes[p.ID]
		dx, dy, dz := target.X-p.X, target.Y-p.Y, target.Z-p.Z
		dYaw := math.Remainder(target.Yaw-p.Yaw, 2*math.Pi)
		delta := math.Abs(dx) + math.Abs(dy) + math.Abs(dz) + math.Abs(dYaw)
		if delta == 0 {
			continue
		}
		if delta < .009 {
			e.world.avatars[index] = target
			e.dirty = true
			continue
		}
		t := min(1, dt*14)
		if math.Abs(dx)+math.Abs(dz) > .01 {
			p.Walk += dt * 13
		}
		p.X += dx * t
		p.Y += dy * t
		p.Z += dz * t
		p.Yaw += dYaw * t
		e.world.avatars[index] = p
		e.dirty = true
	}
}

func (e *explorer) syncPosition(now float64) {
	if e.playerID == 0 || now-e.lastSend < 70 {
		return
	}
	feet := e.body.feet
	p := avatar{ID: e.playerID, X: feet.x, Y: feet.y, Z: feet.z, Yaw: e.camera.yaw, Pitch: e.camera.pitch}
	if p == e.lastSent {
		return
	}
	e.lastSent = p
	e.lastSend = now
	e.sequence++
	e.send(action{Type: "position", Sequence: e.sequence, Position: p})
}

func (e *explorer) send(command action) {
	if e.playerID == 0 {
		return
	}
	command.ID, command.Token = e.playerID, e.token
	payload, err := json.Marshal(command)
	if err != nil {
		return
	}
	js.Global().Call("fetch", e.endpoint, map[string]any{
		"method": "POST", "body": string(payload),
		"headers": map[string]any{"Content-Type": "application/json"},
	}).Call("catch", js.Global().Get("Boolean"))
}
