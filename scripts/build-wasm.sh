#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
if [ "$#" -gt 1 ]; then
    echo "Usage: sh scripts/build-wasm.sh [go|tinygo]" >&2
    exit 2
fi

case "${1-go}" in
    go)
        out=dist
        goroot=$(go env GOROOT)
        shim="$goroot/lib/wasm/wasm_exec.js"
        if [ ! -f "$shim" ]; then
            shim="$goroot/misc/wasm/wasm_exec.js"
        fi
        mkdir -p "$out"
        GOOS=js GOARCH=wasm go build -o "$out/rista.wasm" ./cmd/rista-wasm
        ;;
    tinygo)
        out=dist-tinygo
        tinygoroot=$(tinygo env TINYGOROOT)
        shim="$tinygoroot/targets/wasm_exec.js"
        mkdir -p "$out"
        tinygo build -target wasm -opt z -no-debug -o "$out/rista.wasm" ./cmd/rista-wasm
        ;;
    *)
        echo "Usage: sh scripts/build-wasm.sh [go|tinygo]" >&2
        exit 2
        ;;
esac

cp "$shim" "$out/wasm_exec.js"
cp web/app.mjs web/wasm.mjs "$out/"
if [ "$out" = dist-tinygo ]; then
    sed -e 's/Rista WASM 試作/Rista WASM 試作（TinyGo 版）/g' \
        -e '/<\/h1>/a\
    <p><a href="https://rista-wasm.enludus.com/">標準 Go 版を試す</a></p>
' web/index.html > "$out/index.html"
else
    cp web/index.html "$out/"
fi
