#!/bin/sh
# Compile the generated C++ golden with warnings as errors and sanitizers,
# run it, and compare its standard output with the expected result.
set -eu

cd "$(dirname "$0")/.."
cxx=${CXX:-c++}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

"$cxx" -std=c++20 -Wall -Wextra -Wpedantic -Werror \
    -fsanitize=address,undefined -fno-sanitize-recover=all \
    -x c++ internal/compiler/testdata/subtraction.cpp.golden -o "$work/subtraction"

"$work/subtraction" > "$work/stdout"
printf '4\n' > "$work/expected"
if ! cmp -s "$work/expected" "$work/stdout"; then
    echo "subtraction.cpp.golden: unexpected output" >&2
    od -c "$work/stdout" >&2
    exit 1
fi
echo "C++ golden: ok ($("$cxx" --version | head -n 1))"
