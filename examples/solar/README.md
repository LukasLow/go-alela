# Unser Sonnensystem in 3D

The Go port follows the Rust Solar website. The home page is a perspective
orrery. Each route from `/p/sonne` to `/p/neptun` has its own close-up and German
reference data. Saturn and Uranus have inclined rings. The close-ups show
the same modeled moons and orbits as the Rust website.

```sh
go run ./examples/solar
```

Open `http://127.0.0.1:8801`. Drag or use the arrow keys to rotate the scene.
Use the mouse wheel or +/− to zoom. Select a body in the orrery or follow a card
to open its page. The mass controls step by 10 kg between 10 and 500 kg and
reset on navigation. Weight and the truncated SHA-256 mission fingerprint use
the same calculations as the Rust example.

Every page uses the same Go WASM binary. The renderer projects orbital planes
and sorts bodies by camera depth before compositing them on a Canvas 2D
surface. Close-up globes use procedural textures mapped to a rotating sphere.
Positions, speeds, body sizes and atmospheres are illustrative.

```sh
go test ./examples/solar/...
go run ./cmd/alela check examples/solar
```
