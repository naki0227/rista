#!/bin/sh
# Compile every generated C++ golden (with .in as standard input if present) with warnings as errors and sanitizers,
# run it, and check that it behaves like the Go interpreter: the same
# standard output (.out), the same diagnostic on standard error (.err) and
# exit status 1 when a runtime error is expected, otherwise empty standard
# error and exit status 0.
# Then do the same for the C++ that `rista cpp` generates from every examples/*.rist and
# examples/atcoder/*.rist: its standard output must be <name>.out (the interpreter's, checked by
# TestExamples), with empty standard error and exit status 0. Needs go to build cmd/rista.
set -eu

cd "$(dirname "$0")/.."
cxx=${CXX:-c++}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cxxflags='-std=c++20 -Wall -Wextra -Wpedantic -Werror -fsanitize=address,undefined -fno-sanitize-recover=all'

# On aarch64, ASan's fake stack for detect_stack_use_after_return made a 16M-element golden take
# over 300 s on the ubuntu-24.04-arm runner, against 0.7 s with it off (measured 2026-12-14). There
# it is off unless ASAN_OPTIONS is set; the x86-64 jobs keep it, so that check still runs in CI.
if [ "$(uname -m)" = aarch64 ] && [ -z "${ASAN_OPTIONS:-}" ]; then
    ASAN_OPTIONS=detect_stack_use_after_return=0
    export ASAN_OPTIONS
fi

# Each golden runs under a time limit where timeout(1) exists, and one that takes long is named,
# so that a hang on one platform shows which program it was instead of ending in the job's limit.
limit=
if command -v timeout > /dev/null 2>&1; then
    limit="timeout 300"
fi

count=0
for golden in internal/compiler/testdata/*.cpp.golden; do
    # Without a match the pattern stays as it is.
    if [ ! -e "$golden" ]; then
        break
    fi
    base=${golden%.cpp.golden}
    name=$(basename "$base")
    # shellcheck disable=SC2086 # the flags are words
    "$cxx" $cxxflags -x c++ "$golden" -o "$work/$name" || {
        echo "$golden: does not compile" >&2
        exit 1
    }

    input=/dev/null
    if [ -f "$base.in" ]; then
        input=$base.in
    fi
    status=0
    start=$(date +%s)
    $limit "$work/$name" < "$input" > "$work/$name.stdout" 2> "$work/$name.stderr" || status=$?
    took=$(($(date +%s) - start))
    if [ "$took" -ge 10 ]; then
        echo "$name: ran $took s"
    fi
    if [ "$status" -eq 124 ] && [ -n "$limit" ]; then
        echo "$name: stopped after the time limit ($limit)" >&2
        exit 1
    fi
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

go build -o "$work/rista" ./cmd/rista
examples=0
for source in examples/*.rist examples/atcoder/*.rist; do
    # Without a match the pattern stays as it is.
    if [ ! -e "$source" ]; then
        echo "$source: no examples" >&2
        exit 1
    fi
    base=${source%.rist}
    # examples/atcoder/lis -> example-atcoder-lis, so that names in the two directories do not clash.
    name=example-$(printf '%s' "${base#examples/}" | tr / -)
    "$work/rista" cpp "$source" > "$work/$name.cpp" || {
        echo "$source: rista cpp failed" >&2
        exit 1
    }
    # shellcheck disable=SC2086
    "$cxx" $cxxflags -x c++ "$work/$name.cpp" -o "$work/$name" || {
        echo "$source: generated C++ does not compile" >&2
        exit 1
    }
    input=/dev/null
    if [ -f "$base.in" ]; then
        input=$base.in
    fi
    status=0
    "$work/$name" < "$input" > "$work/$name.stdout" 2> "$work/$name.stderr" || status=$?
    if [ "$status" -ne 0 ] || ! cmp -s "$base.out" "$work/$name.stdout" || [ -s "$work/$name.stderr" ]; then
        echo "$source: generated C++ exit $status (want 0 and the output of $base.out)" >&2
        echo "--- stdout" >&2; cat "$work/$name.stdout" >&2
        echo "--- stderr" >&2; cat "$work/$name.stderr" >&2
        exit 1
    fi
    examples=$((examples + 1))
done
if [ "$examples" -eq 0 ]; then
    echo "no examples found" >&2
    exit 1
fi
echo "C++ of the examples: $examples ok"

# The magic-circle files (ADR 0017, 段階 4): `rista cpp FILE.ristc` compiles and prints what
# `rista run FILE.ristc` prints. Goldens that need standard input (their run fails on /dev/null) are left out.
circles=0
for source in internal/circlefile/testdata/ok/*.ristc; do
    if [ ! -e "$source" ]; then
        echo "$source: no magic-circle goldens" >&2
        exit 1
    fi
    name=circle-$(basename "${source%.ristc}")
    if ! "$work/rista" run "$source" < /dev/null > "$work/$name.want" 2> /dev/null; then
        continue
    fi
    "$work/rista" cpp "$source" > "$work/$name.cpp"
    # shellcheck disable=SC2086
    "$cxx" $cxxflags -x c++ "$work/$name.cpp" -o "$work/$name" || {
        echo "$source: generated C++ does not compile" >&2
        exit 1
    }
    status=0
    "$work/$name" < /dev/null > "$work/$name.stdout" 2> "$work/$name.stderr" || status=$?
    if [ "$status" -ne 0 ] || ! cmp -s "$work/$name.want" "$work/$name.stdout" || [ -s "$work/$name.stderr" ]; then
        echo "$source: generated C++ exit $status (want 0 and the output of rista run)" >&2
        exit 1
    fi
    circles=$((circles + 1))
done
if [ "$circles" -lt 5 ]; then
    echo "only $circles magic-circle goldens compiled" >&2
    exit 1
fi
echo "C++ of the magic-circle files: $circles ok"
