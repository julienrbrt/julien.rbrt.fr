build:
	GOOS=js GOARCH=wasm go build -o public/main.wasm ./cmd/render

test:
	GOOS=js GOARCH=wasm go test -exec="node $(CURDIR)/scripts/wasmtest.js" ./...

.PHONY: build test
