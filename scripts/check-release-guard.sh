#!/bin/sh
# Checks the guard of scripts/build-wasm.sh --release (ADR 0019, question 2): a build for publishing
# fails when the revision is "+dirty" or unknown, and the default build still only marks it.
# It runs the real script in a small repository of its own, with stand-ins for tinygo and go, so it
# does not depend on the state of this working tree and takes about a second.
set -eu

cd "$(dirname "$0")/.."
root=$PWD
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' HUP INT TERM
# git must not find a repository above the temporary directory, nor use the caller's.
GIT_CEILING_DIRECTORIES=$tmp
export GIT_CEILING_DIRECTORIES
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE

mkdir -p "$tmp/bin" "$tmp/tinygoroot/targets" "$tmp/repo/scripts"
echo shim > "$tmp/tinygoroot/targets/wasm_exec.js"
cat > "$tmp/bin/tinygo" <<'EOF'
#!/bin/sh
# "tinygo env TINYGOROOT" and "tinygo build ... -o FILE ...". CHANGE_DURING_BUILD names a file to write.
if [ "$1" = env ]; then
    echo "$STUB_ROOT/tinygoroot"
    exit 0
fi
while [ "$1" != -o ]; do shift; done
echo wasm > "$2"
if [ -n "${CHANGE_DURING_BUILD-}" ]; then echo late > "$CHANGE_DURING_BUILD"; fi
EOF
cat > "$tmp/bin/go" <<'EOF'
#!/bin/sh
# Only "go run ./tools/packgen ..." is reached in the TinyGo build; it needs no output here.
[ "$1" = run ]
EOF
chmod +x "$tmp/bin/tinygo" "$tmp/bin/go"
STUB_ROOT=$tmp
PATH=$tmp/bin:$PATH
export STUB_ROOT PATH

cp "$root/scripts/build-wasm.sh" "$tmp/repo/scripts/"
cp -R "$root/web" "$tmp/repo/web"
printf '/dist/\n/dist-go/\n' > "$tmp/repo/.gitignore"
cd "$tmp/repo"

fail() {
    echo "release guard: $1" >&2
    cat "$tmp/log" >&2
    exit 1
}
# refused NAME REVISION: the release build must exit with 1 and name the revision.
refused() {
    status=0
    sh scripts/build-wasm.sh --release > "$tmp/log" 2>&1 || status=$?
    [ "$status" -eq 1 ] || fail "$1: exit status $status, want 1"
    grep -qF "the revision is $2;" "$tmp/log" || fail "$1: the message does not name $2"
}
# built REVISION [ARG]: the build must pass and the page must show the revision.
built() {
    want=$1
    shift
    sh scripts/build-wasm.sh "$@" > "$tmp/log" 2>&1 || fail "build $*: failed"
    grep -qF "<code id=\"revision\">$want</code>" dist/index.html || fail "build $*: the page does not show $want"
}

# Outside git: no revision to name.
refused 'outside git' unknown
[ ! -e dist ] || fail 'outside git: a refused build wrote dist'
built unknown

git init -q .
git add .
git -c user.name=test -c user.email= -c commit.gpgsign=false -c core.hooksPath=/dev/null commit -q -m test
rev=$(git rev-parse --short=12 HEAD)

# A clean commit; files of an older build do not stay.
echo old > dist/old.mjs
built "$rev" --release
[ ! -e dist/old.mjs ] || fail 'clean: a file of an older build stayed in dist'
built "$rev" --release tinygo
built "$rev"

# An untracked file, then a changed file.
rm -rf dist
echo new > web/untracked.mjs
refused 'untracked file' "$rev+dirty"
[ ! -e dist ] || fail 'untracked file: a refused build wrote dist'
rm web/untracked.mjs
echo '/* change */' >> web/style.css
refused 'changed file' "$rev+dirty"
built "$rev+dirty"
git checkout -q -- web/style.css

# A change while the build runs, and a git status that fails.
rm -rf dist
CHANGE_DURING_BUILD=web/late.mjs
export CHANGE_DURING_BUILD
refused 'change during the build' "$rev+dirty"
[ ! -e dist/index.html ] || fail 'change during the build: index.html was written'
unset CHANGE_DURING_BUILD
rm web/late.mjs
cp .git/index "$tmp/index"
echo broken > .git/index
refused 'git status fails' unknown
cp "$tmp/index" .git/index

# The build that measures the stack is never published.
status=0
sh scripts/build-wasm.sh --release stack > "$tmp/log" 2>&1 || status=$?
[ "$status" -eq 2 ] || fail "--release stack: exit status $status, want 2"

echo 'release guard: a build for publishing is refused when dirty, unknown or changed during the build'
