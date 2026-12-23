package routes

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type pose struct {
	ID                  int
	X, Y, Z, Yaw, Pitch float64
	Material            byte
}

type state struct {
	Self    int
	Token   string
	Players []pose
	Blocks  []byte `json:",omitempty"`
	Count   int
	Event   string
}

type player struct {
	pose
	changed  chan struct{}
	token    string
	sequence int
}

type instance struct {
	mu            sync.Mutex
	id            int64
	biome         int
	tag           string
	blocks        []byte
	revision      uint64
	count, nextID int
	players       map[int]*player
	event         string
}

var worlds = struct {
	sync.Mutex
	items map[int64]*instance
}{items: make(map[int64]*instance)}

func requestedWorld(r *http.Request) (int64, error) {
	value := r.URL.Query().Get("world")
	if value == "" {
		return 1, nil
	}
	return strconv.ParseInt(value, 10, 64)
}

func worldByID(id int64, create bool) *instance {
	worlds.Lock()
	defer worlds.Unlock()
	if world := worlds.items[id]; world != nil || !create {
		return world
	}
	if len(worlds.items) >= 256 {
		return nil
	}
	biome := int((id%4 + 3) % 4)
	if biome < 0 {
		biome += 4
	}
	world := &instance{id: id, biome: biome, tag: fmt.Sprintf("srv-%d-#%d", id, len(worlds.items)+1), players: make(map[int]*player)}
	world.reset()
	worlds.items[id] = world
	return world
}

func (w *instance) reset() {
	w.blocks = makeTerrain(w.id, w.biome)
	w.revision++
	w.count = 0
	for _, kind := range w.blocks[2*width*width:] {
		if kind != 0 {
			w.count++
		}
	}
	w.event = fmt.Sprintf("Welt #%d zurückgesetzt", w.id)
}

func (w *instance) changed() {
	for _, p := range w.players {
		select {
		case p.changed <- struct{}{}:
		default:
		}
	}
}

func (w *instance) snapshot(id int, revision uint64) (state, uint64) {
	out := state{Self: id, Token: w.players[id].token, Count: w.count, Event: w.event, Players: make([]pose, 0, len(w.players))}
	for _, p := range w.players {
		out.Players = append(out.Players, p.pose)
	}
	if revision != w.revision {
		out.Blocks = append([]byte(nil), w.blocks...)
	}
	return out, w.revision
}

