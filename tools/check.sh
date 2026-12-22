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
# The evaluation of misrecognition is host-only, and its gate is only in a WASM of its own (ADR 0020): the page's main WASM never imports them.
# The list is taken first, so that a failing go list stops the check (sh has no pipefail).
wasm_deps=$(GOOS=js GOARCH=wasm go list -deps ./cmd/rista-wasm)
if printf '%s\n' "$wasm_deps" | grep -qE 'internal/(recogeval|recoggate|recogstroke)'; then
    echo 'cmd/rista-wasm imports internal/recogeval, internal/recoggate or internal/recogstroke' >&2
    exit 1
fi
# The WASM of the gate (tag ristarecognize) has the gate and the recognizer of pen strokes, and neither its evaluation nor anything that runs a program.
recognize_deps=$(GOOS=js GOARCH=wasm go list -tags ristarecognize -deps ./cmd/rista-wasm)
if printf '%s\n' "$recognize_deps" | grep -qE 'internal/(recogeval|recoggate/drawtest|compiler|interp|cppgen|circlefile)$|^encoding/json$'; then
    echo 'cmd/rista-wasm with the tag ristarecognize imports more than the recognizer and the gate' >&2
    exit 1
fi
printf '%s\n' "$recognize_deps" | grep -q 'internal/recoggate$'
printf '%s\n' "$recognize_deps" | grep -q 'internal/recogstroke$'
# The magic-circle file is host-only too (ADR 0017, 決定 5): encoding/json is not in the page's WASM.
if printf '%s\n' "$wasm_deps" | grep -qE 'internal/circlefile|^encoding/json$'; then
    echo 'cmd/rista-wasm imports internal/circlefile or encoding/json' >&2
    exit 1
fi
# The core of the step debugger (ADR 0018) is built only with the tag ristadebug.
# A run that never pauses again hangs inside one Step, so these tests have a deadline of their own.
go vet -tags ristadebug ./...
go test -timeout 5m -tags ristadebug ./internal/...
CGO_ENABLED=1 go test -timeout 5m -race -tags ristadebug ./internal/interp/...
GOOS=js GOARCH=wasm go vet ./...
GOOS=js GOARCH=wasm go vet -tags ristadebug ./...
GOOS=js GOARCH=wasm go vet -tags ristarecognize ./cmd/rista-wasm
# The pacer of the TinyGo build (ADR 0014) is tested in the runtime that it is for; so are the
# sessions of the step debugger, which restart its count at every Step (ADR 0018), and the in-place
# append to a String, which writes through unsafe (ADR 0022). The tests that read the examples
# cannot run there: the WASM has no files.
tinygo test -target wasm -opt z -stack-size 2MB ./internal/pace
tinygo test -target wasm -opt z -stack-size 2MB -tags ristadebug \
    -run 'TestDebugPausesDoNotPace|TestDebugStepAfterDone|TestDebugFramesDepth|TestDebugScopes|TestDebugStackInvariant|TestDebugLimitsMidStep|TestDebugRestartDeterminism|TestDebugTraceGolden|TestShow|TestAppend|TestDebugAppend|TestDebugStepOverGolden|TestDebugStepOverEdges|TestDebugFollowDeep' \
    ./internal/interp

