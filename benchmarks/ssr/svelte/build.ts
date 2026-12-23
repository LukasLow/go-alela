import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { compile } from "svelte/compiler";

const source = readFileSync("src/App.svelte", "utf8");
const compiled = compile(source, {
  dev: false,
  filename: "src/App.svelte",
  generate: "server",
});

mkdirSync("build", { recursive: true });
writeFileSync("build/App.js", compiled.js.code);
console.log("built build/App.js");
