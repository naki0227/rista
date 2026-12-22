#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
usage='Usage: sh scripts/build-wasm.sh [--release] [go|tinygo|stack]'
# --release is for a build that will be published (docs/release-checklist.md; ADR 0019, question 2):
# it fails unless the page can name a clean commit, and it starts from an empty output directory.
release=no
if [ "${1-}" = --release ]; then
    release=yes
    shift
fi
if [ "$#" -gt 1 ] || { [ "$release" = yes ] && [ "${1-}" = stack ]; }; then
    echo "$usage" >&2
    exit 2
fi

# The flags of the TinyGo builds, kept in one place: the page's build (tinygo) and the build that
# measures its stack (stack) must not drift apart.
#
# Goroutine stacks do not grow in TinyGo (64 KB by default for wasm), and every call from the page
# gets a fresh one of stack_size. The parser, the checker and the compilers recurse over the syntax
# tree: at the nesting limit (internal/syntax maxDepth) the deepest call uses about 616 KB (one
# magic circle holding 200 nested calls), so 2 MB holds it 3.4 times. TinyGo does not catch an
# overflow in time, so tools/check.sh reads stack_size from this line (in KB or MB), measures the
# stack with the build "stack" and fails below twice (scripts/check-wasm-stack.mjs). A running
# program does not recurse; the file size does not depend on the stack size, but the memory and the
# time of each call grow with it (docs/adr/0011-stack-machine.md, 「スタックの大きさの見直し」).
stack_size=2MB
# The WASM for recognized drawings (rista-recognize.wasm: the recognizer of pen strokes and the gate) lowers a drawing from within a check, with
# larger frames: its deepest drawing (200 nested calls of a drawn function) uses about 1,058 KB, just
# over half of 2 MB. tools/check.sh measures it in the same way (scripts/check-recognize-wasm.mjs).
recognize_stack_size=3MB
tinygo_flags='-target wasm -opt z -no-debug'

# The commit the page is built from (ADR 0019: the version goes into index.html at build time, not
# into the WASM, so its size does not change). It is the commit itself, not a tag; "+dirty" marks
# uncommitted changes, untracked files included whatever status.showUntrackedFiles says. git does not
# report ignored files, so a build to publish also needs a fresh clone. Only [0-9a-f+dirty] reaches sed.
page_revision() {
    revision=$(git rev-parse --short=12 HEAD 2>/dev/null || true)
    if [ -z "$revision" ]; then
        revision=unknown
    elif ! changes=$(git status --porcelain --untracked-files=all 2>/dev/null); then
        # Whether there are changes is not known: a build to publish must not pass for a clean one.
        if [ "$release" = yes ]; then
            revision=unknown
        fi
    elif [ -n "$changes" ]; then
        revision="$revision+dirty"
    fi
    if [ "$release" = yes ]; then
        case "$revision" in
            unknown | *+dirty)
                echo "build-wasm.sh --release: the revision is $revision; build from a clean commit (git status)" >&2
                exit 1
                ;;
        esac
    fi
}
# Before the build, so that a refused release build writes nothing.
page_revision
started=$revision

mode=${1-tinygo}
if [ "$release" = yes ]; then
    # Files of an older build must not be published with this one.
    case "$mode" in
        go) rm -rf dist-go ;;
        tinygo) rm -rf dist ;;
    esac
