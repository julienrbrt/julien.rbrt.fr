// Runs Go WebAssembly test binaries under Node. `go test` runs each test binary
// from its package directory, so the path must be absolute:
//
// 	GOOS=js GOARCH=wasm go test -exec="node $(pwd)/scripts/wasmtest.js" ./...
//
// Vecty refuses to start without a `document` global. These tests never touch
// the DOM, so an empty stub is enough. The binary itself is run by the Node
// launcher shipped in GOROOT.
"use strict";

globalThis.document = {};

const goroot = require("child_process")
	.execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" })
	.trim();

require(`${goroot}/lib/wasm/wasm_exec_node.js`);
