# Alela Blockworld

Run the browser example from the repository root.

```sh
go run ./cmd/alela run examples/blockworld
```

Open http://127.0.0.1:8080. Open the same world in a second tab to see each
player's block avatar, movement, builds, and resets. The four named biomes
recreate the reference landmarks, materials, and sky palettes. A world number
selects a separate in-memory instance with distinct seed accents.

Click the view to lock the mouse, use WASD to walk, and press Space to jump.
Arrow keys also turn and tilt the camera. Aim at a nearby block, then use left
click to remove it or right click or F to place one. Choose a material with
1–6, the scroll wheel, or the palette. Press Escape to release the pointer.
On touch screens, drag to look and hold a direction to move.

The Go server streams world updates over SSE. A tab's player is removed when
its stream disconnects. Live worlds reset when the server restarts. The
software renderer adapts its motion resolution and refines the idle view in
small batches.

```sh
go test ./examples/blockworld/...
go run ./cmd/alela check examples/blockworld
```
