package routes

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestBiomeLandmarks(t *testing.T) {
	for biome, landmark := range []voxel{{-4, 4, -1, 6}, {1, 6, -7, 6}, {0, 6, -7, 5}, {0, 7, -6, 6}} {
		a, b := makeTerrain(int64(biome+1), biome), makeTerrain(int64(biome+1), biome)
		index, _ := blockIndex(landmark.X, landmark.Y, landmark.Z)
		if a[index] != landmark.Kind || !bytes.Equal(a, b) {
			t.Fatalf("invalid landmark or seed for biome %d", biome)
		}
	}
}

func TestSharedWorldStreamAndIsolation(t *testing.T) {
	t.Cleanup(func() {
		worlds.Lock()
		delete(worlds.items, 701)
		delete(worlds.items, 702)
		worlds.Unlock()
	})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/world", worldEvents)
	mux.HandleFunc("POST /api/world", applyWorldAction)
	server := httptest.NewServer(mux)
	defer server.Close()
	client := &http.Client{Timeout: 4 * time.Second}
	type stream struct {
		url      string
		response *http.Response
		reader   *bufio.Scanner
	}
	join := func(id int) stream {
		address := fmt.Sprintf("%s/api/world?world=%d", server.URL, id)
		response, err := client.Get(address)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { response.Body.Close() })
		if response.StatusCode != 200 {
			t.Fatal(response.Status)
		}
		return stream{address, response, bufio.NewScanner(response.Body)}
	}
	read := func(s stream, until func(state) bool) state {
		for s.reader.Scan() {
			line := s.reader.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			var received state
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &received); err != nil {
				t.Fatal(err)
			}
			if until(received) {
				return received
			}
		}
		t.Fatalf("stream ended: %v", s.reader.Err())
		return state{}
	}
	post := func(s stream, a worldAction, want int) {
		payload, _ := json.Marshal(a)
		response, err := client.Post(s.url, "application/json", bytes.NewReader(payload))
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != want {
			t.Fatalf("action %q: status %d, want %d", a.Type, response.StatusCode, want)
		}
	}
	a := join(701)
	defer a.response.Body.Close()
	first := read(a, func(s state) bool { return len(s.Players) == 1 })
	b := join(701)
	defer b.response.Body.Close()
	second := read(b, func(s state) bool { return len(s.Players) == 2 })
	if first.Self == second.Self || first.Token == second.Token {
		t.Fatal("players share an identity")
	}
	other := join(702)
	defer other.response.Body.Close()
	read(other, func(s state) bool { return len(s.Players) == 1 })
	block := voxel{0, 2, 4, 6}
	post(a, worldAction{ID: first.Self, Token: second.Token, Type: "edit", Block: block}, 409)
	post(a, worldAction{ID: first.Self, Token: first.Token, Type: "edit", Block: block}, 204)
	index, _ := blockIndex(block.X, block.Y, block.Z)
	read(b, func(s state) bool { return len(s.Blocks) > index && s.Blocks[index] == 6 })
	isolated := worldByID(702, false)
	isolated.mu.Lock()
	if isolated.blocks[index] == 6 {
		t.Error("edit leaked to the other world")
	}
	isolated.mu.Unlock()
	post(a, worldAction{ID: first.Self, Token: first.Token, Type: "position", Sequence: 1, Position: pose{X: 1, Y: 2, Z: 5}}, 204)
	read(b, func(s state) bool {
		for _, p := range s.Players {
			if p.ID == first.Self && p.X == 1 {
				return true
			}
		}
		return false
	})
	post(a, worldAction{ID: first.Self, Token: first.Token, Type: "edit", Block: voxel{0, 0, 4, 0}}, 400)
	post(a, worldAction{ID: first.Self, Token: first.Token, Type: "reset"}, 204)
	read(b, func(s state) bool { return len(s.Blocks) > index && s.Blocks[index] == 0 })
	a.response.Body.Close()
	read(b, func(s state) bool { return len(s.Players) == 1 })
}
