#!/bin/sh
set -eu

cd "$(dirname "$0")/.."

unformatted=$(gofmt -l cmd internal)
if [ -n "$unformatted" ]; then
    printf 'Run gofmt on:\n%s\n' "$unformatted" >&2
    exit 1
fi
go vet ./...
go test ./...
go build ./...
GOOS=js GOARCH=wasm go vet ./...
# The pacer of the TinyGo build (ADR 0014) is tested in the runtime that it is for.
tinygo test -target wasm -opt z -stack-size 2MB ./internal/pace

sh -n scripts/build-wasm.sh
sh -n scripts/check-cpp.sh
node --check web/app.mjs && node --check web/examples.mjs
node --check web/wasm.mjs
node --check web/circle.mjs
node --check web/layout.mjs
node --check scripts/check-wasm.mjs
node --check scripts/check-wasm-collector.mjs
node --check scripts/check-wasm-packs.mjs

sh scripts/build-wasm.sh
sh scripts/build-wasm.sh go
node scripts/check-wasm.mjs
# The page never generates C++. TinyGo drops the generator and its helper texts from the WASM as long as
# the tables of internal/cppgen are filled from constants; with one call in an initializer they stayed in.
if grep -q -e 'rista_overflow' -e 'rista_set_atLeast' -e 'rista_map_at' dist/rista.wasm; then
    echo 'dist/rista.wasm contains the C++ helpers of internal/cppgen' >&2
    exit 1
fi

tinygoroot=$(tinygo env TINYGOROOT)
cmp "$tinygoroot/targets/wasm_exec.js" dist/wasm_exec.js
goroot=$(go env GOROOT)
shim="$goroot/lib/wasm/wasm_exec.js"
if [ ! -f "$shim" ]; then
    shim="$goroot/misc/wasm/wasm_exec.js"
fi
cmp "$shim" dist-go/wasm_exec.js

grep -F '<title>Rista WASM 試作（TinyGo 版）</title>' dist/index.html
grep -F '<h1>Rista <span class="edition">WASM 試作（TinyGo 版）</span></h1>' dist/index.html
grep -F '<a href="https://rista-wasm-go.enludus.com/">標準 Go 版を試す</a>' dist/index.html
grep -F '<title>Rista WASM 試作（標準 Go 版）</title>' dist-go/index.html
grep -F '<h1>Rista <span class="edition">WASM 試作（標準 Go 版）</span></h1>' dist-go/index.html
grep -F '<a href="https://rista-wasm.enludus.com/">TinyGo 版を試す</a>' dist-go/index.html
grep -qF '<form id="circle-program">' dist/index.html
grep -qF '<form id="circle-program">' dist-go/index.html
grep -qF '<svg id="circle-preview"' dist/index.html
test -f dist/style.css && test -f dist/layout.mjs
