#!/bin/sh
# Compile every generated C++ golden (with .in as standard input if present) with warnings as errors and sanitizers,
# run it, and check that it behaves like the Go interpreter: the same
# standard output (.out), the same diagnostic on standard error (.err) and
# exit status 1 when a runtime error is expected, otherwise empty standard
# error and exit status 0.
set -eu

cd "$(dirname "$0")/.."
cxx=${CXX:-c++}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

count=0
for golden in internal/compiler/testdata/*.cpp.golden; do
    base=${golden%.cpp.golden}
    name=$(basename "$base")
    "$cxx" -std=c++20 -Wall -Wextra -Wpedantic -Werror \
        -fsanitize=address,undefined -fno-sanitize-recover=all \
        -x c++ "$golden" -o "$work/$name"

    input=/dev/null
    if [ -f "$base.in" ]; then
        input=$base.in
    fi
    status=0
    "$work/$name" < "$input" > "$work/$name.stdout" 2> "$work/$name.stderr" || status=$?
    if [ -f "$base.err" ]; then
        want_status=1
        want_err=$base.err
    else
        want_status=0
        want_err=/dev/null
    fi
    if [ "$status" -ne "$want_status" ] ||
        ! cmp -s "$base.out" "$work/$name.stdout" ||
        ! cmp -s "$want_err" "$work/$name.stderr"; then
        echo "$name: exit $status (want $want_status)" >&2
        echo "--- stdout" >&2; cat "$work/$name.stdout" >&2
        echo "--- stderr" >&2; cat "$work/$name.stderr" >&2
        exit 1
    fi
    count=$((count + 1))
done
if [ "$count" -eq 0 ]; then
    echo "no C++ goldens found" >&2
    exit 1
fi
echo "C++ goldens: $count ok ($("$cxx" --version | head -n 1))"
