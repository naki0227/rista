#!/bin/sh
# Run the browser checks (scripts/check-page-browser.mjs; for the step debugger of ADR 0018,
# scripts/check-debug-browser.mjs; for the editor screen of ADR 0017, scripts/check-editor-browser.mjs)
# on each built DIST given, e.g. dist dist-go.
# It needs Playwright and its Chromium, which the repository root does not install (tools/e2e has the
# pinned version that CI uses: docs/adr/0023-ci-browser-and-platforms.md). Without Playwright it says
# that the check was skipped, never that it ran; with RISTA_REQUIRE_BROWSER=1 it fails instead, so
# that the job "Browser E2E" of CI cannot pass without running the browser.
# DIST and a relative NODE_PATH are taken from the caller's directory.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
page_check=$root/scripts/check-page-browser.mjs
debug_check=$root/scripts/check-debug-browser.mjs
editor_check=$root/scripts/check-editor-browser.mjs
if [ "$#" -eq 0 ]; then
    echo 'Usage: sh scripts/check-browser.sh DIST...   (DIST relative to the current directory)' >&2
    exit 2
fi
# Load playwright the way check-page-browser.mjs does (createRequire from its own path, plus NODE_PATH).
if ! node -e "require('node:module').createRequire(process.argv[1])('playwright')" "$page_check" >/dev/null 2>&1; then
    if [ "${RISTA_REQUIRE_BROWSER-}" = 1 ]; then
        echo 'browser check: RISTA_REQUIRE_BROWSER=1, but playwright cannot be loaded (npm ci in tools/e2e and NODE_PATH=tools/e2e/node_modules)' >&2
        exit 1
    fi
    echo 'browser check: skipped (no playwright)'
    exit 0
fi
for dist in "$@"; do
    if [ ! -f "$dist/index.html" ]; then
        echo "browser check: $dist/index.html is missing; build it first (sh scripts/build-wasm.sh)" >&2
        exit 1
    fi
    node "$page_check" "$dist"
    node "$debug_check" "$dist"
    node "$editor_check" "$dist"
done
