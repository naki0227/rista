#!/bin/sh
# Temporary: time budget_exact under several flag sets to find why arm64 is slow. Removed after the cause is known.
set -u
cd "$(dirname "$0")/.."
w=$(mktemp -d)
g=internal/compiler/testdata/budget_exact.cpp.golden
uname -m; nproc; free -m | head -2
for f in "-O0" "-O0 -fsanitize=undefined" "-O0 -fsanitize=address" "-O1 -fsanitize=address" "-O0 -fsanitize=address,undefined"; do
    c++ -std=c++20 $f -x c++ "$g" -o "$w/x" || continue
    s=$(date +%s%N)
    timeout 60 "$w/x" > /dev/null 2>&1; st=$?
    e=$(date +%s%N)
    echo "probe [$f] status $st $(( (e - s) / 1000000 )) ms"
done
c++ -std=c++20 -O0 -fsanitize=address -x c++ "$g" -o "$w/x"
for o in detect_stack_use_after_return=0 detect_leaks=0 "detect_stack_use_after_return=0:detect_leaks=0"; do
    s=$(date +%s%N); ASAN_OPTIONS=$o timeout 60 "$w/x" > /dev/null 2>&1; st=$?; e=$(date +%s%N)
    echo "probe ASAN_OPTIONS=$o status $st $(( (e - s) / 1000000 )) ms"
done
rm -rf "$w"
