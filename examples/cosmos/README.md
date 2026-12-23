# Die Milchstraße in 3D

The Go port follows the Rust Cosmos website. It renders 16,000 stars,
four spiral arms, a central bulge, and colored nebulae with a Go software
renderer and a Canvas 2D framebuffer.

```sh
go run ./examples/cosmos
```

Open `http://127.0.0.1:8804`. Drag or use the arrow keys to rotate. Use the
mouse wheel or +/− to zoom. The star inspector cycles through five regions
and switches between light-years and parsecs. The `/about` page uses plain
HTML and CSS and keeps the strict CSP without a WASM allowance.

The renderer and inspector share the same Go WASM binary. Each animation
frame reuses its RGBA buffer and adds stars and nebula glows to a cached
backdrop. Rendering and unit conversion are tested natively.

```sh
go test ./examples/cosmos/...
go run ./cmd/alela check examples/cosmos
```
