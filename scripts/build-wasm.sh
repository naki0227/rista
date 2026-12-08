#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
if [ "$#" -gt 1 ]; then
    echo "Usage: sh scripts/build-wasm.sh [go|tinygo]" >&2
    exit 2
fi

case "${1-tinygo}" in
    go)
        out=dist-go
        edition='標準 Go 版'
        other_edition='TinyGo 版'
        other_host=rista-wasm.enludus.com
        goroot=$(go env GOROOT)
        shim="$goroot/lib/wasm/wasm_exec.js"
        if [ ! -f "$shim" ]; then
            shim="$goroot/misc/wasm/wasm_exec.js"
        fi
        mkdir -p "$out"
        GOOS=js GOARCH=wasm go build -o "$out/rista.wasm" ./cmd/rista-wasm
        ;;
    tinygo)
        out=dist
        edition='TinyGo 版'
        other_edition='標準 Go 版'
        other_host=rista-wasm-go.enludus.com
        tinygoroot=$(tinygo env TINYGOROOT)
        shim="$tinygoroot/targets/wasm_exec.js"
        mkdir -p "$out"
        # Goroutine stacks do not grow in TinyGo (64 KB by default for wasm).
        # The parser, the checker and the compilers recurse over the syntax
        # tree: at the nesting limit (internal/syntax maxDepth) they need
        # 256-512 KB, and 2 MB holds about eight times that nesting. A
        # running program does not recurse (docs/adr/0011-stack-machine.md).
        # The file size is unchanged.
        tinygo build -target wasm -opt z -no-debug -stack-size 2MB -o "$out/rista.wasm" ./cmd/rista-wasm
        ;;
    *)
        echo "Usage: sh scripts/build-wasm.sh [go|tinygo]" >&2
        exit 2
        ;;
esac

cp "$shim" "$out/wasm_exec.js"
cp web/app.mjs web/examples.mjs web/wasm.mjs web/recycle.mjs web/circle.mjs web/geometry.mjs web/layout.mjs web/packs.mjs web/dictionary.mjs web/style.css "$out/"
# The 辞書 panel reads dist/packs/<id>.json, made from packs/*.tsv on the host (ADR 0016, 決定 8).
# The dictionaries stay out of the WASM.
rm -rf "$out/packs"
go run ./tools/packgen -data packs -dict "$out/packs"
sed -e "s/@EDITION@/$edition/g" \
    -e "s/@OTHER_EDITION@/$other_edition/g" \
    -e "s/@OTHER_HOST@/$other_host/g" web/index.html > "$out/index.html"
