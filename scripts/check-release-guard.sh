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

mkdir -p "$tmp/bin" "$tmp/TINYGOROOT/targets" "$tmp/GOROOT/lib/wasm" "$tmp/repo/scripts"
echo shim > "$tmp/TINYGOROOT/targets/wasm_exec.js"
echo shim > "$tmp/GOROOT/lib/wasm/wasm_exec.js"
cat > "$tmp/bin/tinygo" <<'EOF'
#!/bin/sh
# "tinygo env TINYGOROOT" and "tinygo build ... -o FILE ..."; the stand-in for go comes here too.
# CHANGE_DURING_BUILD names a file to write; COMMIT_DURING_BUILD=yes makes a commit.
if [ "$1" = env ]; then
    echo "$STUB_ROOT/$2"
    exit 0
fi
while [ "$1" != -o ]; do shift; done
echo wasm > "$2"
if [ -n "${CHANGE_DURING_BUILD-}" ]; then echo late > "$CHANGE_DURING_BUILD"; fi
if [ "${COMMIT_DURING_BUILD-}" = yes ]; then test-commit; fi
EOF
cat > "$tmp/bin/go" <<'EOF'
#!/bin/sh
# "go run ./tools/packgen ..." needs no output here; "go env GOROOT" and "go build ... -o FILE" do.
if [ "$1" = run ]; then exit 0; fi
exec tinygo "$@"
EOF
cat > "$tmp/bin/test-commit" <<'EOF'
#!/bin/sh
git -c user.name=test -c user.email= -c commit.gpgsign=false -c core.hooksPath=/dev/null commit -q --allow-empty -m test
EOF
chmod +x "$tmp/bin/tinygo" "$tmp/bin/go" "$tmp/bin/test-commit"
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
# refused NAME MESSAGE [MODE]: the release build must exit with 1 and say MESSAGE.
refused() {
    status=0
    sh scripts/build-wasm.sh --release "${3-tinygo}" > "$tmp/log" 2>&1 || status=$?
    [ "$status" -eq 1 ] || fail "$1: exit status $status, want 1"
    grep -qF "$2" "$tmp/log" || fail "$1: the message does not say: $2"
}
# built DIR REVISION [ARG...]: the build must pass and the page in DIR must show the revision.
built() {
    dir=$1
    want=$2
    shift 2
    sh scripts/build-wasm.sh "$@" > "$tmp/log" 2>&1 || fail "build $*: failed"
    grep -qF "<code id=\"revision\">$want</code>" "$dir/index.html" || fail "build $*: the page does not show $want"
}

# Outside git: no revision to name.
refused 'outside git' 'the revision is unknown;'
[ ! -e dist ] || fail 'outside git: a refused build wrote dist'
built dist unknown

git init -q .
git add .
test-commit
rev=$(git rev-parse --short=12 HEAD)

# A clean commit, in both editions; files of an older build do not stay.
mkdir dist-go
echo old > dist/old.mjs
echo old > dist-go/old.mjs
built dist "$rev" --release
[ ! -e dist/old.mjs ] || fail 'clean: a file of an older build stayed in dist'
built dist "$rev" --release tinygo
built dist-go "$rev" --release go
[ ! -e dist-go/old.mjs ] || fail 'clean: a file of an older build stayed in dist-go'
built dist "$rev"

# An untracked file, also when the git configuration hides them, then a changed file.
rm -rf dist
git config status.showUntrackedFiles no
echo new > web/untracked.mjs
refused 'untracked file' "the revision is $rev+dirty;"
[ ! -e dist ] || fail 'untracked file: a refused build wrote dist'
rm web/untracked.mjs
echo '/* change */' >> web/style.css
refused 'changed file' "the revision is $rev+dirty;"
built dist "$rev+dirty"
git checkout -q -- web/style.css

# A new file, then a new commit, while the build runs, in both editions.
rm -rf dist dist-go
for mode in tinygo go; do
    export CHANGE_DURING_BUILD=web/late.mjs
    refused "change during the build ($mode)" "the revision is $rev+dirty;" "$mode"
    unset CHANGE_DURING_BUILD
    rm web/late.mjs
    export COMMIT_DURING_BUILD=yes
    refused "commit during the build ($mode)" "the commit changed during the build from $rev to " "$mode"
    unset COMMIT_DURING_BUILD
    rev=$(git rev-parse --short=12 HEAD)
done
if [ -e dist/index.html ] || [ -e dist-go/index.html ]; then
    fail 'change during the build: index.html was written'
fi

# A git status that fails.
cp .git/index "$tmp/index"
echo broken > .git/index
refused 'git status fails' 'the revision is unknown;'
cp "$tmp/index" .git/index

# The build that measures the stack is never published.
status=0
sh scripts/build-wasm.sh --release stack > "$tmp/log" 2>&1 || status=$?
[ "$status" -eq 2 ] || fail "--release stack: exit status $status, want 2"

echo 'release guard: a build for publishing is refused when dirty, unknown or changed during the build'
