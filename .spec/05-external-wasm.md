# External WebAssembly projects

Use this convention for a module that owns its own compiler, tests, lockfile or language runtime. Small Go-only page integrations can keep using the built-in Go WASM loader.

## Contract

```text
alela/external/digest/
  Makefile
  go.mod
  main.go
  loader.mjs
  .out/
    digest.wasm
    digest.mjs
```

Declare a dependency in the rendering page or component using a static ES module script.

```html
<script type="module" src="/_alela/external/digest.mjs"></script>
<script type="module" src="/static/checksum.mjs"></script>
```

In alela/static/www/checksum.mjs use the [Go example](../examples/external/digest/loader.mjs) as follows.

```js
import init from '/_alela/external/digest.mjs';
const sha256 = await init();
console.log(sha256('abc'));
```

The first script declares the asset and enables WebAssembly compilation in the response CSP. The browser evaluates a module once per URL. Initialization is explicit. The compiler does not inspect arbitrary JavaScript imports. Use the same literal path in both places. The module name must use ASCII letters, digits, hyphens or underscores.

For each statically imported name, the project bundler invokes `make wasm` once per bundle in alela/external/NAME. The project owns incremental compilation. The build must exit successfully and produce a regular .out/NAME.wasm with a WebAssembly v1 header. An optional .out/NAME.mjs supplies a runtime or bindings. Without it Alela generates an async default function accepting a WebAssembly imports object and returning raw exports. Modules with runtime-specific imports need a matching adapter. JavaScript glue must reference NAME.wasm in the same directory.

The bundler copies only these two outputs to importing sites. All compiled components of a site count, even if a particular request does not render them. No source tree, auxiliary files or other .out artifacts are published. WASM is compressed at build time and served as application/wasm. The generated Go binary is self-contained. No Make or Rust installation is needed for serving.

## CI and trust

Use trusted checkouts, pin toolchains and dependencies, install build prerequisites before running the CLI, and run independent module tests. For example copy [digest](../examples/external/digest) to alela/external/digest and run the following in the application root.

```sh
make -C alela/external/digest wasm
alela check --strict .
alela build .
go test ./...
```

Builds, including check and dev, execute project code with the build user's permissions. Never run untrusted Makefiles with CI secrets. The header test is a packaging check, not full bytecode validation. Exercise the actual browser ABI and verify failures. WebAssembly does not protect keys from compromised host JavaScript. Keep secrets and unneeded exports out of browser-facing code. Do not mix multiple Go runtime versions in one page.