fi
case "$mode" in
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
        # The step debugger (ADR 0018), loaded by the page only when it is used.
        GOOS=js GOARCH=wasm go build -tags ristadebug -o "$out/rista-debug.wasm" ./cmd/rista-wasm
        # The recognizer of pen strokes and its gate (ADR 0020), loaded by the page only when it is used.
        GOOS=js GOARCH=wasm go build -tags ristarecognize -o "$out/rista-recognize.wasm" ./cmd/rista-wasm
        ;;
    tinygo | stack)
        out=dist
        edition='TinyGo 版'
        other_edition='標準 Go 版'
        other_host=rista-wasm-go.enludus.com
        tinygoroot=$(tinygo env TINYGOROOT)
        shim="$tinygoroot/targets/wasm_exec.js"
        if [ "$mode" = stack ]; then
            # Not for the page: every call reports the stack it used (cmd/rista-wasm/stack_on.go).
            # Its own stack is larger than the 3 MB it paints.
            out=dist-stack
            mkdir -p "$out"
            # shellcheck disable=SC2086 # tinygo_flags is a list of flags.
            tinygo build $tinygo_flags -tags ristastack -stack-size 4MB -o "$out/rista.wasm" ./cmd/rista-wasm
            # shellcheck disable=SC2086 # tinygo_flags is a list of flags.
            tinygo build $tinygo_flags -tags 'ristastack ristarecognize' -stack-size 4MB -o "$out/rista-recognize.wasm" ./cmd/rista-wasm
        else
            mkdir -p "$out"
            # shellcheck disable=SC2086 # tinygo_flags is a list of flags.
            tinygo build $tinygo_flags -stack-size "$stack_size" -o "$out/rista.wasm" ./cmd/rista-wasm
            # The step debugger (ADR 0018): the same flags and the tag ristadebug. The main build above
            # does not have it; the page loads this one only when it is used.
            # shellcheck disable=SC2086 # tinygo_flags is a list of flags.
            tinygo build $tinygo_flags -tags ristadebug -stack-size "$stack_size" -o "$out/rista-debug.wasm" ./cmd/rista-wasm
            # The recognizer of pen strokes and its gate (ADR 0020): the same flags and the tag ristarecognize,
            # which has a main of its own without the interpreter. The page loads it only when it is used.
            # shellcheck disable=SC2086 # tinygo_flags is a list of flags.
            tinygo build $tinygo_flags -tags ristarecognize -stack-size "$recognize_stack_size" -o "$out/rista-recognize.wasm" ./cmd/rista-wasm
        fi
        ;;
    *)
        echo "$usage" >&2
        exit 2
        ;;
esac

cp "$shim" "$out/wasm_exec.js"
cp web/app.mjs web/examples.mjs web/wasm.mjs web/recycle.mjs web/circle.mjs web/geometry.mjs web/layout.mjs web/packs.mjs web/dictionary.mjs web/style.css "$out/"
# The step debugger's page modules (ADR 0018, 段階 3), imported by app.mjs from ./debug/.
mkdir -p "$out/debug"
cp web/debug/session.mjs web/debug/view.mjs web/debug/locate.mjs "$out/debug/"
# The confirmation screen and the loader of rista-recognize.wasm (ADR 0020, 段階 2).
mkdir -p "$out/recognize"
cp web/recognize/gate.mjs web/recognize/order.mjs web/recognize/draft.mjs web/recognize/drawing.mjs web/recognize/row.mjs web/recognize/samples.mjs web/recognize/view.mjs "$out/recognize/"
mkdir -p "$out/editor"
cp web/editor/structure.mjs web/editor/ops.mjs web/editor/history.mjs web/editor/place.mjs web/editor/words.mjs web/editor/view.mjs web/editor/file.mjs web/editor/rects.mjs web/editor/chosen.mjs web/editor/palette.mjs "$out/editor/"
# The 辞書 panel reads dist/packs/<id>.json, made from packs/*.tsv on the host (ADR 0016, 決定 8).
# The dictionaries stay out of the WASM.
rm -rf "$out/packs"
go run ./tools/packgen -data packs -dict "$out/packs"
# Again after the build: the sources, or the commit itself, may have changed while it ran.
page_revision
if [ "$release" = yes ] && [ "$revision" != "$started" ]; then
    echo "build-wasm.sh --release: the commit changed during the build from $started to $revision; build again" >&2
    exit 1
fi
sed -e "s/@EDITION@/$edition/g" \
    -e "s/@REVISION@/$revision/g" \
    -e "s/@OTHER_EDITION@/$other_edition/g" \
    -e "s/@OTHER_HOST@/$other_host/g" web/index.html > "$out/index.html"