sh -n scripts/build-wasm.sh
sh -n scripts/check-cpp.sh
sh -n scripts/check-browser.sh
sh -n scripts/check-release-guard.sh
# A build for publishing refuses a revision that is +dirty or unknown (ADR 0019, question 2).
sh scripts/check-release-guard.sh
node --check web/app.mjs && node --check web/examples.mjs
node --check web/wasm.mjs
node --check web/recycle.mjs
node --check web/circle.mjs
node --check web/arc.mjs && node --check web/preview.mjs
node --check web/geometry.mjs
node --check web/layout.mjs
node --check web/packs.mjs
node --check web/dictionary.mjs
node --check web/debug/session.mjs
node --check web/debug/view.mjs
node --check web/debug/locate.mjs
for f in web/recognize/*.mjs; do node --check "$f"; done
node --check scripts/check-page.mjs
node --check scripts/check-page-recycle.mjs
node scripts/check-page.mjs
node --check scripts/check-wasm.mjs
node --check scripts/check-wasm-collector.mjs
node --check scripts/check-wasm-nodes.mjs
node --check scripts/check-wasm-packs.mjs
node --check scripts/check-wasm-recycle.mjs
node --check scripts/check-dictionary.mjs
node --check scripts/check-page-browser.mjs
node --check scripts/check-debug-browser.mjs
node --check scripts/serve-dist.mjs
node --check scripts/check-circle-invariance.mjs
node --check scripts/check-editor.mjs
node --check scripts/check-editor-screen.mjs
node --check scripts/check-editor-file.mjs
node --check scripts/check-editor-rects.mjs
node --check scripts/check-editor-browser.mjs
node --check scripts/check-palette.mjs
node --check scripts/check-arc.mjs && node --check scripts/check-arc-browser.mjs
node --check scripts/check-palette-browser.mjs
node --check scripts/check-recognize-screen.mjs
node --check scripts/check-recognize-browser.mjs
node --check scripts/check-recognize-care.mjs
node --check scripts/recognize-page.mjs
node --check scripts/stroke-samples.mjs
node --check scripts/check-draw.mjs
node --check scripts/limited.mjs
node --check scripts/check-draw-browser.mjs
node --check scripts/check-draw-care.mjs
node --check scripts/check-draw-confirm.mjs
node --check scripts/check-draw-double.mjs
node --check scripts/check-draw-pen.mjs
node --check scripts/draw-page.mjs
node --check scripts/browser-engine.mjs
for f in web/editor/*.mjs; do node --check "$f"; done
node --check scripts/check-recog-layout.mjs
# internal/recogeval lays trees out with a Go copy of web/layout.mjs; both must give the coordinates of its golden file.
node scripts/check-recog-layout.mjs

sh scripts/build-wasm.sh
sh scripts/build-wasm.sh go
node scripts/check-wasm.mjs
node --check scripts/check-wasm-stack.mjs
# TinyGo does not catch an overflow of the goroutine stack in time, so its size (stack_size in
# scripts/build-wasm.sh) is checked by measurement: a build with the tag ristastack reports how
# much stack each call used, and the deepest programs at the nesting limit must use at most half
# (docs/adr/0011-stack-machine.md, 「スタックの大きさの見直し」).
# stack_of NAME prints the size that NAME has in scripts/build-wasm.sh, in bytes.
stack_of() {
    size=$(sed -n "s/^$1=\([0-9][0-9]*[KM]B\)\$/\1/p" scripts/build-wasm.sh)
    case "$size" in
        *KB) echo $((${size%KB} * 1024)) ;;
        *MB) echo $((${size%MB} * 1024 * 1024)) ;;
        *)
            echo "cannot read $1 (a whole number of KB or MB) from scripts/build-wasm.sh" >&2
            return 1
            ;;
    esac
}
stack_bytes=$(stack_of stack_size)
recognize_stack_bytes=$(stack_of recognize_stack_size)
rm -rf dist-stack
sh scripts/build-wasm.sh stack
node scripts/check-wasm-stack.mjs dist-stack "$stack_bytes"
node --check scripts/check-recognize-wasm.mjs
node scripts/check-recognize-wasm.mjs --stack dist-stack "$recognize_stack_bytes"
# The size of the main TinyGo WASM is reported, not checked: the owner has not set a budget (ADR 0018,
# questions 1 and 8), and a fixed number would fail every PR when Go (GO_VERSION floats over patch
# releases) or another merged change moves it. Work logs record the size before and after a change.
echo "dist/rista.wasm: $(wc -c < dist/rista.wasm) bytes (TinyGo $(tinygo version | cut -d' ' -f3), $(go env GOVERSION))"
# The step debugger (ADR 0018, 段階 2) is a separate WASM in each build. The page's builds must not register its
# functions, and both debug builds must step the same programs through the same states. Its sizes and the
# times of one step and of 10,000 steps are reported, not checked.
echo "dist/rista-debug.wasm: $(wc -c < dist/rista-debug.wasm) bytes; dist-go/rista-debug.wasm: $(wc -c < dist-go/rista-debug.wasm) bytes"
node --check scripts/check-debug-wasm.mjs
node scripts/check-debug-wasm.mjs dist dist-go
# The gate for recognized drawings (ADR 0020, 段階 2) is a separate WASM too: both builds must give the verdicts
# of the host's gate on the same readings. Its size is reported, not checked.
echo "dist/rista-recognize.wasm: $(wc -c < dist/rista-recognize.wasm) bytes; dist-go/rista-recognize.wasm: $(wc -c < dist-go/rista-recognize.wasm) bytes"
node scripts/check-recognize-wasm.mjs dist dist-go
node scripts/check-dictionary.mjs dist dist-go
# Moving, scaling and turning a drawn circle keeps its meaning; the page geometry agrees with Go (ADR 0017).
node scripts/check-circle-invariance.mjs dist dist-go
node scripts/check-editor.mjs dist
node scripts/check-editor-screen.mjs dist
node scripts/check-editor-file.mjs dist
node scripts/check-editor-rects.mjs dist
node scripts/check-palette.mjs dist
# The texts along the rings (ADR 0017, 2026-12-22): they end before the next anchor, and making room keeps the program.
node scripts/check-arc.mjs dist
# The state of the confirmation screen (ADR 0020, 段階 2): nothing runs before every element is confirmed.
node scripts/check-recognize-screen.mjs dist
# Drawing by hand (段階 3): nothing goes on while a line is not read or a text is blank.
# It hung once in CI (docs/work-logs/2026-12-22-draw-to-run.md): after 120 s, some 30 times what it takes, it fails and tells where.
node scripts/limited.mjs 120 scripts/check-draw.mjs dist
# The page in a browser needs Playwright and Chromium, which the repository root does not install; without
# them the check says it was skipped and never that it ran (RISTA_REQUIRE_BROWSER=1 makes it fail). CI runs
# it, also in Firefox and WebKit (RISTA_BROWSERS), in the jobs "Browser E2E" with the Playwright of tools/e2e
# (docs/adr/0023-ci-browser-and-platforms.md).
sh scripts/check-browser.sh dist dist-go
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
# The page names the commit it was built from (ADR 0019), and no placeholder is left.
for page in dist/index.html dist-go/index.html; do
    grep -Eq '<code id="revision">([0-9a-f]{12}(\+dirty)?|unknown)</code>' "$page"
    if grep -q '@[A-Z_]*@' "$page"; then
        echo "$page: a placeholder was not filled" >&2
        exit 1
    fi
done
grep -qF '<form id="circle-program">' dist/index.html
grep -qF '<form id="circle-program">' dist-go/index.html
grep -qF '<svg id="circle-preview"' dist/index.html
test -f dist/style.css && test -f dist/layout.mjs && test -f dist/arc.mjs && test -f dist-go/arc.mjs && test -f dist/geometry.mjs && test -f dist-go/geometry.mjs
test -f dist/recycle.mjs && test -f dist-go/recycle.mjs
test -f dist/packs.mjs && test -f dist/dictionary.mjs && test -f dist-go/packs.mjs && test -f dist-go/dictionary.mjs
# The step debugger's page (ADR 0018, 段階 3) and the WASM it loads, and the gate with its loader, in both builds.
for d in dist dist-go; do
    for f in debug/session.mjs debug/view.mjs debug/locate.mjs rista-debug.wasm recognize/gate.mjs recognize/order.mjs recognize/draft.mjs recognize/drawing.mjs recognize/row.mjs recognize/samples.mjs recognize/view.mjs recognize/panel.mjs recognize/draw.mjs recognize/items.mjs recognize/found.mjs recognize/strokes.mjs recognize/paper.mjs recognize/pen.mjs rista-recognize.wasm; do
        test -f "$d/$f" || { echo "$d/$f is missing" >&2; exit 1; }
    done
done
grep -qF '<section class="panel debug"' dist/index.html