func worldEvents(response http.ResponseWriter, request *http.Request) {
	if request.Method == http.MethodHead {
		response.Header().Set("Content-Type", "text/event-stream")
		return
	}
	id, err := requestedWorld(request)
	if err != nil {
		http.Error(response, "Ungültige Welt", 400)
		return
	}
	w := worldByID(id, true)
	if w == nil {
		http.Error(response, "Welt-Limit erreicht", 503)
		return
	}
	flusher, ok := response.(http.Flusher)
	if !ok {
		http.Error(response, "Streaming unavailable", 500)
		return
	}
	w.mu.Lock()
	if len(w.players) >= 24 {
		w.mu.Unlock()
		http.Error(response, "Welt ist voll", 503)
		return
	}
	w.nextID++
	n := w.nextID
	spawns := [...]pose{{X: .5, Z: 5.5}, {X: 1.5, Z: 1.5, Yaw: math.Pi}, {X: -2.5, Z: 2.5, Yaw: .65}, {X: 3.5, Z: 3.5, Yaw: -.75}, {X: -1.5, Z: -1.5, Yaw: math.Pi - .3}, {X: 2.5, Z: 5.5, Yaw: -.25}}
	p := &player{pose: spawns[(n-1)%len(spawns)], changed: make(chan struct{}, 1), token: rand.Text()}
	p.ID, p.Y, p.Pitch, p.Material = n, 2, -.06, 2
	for y := 2; y <= 3; y++ {
		index, _ := blockIndex(int(math.Floor(p.X)), y, int(math.Floor(p.Z)))
		if w.blocks[index] != 0 {
			w.blocks[index] = 0
			w.count--
			w.revision++
		}
	}
	w.players[n] = p
	w.event = fmt.Sprintf("Spieler #%d betritt Welt #%d", n, id)
	w.changed()
	w.mu.Unlock()
	defer func() {
		w.mu.Lock()
		delete(w.players, n)
		w.event = fmt.Sprintf("Spieler #%d hat Welt #%d verlassen", n, id)
		w.changed()
		w.mu.Unlock()
	}()
	response.Header().Set("Content-Type", "text/event-stream")
	response.Header().Set("Cache-Control", "no-store")
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	var revision uint64
	for {
		select {
		case <-request.Context().Done():
			return
		case <-tick.C:
			if _, err := fmt.Fprint(response, ": keepalive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		case <-p.changed:
			w.mu.Lock()
			snapshot, next := w.snapshot(n, revision)
			w.mu.Unlock()
			revision = next
			data, err := json.Marshal(snapshot)
			if err != nil {
				return
			}
			if _, err = fmt.Fprintf(response, "data: %s\n\n", data); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

type worldAction struct {
	ID       int
	Token    string
	Sequence int
	Type     string
	Position pose
	Block    voxel
}

func applyWorldAction(response http.ResponseWriter, request *http.Request) {
	if origin := request.Header.Get("Sec-Fetch-Site"); origin != "" && origin != "same-origin" && origin != "none" {
		http.Error(response, "Cross-origin request", 403)
		return
	}
	id, err := requestedWorld(request)
	if err != nil {
		http.Error(response, "Ungültige Welt", 400)
		return
	}
	w := worldByID(id, false)
	if w == nil {
		http.NotFound(response, request)
		return
	}
	var action worldAction
	if err = json.NewDecoder(http.MaxBytesReader(response, request.Body, 2048)).Decode(&action); err != nil {
		http.Error(response, "Invalid action", 400)
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	p := w.players[action.ID]
	if p == nil || p.token != action.Token {
		http.Error(response, "Spieler nicht online", 409)
		return
	}
	if !w.apply(action, p) {
		http.Error(response, "Ungültige Aktion", 400)
		return
	}
	w.changed()
	response.WriteHeader(204)
}

func (w *instance) apply(action worldAction, p *player) bool {
	switch action.Type {
	case "position":
		pos := action.Position
		if math.Abs(pos.X) > 15.8 || math.Abs(pos.Z) > 15.8 || pos.Y < 0 || pos.Y > height+3 || math.Abs(pos.Yaw) > 7 || math.Abs(pos.Pitch) > 1.5 {
			return false
		}
		if action.Sequence <= p.sequence {
			return true
		}
		p.sequence = action.Sequence
		pos.ID, pos.Material = p.ID, p.Material
		p.pose = pos
	case "edit":
		block := action.Block
		index, ok := blockIndex(block.X, block.Y, block.Z)
		if !ok || block.Y == 0 || block.Kind > 6 {
			return false
		}
		dx, dy, dz := p.X-float64(block.X)-.5, p.Y+1.62-float64(block.Y)-.5, p.Z-float64(block.Z)-.5
		if dx*dx+dy*dy+dz*dz > 64 {
			return false
		}
		old := w.blocks[index]
		if old == 0 && block.Kind == 0 || old != 0 && block.Kind != 0 {
			return false
		}
		if block.Kind != 0 {
			for _, player := range w.players {
				x, y, z := float64(block.X), float64(block.Y), float64(block.Z)
				if player.X+.28 > x && player.X-.28 < x+1 && player.Y+1.78 > y && player.Y < y+1 && player.Z+.28 > z && player.Z-.28 < z+1 {
					return false
				}
			}
		}
		if block.Y >= 2 {
			if block.Kind == 0 {
				w.count--
			} else {
				w.count++
			}
		}
		w.blocks[index] = block.Kind
		w.revision++
		if block.Kind == 0 {
			w.event = fmt.Sprintf("Spieler #%d baut %s bei (%d, %d, %d) ab", p.ID, materialNames[old], block.X, block.Y, block.Z)
		} else {
			w.event = fmt.Sprintf("Spieler #%d setzt %s bei (%d, %d, %d)", p.ID, materialNames[block.Kind], block.X, block.Y, block.Z)
		}
	case "material":
		kind := action.Block.Kind
		if kind < 1 || kind > 6 {
			return false
		}
		p.Material = kind
		w.event = fmt.Sprintf("Spieler #%d wählt %s", p.ID, materialNames[kind])
	case "reset":
		w.reset()
	default:
		return false
	}
	return true
}

var materialNames = [...]string{"Luft", "Gras", "Holz", "Stein", "Laub", "Kristall", "Gold", "Baumstamm", "Grundgestein"}

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			if _, err := requestedWorld(r); err != nil {
				http.Error(w, "Ungültige Welt-Nummer", 400)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
