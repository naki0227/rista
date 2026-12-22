#!/bin/sh
# Run the browser checks (scripts/check-page-browser.mjs; for the step debugger of ADR 0018,
# scripts/check-debug-browser.mjs; for the editor screen of ADR 0017, scripts/check-editor-browser.mjs
# and, for its rune palette, scripts/check-palette-browser.mjs; for the texts along the rings
# scripts/check-arc-browser.mjs; for the confirmation screen of ADR 0020,
# scripts/check-recognize-browser.mjs and scripts/check-recognize-care.mjs, and for drawing by hand
# scripts/check-draw-browser.mjs, check-draw-care.mjs, check-draw-confirm.mjs, check-draw-double.mjs and check-draw-pen.mjs) on each built DIST given, e.g. dist
# dist-go. The page, the editor and the texts are checked with the mouse and again with a touch screen; the checks
# of the palette, of the confirmation screen and of drawing do both themselves.
# RISTA_BROWSERS lists the browsers: chromium (the default), firefox, webkit, e.g. "chromium firefox
# webkit". A browser that is listed and not installed fails the check; it is never skipped. CI runs each
# in a job of its own. WebKit here is Playwright's build of the engine of Safari, not Safari itself.
# It needs Playwright and those browsers, which the repository root does not install (tools/e2e has the
# pinned version that CI uses: docs/adr/0023-ci-browser-and-platforms.md). Without Playwright it says
# that the check was skipped, never that it ran; with RISTA_REQUIRE_BROWSER=1 it fails instead, so
# that the job "Browser E2E" of CI cannot pass without running the browser.
# DIST and a relative NODE_PATH are taken from the caller's directory.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
page_check=$root/scripts/check-page-browser.mjs
debug_check=$root/scripts/check-debug-browser.mjs
editor_check=$root/scripts/check-editor-browser.mjs
arc_check=$root/scripts/check-arc-browser.mjs
palette_check=$root/scripts/check-palette-browser.mjs
recognize_check=$root/scripts/check-recognize-browser.mjs
care_check=$root/scripts/check-recognize-care.mjs
draw_check=$root/scripts/check-draw-browser.mjs
draw_care_check=$root/scripts/check-draw-care.mjs
draw_confirm_check=$root/scripts/check-draw-confirm.mjs
draw_double_check=$root/scripts/check-draw-double.mjs
draw_pen_check=$root/scripts/check-draw-pen.mjs
if [ "$#" -eq 0 ]; then
    echo 'Usage: sh scripts/check-browser.sh DIST...   (DIST relative to the current directory)' >&2
    exit 2
fi
browsers=${RISTA_BROWSERS-chromium}
listed=
for browser in $browsers; do
    case "$browser" in
        chromium | firefox | webkit) listed="$listed $browser" ;;
        *)
            echo "browser check: RISTA_BROWSERS names \"$browser\"; it can list chromium, firefox and webkit" >&2
            exit 2
            ;;
    esac
done
if [ -z "$listed" ]; then
    echo 'browser check: RISTA_BROWSERS is set and lists no browser' >&2
    exit 2
fi
# Load playwright the way browser-engine.mjs does (createRequire from its own path, plus NODE_PATH).
if ! node -e "require('node:module').createRequire(process.argv[1])('playwright')" "$root/scripts/browser-engine.mjs" >/dev/null 2>&1; then
    if [ "${RISTA_REQUIRE_BROWSER-}" = 1 ]; then
        echo 'browser check: RISTA_REQUIRE_BROWSER=1, but playwright cannot be loaded (npm ci in tools/e2e and NODE_PATH=tools/e2e/node_modules)' >&2
        exit 1
    fi
    echo 'browser check: skipped (no playwright)'
    exit 0
fi
# Every check runs even after one fails, so that one run of CI shows all that fails; the end fails then.
failed=0
for dist in "$@"; do
    if [ ! -f "$dist/index.html" ]; then
        echo "browser check: $dist/index.html is missing; build it first (sh scripts/build-wasm.sh)" >&2
        exit 1
    fi
    for browser in $listed; do
        node "$page_check" "$dist" "$browser" || failed=1
        node "$page_check" "$dist" "$browser" touch || failed=1
        node "$debug_check" "$dist" "$browser" || failed=1
        node "$editor_check" "$dist" "$browser" || failed=1
        node "$editor_check" "$dist" "$browser" touch || failed=1
        node "$arc_check" "$dist" "$browser" || failed=1
        node "$arc_check" "$dist" "$browser" touch || failed=1
        node "$palette_check" "$dist" "$browser" || failed=1
        node "$recognize_check" "$dist" "$browser" || failed=1
        node "$care_check" "$dist" "$browser" || failed=1
        node "$draw_check" "$dist" "$browser" || failed=1
        node "$draw_care_check" "$dist" "$browser" || failed=1
        node "$draw_confirm_check" "$dist" "$browser" || failed=1
        node "$draw_double_check" "$dist" "$browser" || failed=1
        node "$draw_pen_check" "$dist" "$browser" || failed=1
    done
done
for browser in chromium firefox webkit; do
    case " $listed " in
        *" $browser "*) ;;
        *) echo "browser check: $browser was not run (RISTA_BROWSERS)" ;;
    esac
done
if [ "$failed" -ne 0 ]; then
    echo 'browser check: failed (see above)' >&2
    exit 1
fi
