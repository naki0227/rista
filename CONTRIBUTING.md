# Contributing to Rista

Rista is an early prototype of a spatial programming language. Contributions should help test its semantics, historical evidence, spatial notation or tooling without treating draft specifications as final. The repository is the single source of the specification; private maintainer notes exist but are optional, and contributors never need access to them.

Before you start, read the [development rules](AGENTS.md), the [roadmap](docs/roadmap.md), the [Todo](TODO.md), the relevant specification in [specification/](specification/) and ADR in [docs/adr/](docs/adr/), and the latest [work log](docs/work-logs/). The Japanese [build guide](docs/building.md) has the same commands with measured results. Security issues: see [SECURITY.md](SECURITY.md).

> **Licenses.** Code is under the [MIT License](LICENSE). Documentation, the specification and the language pack data are under [CC BY 4.0](LICENSE-docs). Material from others, such as the runic examples of the Scandinavian Runic-text Database, keeps its own terms. [LICENSING.md](LICENSING.md) says which file is under which license. Your contribution is offered under the license of the files it changes.

## Toolchain

The versions are pinned in [.github/workflows/ci.yml](.github/workflows/ci.yml). Every check runs on GitHub's `ubuntu-24.04` runners (Linux x86-64). The job `platforms` also runs the Go tests on macOS (arm64), Windows (x86-64) and Linux arm64. Linux x86-64 is supported; running on the others is verification, not a promise of support (the owner's answer to D0019-4 on 2026-12-22, see [docs/building.md](docs/building.md#対応する環境), [ADR 0019](docs/adr/0019-release-and-compatibility.md); [ADR 0023](docs/adr/0023-ci-browser-and-platforms.md)).

| Tool | CI | Notes |
|---|---|---|
| Go | `1.27.x` (latest patch) | 1.27 or later is required (`go.mod` says `go 1.27.0`). |
| TinyGo | `0.45.0` | The official `tinygo_0.45.0_amd64.deb`, checked against SHA-256 `f34269122b1dc0982f80d6a95483cffeecdb661f49e81b4307729dd7a33e96ce`. |
| Node.js | `24` | Runs the WASM and page checks. The repository root needs no npm packages. |
| C++ compiler | `c++` of the runner (GCC 13), then `clang++` with `libclang-rt-dev` | Only for `scripts/check-cpp.sh` and the differential tests. |
| Playwright + Chromium | `1.63.0`, pinned in `tools/e2e/package-lock.json`; only in the job `browser` | Optional locally; `tools/check.sh` skips the browser check when Playwright is absent. |

Set-up on Ubuntu 24.04 x86-64 (the same steps as CI):

```sh
# Go 1.27.x from https://go.dev/dl/ and Node.js 24 from https://nodejs.org/ (or your package manager)
deb=tinygo_0.45.0_amd64.deb
dir=$(mktemp -d)
curl -fsSL -o "$dir/$deb" "https://github.com/tinygo-org/tinygo/releases/download/v0.45.0/$deb"
echo "f34269122b1dc0982f80d6a95483cffeecdb661f49e81b4307729dd7a33e96ce  $dir/$deb" | sha256sum -c -
sudo dpkg -i "$dir/$deb"
sudo apt-get install -y g++ clang libclang-rt-dev   # for the C++ checks
go version && tinygo version && node --version
```

## Checks

CI runs these jobs on every pull request and on pushes to `main`: `check`, `race`, `cpp` (below), `browser`, `platforms` (one job per OS) and `cpp-macos`. They can also be started by hand (`workflow_dispatch`). `browser`, `platforms` and `cpp-macos` were added on 2026-12-08; all of them have passed on GitHub, and `cpp-macos` has been an ordinary job since 2026-12-16. Running `platforms` on every pull request is a provisional default until the owner answers D0023-2. Run the first three, and the browser check if you can, locally before opening a pull request.

### 1. `sh tools/check.sh` (job `check`)

In order, it runs:

- `gofmt -l cmd internal` (must print nothing), `go vet ./...`, `go test ./...`, `go build ./...`;
- the step debugger core behind the build tag `ristadebug` (ADR 0018): `go vet -tags ristadebug ./...`, `go test -timeout 5m -tags ristadebug ./internal/...` and `CGO_ENABLED=1 go test -timeout 5m -race -tags ristadebug ./internal/interp/...`;
- `GOOS=js GOARCH=wasm go vet ./...`, with and without `-tags ristadebug`, and `./cmd/rista-wasm` with `-tags ristarecognize`;
- TinyGo tests in the runtime they are for: `tinygo test -target wasm -opt z -stack-size 2MB ./internal/pace` and a list of debugger tests in `./internal/interp` with `-tags ristadebug`;
- `sh -n` on the shell scripts and `node --check` on the page and check scripts, then `node scripts/check-page.mjs` (page logic without the WASM, including `web/recycle.mjs`);
- both WASM builds (`sh scripts/build-wasm.sh` into `dist/`, `sh scripts/build-wasm.sh go` into `dist-go/`), then `node scripts/check-wasm.mjs`, which runs the same programs on both builds in separate Node.js processes and compares output and diagnostics (it also checks, in `scripts/check-wasm-recycle.mjs`, that after a heavy run a fresh instance replaces the large one, answers the same, and that the old memory is freed: ADR 0021);
- prints the size of `dist/rista.wasm` (reported, not checked: there is no size budget yet);
- `node scripts/check-recognize-wasm.mjs dist dist-go`: the gate for recognized drawings (`rista-recognize.wasm`, ADR 0020) answers the shared readings as the host does, refuses what is not a reading, and is not in the other WASM files; its goroutine stack is measured like that of the main build;
- `node scripts/check-recognize-screen.mjs dist`: the state of the confirmation screen (ADR 0020): nothing comes out to run before every element is confirmed, and its rows are in the compiler's reading order;
- `node scripts/check-dictionary.mjs dist dist-go` and `node scripts/check-circle-invariance.mjs dist dist-go` (every page example and `examples/*.rist`, drawn as a circle, moved, scaled and turned, must run the same);
- the browser check `sh scripts/check-browser.sh dist dist-go` (the page, the step debugger, the editor and its rune palette, and the confirmation screen for recognized drawings, for each build), **only if** `node -e "require('playwright')"` succeeds; otherwise it prints `browser check: skipped (no playwright)` (with `RISTA_REQUIRE_BROWSER=1` it fails instead). A skipped check is not a passed check: say so in your pull request. In CI the job `browser` runs it with Playwright installed;
- that `dist/rista.wasm` contains no C++ helper text, that each `wasm_exec.js` is the one of the toolchain that built it, and the page titles and links.

`tools/check.sh` exits non-zero on the first failure.

### 2. Race test (job `race`)

```sh
CGO_ENABLED=1 go test -race ./...
```

### 3. Generated C++ (job `cpp`)

`scripts/check-cpp.sh` compiles every `internal/compiler/testdata/*.cpp.golden` with `-std=c++20 -Wall -Wextra -Wpedantic -Werror -fsanitize=address,undefined -fno-sanitize-recover=all`, runs it with `<name>.in` as standard input when present, and compares standard output with `<name>.out`, standard error with `<name>.err` and the exit status (1 when `.err` exists, otherwise 0) with the Go interpreter's. It then builds `cmd/rista` with `go build` and does the same with the C++ that `rista cpp` generates from every `examples/*.rist`: same flags, `<name>.in` as standard input, standard output equal to `examples/<name>.out`, empty standard error, exit status 0 (needs `go`). `CXX` selects the compiler (default `c++`). CI then runs random differential tests (interpreter versus generated C++); `RISTA_CPP_DIFF` is the number of random programs (the tests are skipped when it is unset) and `RISTA_CPP_DIFF_SEED` the first seed; `TestCPPClassDifferential` compares only half of `RISTA_CPP_DIFF` (rounded up, 100 at 200), because each class program takes about 1 s to compile. With `RISTA_CPP_DIFF` set, `TestCPPSpeed` also builds a few programs with `-O2` on large inputs made in the test (a 100×10,000 grid of `[]String`, a String parameter called 200,000 times, 2×10^6 Ints read) and fails when the generated C++ is far slower than it should be (G-3, G-4, G-8 of `docs/atcoder-gaps.md`). Exactly as CI:

```sh
sh scripts/check-cpp.sh
RISTA_CPP_DIFF=200 go test -run 'TestCPP(Input|Float|Builtin|Text|Heap|Set|Map|MapRef|Elem|Class)?Differential|TestCPPSpeed' -v ./internal/compiler
CXX=clang++ sh scripts/check-cpp.sh
CXX=clang++ RISTA_CPP_DIFF=200 RISTA_CPP_DIFF_SEED=100000 go test -run 'TestCPP(Float|Builtin|Text|Heap|Set|Map|MapRef|Elem|Class)?Differential|TestCPPSpeed' -v ./internal/compiler
```

With `-tags ristadebug`, two more counts can be raised: `RISTA_DEBUG_GEN` / `RISTA_DEBUG_GEN_SEED` (random programs stepped by the debugger in `internal/compiler`, default 1000) and `RISTA_DEBUG_SCOPES` / `RISTA_DEBUG_SCOPES_SEED` (`internal/interp`, default 100). `tools/check.sh` runs them with the defaults.

### 4. Browser check (job `browser`)

Installs the Playwright of `tools/e2e` (exact version and sha512 integrity in its `package-lock.json`; the repository root stays free of npm packages) and one browser (a matrix of three jobs: the Chromium headless shell, Firefox and WebKit), builds both WASM editions and runs the browser check with `RISTA_REQUIRE_BROWSER=1` and `RISTA_BROWSERS` naming that browser, so the job cannot pass by skipping. The page and the editor are checked with the mouse and with a touch screen. Without `RISTA_BROWSERS` only Chromium runs, and the check says which browsers it did not run; a browser that is named and not installed fails. Playwright's WebKit is a build of Safari's engine, not Safari itself. As the Chromium job of CI (for another browser, put `firefox` or `webkit` in place of `--only-shell chromium` and set `RISTA_BROWSERS`; the second line downloads the browser and installs system packages with `sudo`):

```sh
npm ci --prefix tools/e2e --ignore-scripts --no-audit --no-fund
tools/e2e/node_modules/.bin/playwright install --with-deps --only-shell chromium
sh scripts/build-wasm.sh && sh scripts/build-wasm.sh go
NODE_PATH=$PWD/tools/e2e/node_modules RISTA_REQUIRE_BROWSER=1 sh scripts/check-browser.sh dist dist-go
```

### 5. Other platforms (job `platforms`, and `cpp-macos`)

On `macos-latest` (arm64), `windows-latest` (x86-64) and `ubuntu-24.04-arm`: `go vet ./...`, `go test ./...` and `go build ./...`. `go test ./...` includes `TestExamplesProcess` and `TestExitStatusProcess` (`cmd/rista/process_test.go`), which run the test binary itself as `rista` in a separate process, so the examples go through the real standard streams and exit status of each OS. On Linux arm64 the job also runs `scripts/check-cpp.sh` and the differential tests without `TestCPPSpeed` (its time limits were measured on x86-64). `cpp-macos` runs the same C++ checks with Apple clang and libc++ (with `MallocNanoZone=0`, so that AddressSanitizer does not write to standard error); it was experimental until it first passed on 2026-12-15 and has been an ordinary job since 2026-12-16 (it runs on pull requests and a failure fails the workflow). Its differential tests take about 34 minutes on this runner, so `go test` there has `-timeout 50m`. TinyGo, the WASM builds, the page and the shell scripts are only checked on Linux x86-64.

Checkouts must keep LF line endings on every OS, because the tests compare bytes: `.gitattributes` sets `* text=auto eol=lf` (only `internal/compiler/testdata/input.in`, which has a CRLF line on purpose, is `-text`). Do not depend on `/`, OS error texts or a POSIX shell in Go tests; use `filepath`, `errors.Is` and `t.TempDir()`.

## Tests and goldens

- Fix bugs test-first where possible: add a regression test that fails before the fix. Add or update an example in `examples/` for every language change. Cover the normal case, errors, empty input, boundaries and invalid input.
- **Compiler goldens** live in `internal/compiler/testdata/`: `<name>.rist`, the expected interpreter output `<name>.out`, the runtime error `<name>.err` (if any), standard input `<name>.in` (if any) and the generated C++ `<name>.cpp.golden`. Write `.out` and `.err` by hand and check them by reasoning; regenerate only the C++ with `go test ./internal/compiler -run TestGolden -update`, and review the diff.
- **Language pack goldens** live in `internal/syntax/testdata/packs/<pack>/<example>.rist`: every example converted to every pack. Regenerate with `go test ./internal/syntax -run TestPackGolden -update` after adding or changing an example, and review the diff.
- **Examples** live in `examples/` (index: [examples/README.md](examples/README.md)). `TestExamples` in `cmd/rista` requires each `<name>.rist` to be canonically formatted (`go run ./cmd/rista fmt`), to exit 0 with nothing on standard error, and to print exactly `<name>.out` with `<name>.in` (if any) as standard input. `scripts/check-cpp.sh` (job `cpp`) checks the same of each example's generated C++ with GCC and Clang. Other tests read every example too: pack round trips (`cmd/rista`, `internal/syntax`, `internal/compiler`), circle equivalence and the step debugger (`internal/interp`, partly with `-tags ristadebug`) and `scripts/check-circle-invariance.mjs`.
- **Recognition verdicts** live in `internal/recoggate/testdata/verdicts.json`: readings and the answers of the host's gate, which both WASM builds must repeat. Regenerate with `go test ./internal/recogeval -run TestVerdictCases -update`, and review the diff.
- `-update` is defined only in those three packages; do not pass it to `go test ./...`.

## Design rules

- **WASM uses TinyGo.** New features must build and run under TinyGo. If TinyGo lacks something, compare changing the implementation or TinyGo itself against switching to standard Go (size, speed, effort) and ask the owner before switching.
- **ADRs** record important choices (types and semantics, file formats, compatibility, external dependencies, toolchains) in `docs/adr/NNNN-title.md` with background, options, decision, drawbacks and conditions for review. An ADR starts as a **proposal** (`状態: 提案`); only the owner accepts it (`採用` / `一部採用`). Questions that only the owner can answer go in a section `オーナーに決めてほしいこと`. Do not settle an undecided specification in code; implement behind the proposal, say so, and keep it reversible.
- **Files** stay around 300 lines; if one must be longer, write down why.
- Keep the responsibilities apart: screen, recognition, layout, parser, type checker, code generation and execution. Keep vocabulary and scripts separate from the common AST.
- **New dependencies** need a reason and a comparison with the standard library and alternatives (maintenance, performance, type safety, learning and operating cost). Check their licenses and known vulnerabilities.
- **Historical sources**: cite them, and mark every form as *attested* (found in sources), *reconstructed* (a scholarly reconstruction, written with `*`) or *invented/coined* (a modern Rista choice). See [specification/language-packs.md](specification/language-packs.md) and ADR 0016.
- Do not copy upstream code or assets until their licenses and notices are reviewed. Material from others keeps its own license: record its source and terms next to it, and add it to [LICENSING.md](LICENSING.md).
- Never put secrets or personal information in code, tests, logs or images.

## Commits and pull requests

- Discuss substantial language, compatibility, dependency or architecture changes in an issue before implementing them.
- Start from the current `main`, work on a branch and open a pull request; never push to `main` directly. One purpose per pull request: do not mix CI, features, dependency updates and large refactors.
- Breaking changes, publishing, deleting and anything that costs money need the owner's agreement.
- A pull request description has these sections: **Why**, **What**, **Why not** (alternatives you rejected), **Specification** (what it follows or changes), **Impact** (who and what it affects), **Verification** (each command and its result; a skipped or failed check is reported as such, never as a pass, and an old failure unrelated to your change is named as one), **Risk**, **Rollback**, **Remaining** (what is left or unverified).
- Code says how, tests say what. Update [TODO.md](TODO.md) and add a work log in `docs/work-logs/YYYY-MM-DD-topic.md` (Japanese, with the time from `date -u` or a note that it could not be taken, purpose, changes, the reason for each change, impact, CI and other verification, what is unverified and the first command for next time). Update the specification, ADRs and README when the change affects them.
