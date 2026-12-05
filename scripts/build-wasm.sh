#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
goroot=$(go env GOROOT)
shim="$goroot/lib/wasm/wasm_exec.js"
if [ ! -f "$shim" ]; then
    shim="$goroot/misc/wasm/wasm_exec.js"
fi

mkdir -p dist
GOOS=js GOARCH=wasm go build -o dist/rista.wasm ./cmd/rista-wasm
cp "$shim" dist/wasm_exec.js
cp web/index.html web/app.mjs web/wasm.mjs dist/
