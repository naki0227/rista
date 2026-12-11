# 作業報告: CI にブラウザ E2E と macOS・Windows・arm64 の試験を足す

- 日時: 2026-12-08 22:36 UTC 頃まで。レビュー対応は 22:40〜（下の「レビュー対応」）（`date -u` で取得。この回の最初の取得は 22:27:01 で、`go test -count=1 ./...` と arm64 の模擬はその数分前に始めた（開始の時刻は取っていない）。最初の試みはコンテナの再起動で中断し、その時刻は取得できていない。中断前の途中の変更は読み直し、下の検証はすべてこの回にやり直した）
- ブランチ: `claude/ci-platforms`（`claude/cpp-speed` の `c323e3c` の上）。コミット・push はしていない
- 環境: Linux x86-64（Ubuntu 24.04）、Go 1.27.4、TinyGo 0.45.0、Node 24.23.0、npm 11.21.3、g++ 13.3.0、clang 18.1.3（libc++ は無い）、Playwright 1.63.0 + Chromium 158.0.8127.88（headless shell、入れ済み）
- ADR: [0023](../adr/0023-ci-browser-and-platforms.md)（提案）

## 目的

[ロードマップ](../roadmap.md)の Phase 7（CI/E2E、第三者が各 OS でビルドを再現できる）と、TODO の Phase 7 の行の残り「macOS・Windows・arm64 の確認」「E2E の拡充」。ブラウザの確認（`scripts/check-page-browser.mjs`）は CI で Playwright が無いため一度も動いていなかった。CI は Linux x86-64 だけだった。どの OS を「対応」とするかは D0019-4 でオーナーの判断待ちなので、この作業は**確かめる**範囲だけを広げ、対応は宣言しない。

## 変更

- `.github/workflows/ci.yml`
  - TinyGo の導入（SHA-256 の照合）をローカルの composite action `.github/actions/setup-tinygo/action.yml` に移し、`check` と新しい `browser` で共有。手順の中身は同じ。
  - 新しいジョブ `browser`（Browser E2E、`ubuntu-24.04`、15 分）: `npm ci --prefix tools/e2e --ignore-scripts`、`playwright install --with-deps --only-shell chromium`、両版の WASM のビルド、`sh scripts/check-browser.sh dist dist-go`。`NODE_PATH=tools/e2e/node_modules`、`RISTA_REQUIRE_BROWSER=1`。キャッシュしない。
  - 新しいジョブ `platforms`（`macos-latest`・`windows-latest`・`ubuntu-24.04-arm`、`fail-fast: false`、20 分）: `go vet ./...`・`go test ./...`・`go build ./...`。`ubuntu-24.04-arm` だけ `scripts/check-cpp.sh` と差分テスト（`TestCPPSpeed` を除く）。
  - 新しいジョブ `cpp-macos`（実験、`continue-on-error: true`）: Apple clang で `check-cpp.sh` と差分テスト。`MallocNanoZone=0`。通るまでは PR では動かさず、`main` への push と手での実行（`on` に `workflow_dispatch` を足した）だけ。
- `tools/e2e/package.json`・`package-lock.json`: Playwright 1.63.0 を厳密に固定（`integrity` は sha512）。`.gitignore` に `tools/e2e/node_modules/`。リポジトリのルートは npm の依存なしのまま。
- `scripts/check-browser.sh`（新規）: DIST ごとに `check-page-browser.mjs`。Playwright が無ければ skip（0）、`RISTA_REQUIRE_BROWSER=1` なら失敗（1）、`DIST/index.html` が無ければ失敗、引数なしは使い方（2）。DIST と相対の `NODE_PATH` は呼んだ所から見る（`cd` しない。Playwright の有無は `check-page-browser.mjs` と同じく、その場所からの `createRequire` で確かめる）。`tools/check.sh` はこれを呼ぶ（`sh -n` も足した）。
- `.gitattributes`（新規）: `* text=auto eol=lf`、`internal/compiler/testdata/input.in` は `-text`。
- `cmd/rista/process_test.go`（新規）: テストのバイナリを `rista` として別プロセスで動かし（`TestMain` と、環境変数 `RISTA_TEST_AS_COMMAND` に決まった合言葉の値）、全部の例の標準出力が `.out` とバイトで同じ・標準エラーが空・終了コード 0（`TestExamplesProcess`）、終了コード 1（実行時エラー、診断の文）と 2（知らないパック、引数なし）（`TestExitStatusProcess`）。
- `internal/recogeval/data_test.go`: 例の名前を `filepath.ToSlash` してから雑音の種に使う（Windows の `Glob` は `\` を返す）。
- `internal/lexicon/packdata/packdata_test.go`: 無いファイルの誤りを OS の文面（`no such file`）でなく、ファイル名と `errors.Is(err, fs.ErrNotExist)` で確かめる。
- 文書: ADR 0023（新規）、[owner-decisions.md](../owner-decisions.md) に D0023-1〜6（ADR ごとの表。「先に答えてほしい 8 件」は変えていない）、[building.md](../building.md)（対応する環境の表を「CI で確かめる」と「対応」に分けた、ジョブ 4・5 の手順）、[CONTRIBUTING.md](../../CONTRIBUTING.md)（ジョブの一覧、Toolchain の表、4・5 の節、改行とパスの注意）、[README.md](../../README.md)（CI の段落）、[TODO.md](../../TODO.md)（Phase 7 の行）。

## 理由

- **Playwright**: 今のスクリプトがそのまま動き、`page.route` での差し替えが要る。Puppeteer・WebDriver はスクリプトの書き直しが要り、得るものが増えない（ADR 0023 の選択肢）。
- **lockfile を `tools/e2e` に**: 推移的な依存まで sha512 で照合できる。`npx playwright@1.63.0` はハッシュを残せず、`require` から見つけられない。ルートの `package.json` は「npm のパッケージは要らない」という約束を崩す。lockfile は `npm install --package-lock-only` で作り直してもバイトで同じことと、`npm view` の `dist.integrity` と一致することを確かめた。
- **`RISTA_REQUIRE_BROWSER`**: skip が成功に見えないように。CI の `browser` ジョブが Playwright の入れ損ないで黙って通ることを防ぐ。
- **行列**: 3 つの OS と 2 つの CPU を 3 ジョブで。TinyGo・WASM・シェルスクリプトは Linux を前提にしているので広げない。`gofmt` は 1 回で足りる。
- **生成 C++**: arm64 では `char` が符号なしなので GCC で確かめる価値がある。`TestCPPSpeed` の時間の上限は x86-64 の値なので他では動かさない。Apple clang は未経験なので実験のジョブ。Windows は POSIX sh と GCC/Clang のフラグが前提で、D0023-3 に回した。
- **`.gitattributes`**: Windows のランナーの `core.autocrlf=true` で、テストのバイト比較が全部崩れることを下の検証で確かめた。

## 影響

- CI のジョブが 3 つ（`check`・`race`・`cpp`）から 6 種類・8 ジョブに増える。PR で動くのは 7 ジョブ（`cpp-macos` は `main` への push と手での実行だけ）。他の OS のジョブを毎回の PR で動かすのは、D0023-2 の答えが出るまでの仮の既定。分の費用は ADR 0023 の「費用」（見込み）。
- 言語の意味、生成 C++、WASM、ページは変えていない。テストの変更は Linux での結果を変えない（下の `go test`）。
- `tools/check.sh` の振る舞いは、Playwright がある・無いのどちらでも前と同じ（ブラウザの確認を `scripts/check-browser.sh` 経由で呼ぶだけ）。

## レビュー対応（2026-12-08 22:40 UTC〜）

レビュー（別の作業コピーで差分だけを読んだもの）の 7 件への対応。

1. **`cpp-macos` が最初の実行で失敗しそう**（中）。(a) arm64 macOS の AddressSanitizer が標準エラーに `malloc: nano zone abandoned ...` と出すと、`check-cpp.sh` の標準エラーの比較で全部失敗する → ジョブの `env` に `MallocNanoZone: "0"`（`CXX` もジョブの `env` にまとめた）。(b) 生成 C++ の `readFloat` は `double` の `std::from_chars`（`std::chars_format::general`、`internal/cppgen/float.go` の 100 行目）を使う。libc++ の浮動小数点の `from_chars` は新しい版（LLVM 20 と記憶。手元に libc++ が無く未確認）にしか無く、Apple clang の libc++ では Float を使うゴールデン・例のコンパイルが失敗しうる。`check-cpp.sh` は `RISTA_CPP_DIFF` で動くテストではないので skip では済まない。生成 C++ の意味は変えず、ADR 0023 の調べたこと・決定 3・見直し条件に書き、扱いを新しいオーナーの質問 **D0023-6**（意味を変えずに書き直す / Homebrew の LLVM / macOS では試さない）にした。(c) `-Wpedantic -Werror` の警告の違いは不明のまま（ADR に書いた）。
2. **失敗が見込まれるジョブが PR ごとに赤く出る**（低） → `cpp-macos` に `if: github.event_name != 'pull_request'`。`on` に `workflow_dispatch` を足し、手でも動かせるようにした。通ったら外す（見直し条件）。
3. **まだ動いていない検査を現在形で書いていた**（低、文面） → building.md の環境の表の 1 行目とブラウザの行、README の CI の段落、CONTRIBUTING の Checks に「2026-12-08 に足した。最初の CI の結果は未確認」を足した。
4. **毎回の PR で他の OS を動かすことが D0023-2 の提案を実施している**（低、進め方） → ADR 0023 の D0023-2、owner-decisions.md、README、CONTRIBUTING に「答えが出るまでの仮の既定」と書いた。
5. **供給網**（低、一部は前から） → ADR 0023 の欠点に、`--with-deps` の apt のパッケージが版で固定されていないこと、action がタグ指定（SHA 固定でない、前から）であることを足し、SHA 固定を D0023-5 に含めた。
6. **`TestMain` が受け継いだ `RISTA_TEST_AS_COMMAND=1` で動く**（細かい） → 値を合言葉（`run-main-of-cmd-rista-test`）に変えた。`RISTA_TEST_AS_COMMAND=1 go test -run Process ./cmd/rista` が ok になることを確かめた（前は FAIL）。
7. **`check-browser.sh` が `cd` してから DIST を見る**（細かい） → `cd` をやめ、スクリプトの場所から `check-page-browser.mjs` を絶対パスで呼ぶ。Playwright の有無は、`check-page-browser.mjs` と同じ解決（その絶対パスからの `createRequire`、それと `NODE_PATH`）で確かめる。使い方の行に「DIST は今のディレクトリから」と書いた。scratchpad から `wt-ci/dist-go` を渡して通ることを確かめた。

## 検証（この環境、2026-12-08 22:36 UTC までの回）

| 項目 | コマンド | 結果 |
|---|---|---|
| 整形 | `gofmt -l .` | 出力なし |
| vet | `go vet ./...` | 0 |
| テスト | `go test -count=1 ./...` | 0（全パッケージ ok、`cmd/rista` の新しい試験を含む） |
| `tools/check.sh` | `sh tools/check.sh`（Playwright は環境の全体の `NODE_PATH` から） | 22:31:58Z から 178 秒で 0。ブラウザの確認が両版で動いた（`"chromium":"158.0.8127.88"` の行が 2 つ） |
| E2E（CI と同じ。導入を除く） | `sh scripts/build-wasm.sh && sh scripts/build-wasm.sh go`、`NODE_PATH=$PWD/tools/e2e/node_modules RISTA_REQUIRE_BROWSER=1 sh scripts/check-browser.sh dist dist-go` | ビルド 8 秒、確認 6 秒、0。`playwright` は `tools/e2e/node_modules` から読まれた（`require.resolve` で確かめた） |
| 導入の一部 | `npm ci --prefix tools/e2e --ignore-scripts --no-audit --no-fund` | 2 パッケージ、0.5 秒。`playwright --version` は 1.63.0、`install --help` に `--only-shell`・`--with-deps` がある。`playwright install` 自体は動かしていない（ブラウザは入れ済み、ダウンロードしない） |
| 失敗の道筋 | `NODE_PATH= RISTA_REQUIRE_BROWSER=1 sh scripts/check-browser.sh dist dist-go` | 1、`RISTA_REQUIRE_BROWSER=1, but playwright cannot be loaded …` |
| skip の道筋 | `NODE_PATH= sh scripts/check-browser.sh dist dist-go` | 0、`browser check: skipped (no playwright)` |
| 引数なし・DIST なし | `sh scripts/check-browser.sh`、`… nodist` | 2（使い方）、1（`nodist/index.html is missing`） |
| クロスコンパイル | `GOOS/GOARCH` = windows/amd64・windows/arm64・darwin/arm64・darwin/amd64・linux/arm64 で `go vet ./...`・`go build ./...`・パッケージごとの `go test -c` | すべて成功 |
| 改行（Windows の取り出しの模擬） | `core.autocrlf=true` で clone して取り出す | 属性なし: 713 ファイルが CRLF になり、Linux で `go test ./...` が 5 パッケージで失敗（`TestExamples`・`TestFmtConvertExamples`・`TestGolden`・`TestTablesUpToDate`・`TestSourceURL`・`TestCheckSourceURL`・`TestPackGolden`）。`.gitattributes` あり（`.git/info/attributes` に入れて）: CR を含むのは `input.in` だけ |
| arm64 の `char`（模擬） | x86-64 の g++ に `-funsigned-char` を足すラッパー（`static_assert(char(-1) > 0)` が通ることを確かめた）で `sh scripts/check-cpp.sh` と `RISTA_CPP_DIFF=200 go test -run 'TestCPP(Input|…|Elem)?Differential' -v ./internal/compiler` | ゴールデン 83 個・例 26 個 ok、差分テスト 10 個 PASS（221 秒） |
| YAML | Python の `yaml.safe_load` で `ci.yml` と `action.yml` を読み、ジョブ・ステップのキー（`uses` と `run` のどちらか 1 つ）を確かめた | 6 ジョブ、未知のキーなし。actionlint は入っていない（入れていない） |
| 差分の空白 | `git diff --check` | 問題なし |

## 検証（レビュー対応の後、2026-12-08 22:42〜22:46 UTC にやり直し）

| 項目 | コマンド | 結果 |
|---|---|---|
| 整形・vet・テスト | `gofmt -l .`、`go vet ./...`、`go test -count=1 ./...` | 出力なし、0、全パッケージ ok（22:42:03〜22:42:13Z） |
| 別プロセスの試験 | `go test -count=1 -v -run Process ./cmd/rista` | `TestExamplesProcess`・`TestExitStatusProcess` PASS |
| 受け継いだ変数 | `RISTA_TEST_AS_COMMAND=1 go test -count=1 -run Process ./cmd/rista` | ok（直す前は FAIL） |
| `tools/check.sh` | `sh tools/check.sh` | 22:42:48Z から 148 秒で 0。ブラウザの確認が両版で動いた（`"chromium"` の行が 2 つ、skipped なし） |
| E2E（CI と同じ。ブラウザの入手を除く） | `rm -rf tools/e2e/node_modules`、`npm ci --prefix tools/e2e --ignore-scripts --no-audit --no-fund`、両版のビルド、`NODE_PATH=$PWD/tools/e2e/node_modules RISTA_REQUIRE_BROWSER=1 sh scripts/check-browser.sh dist dist-go` | `npm ci` 0.7 秒（1.63.0）、ビルド 8 秒、確認 6 秒、0 |
| 失敗・skip・引数 | `NODE_PATH=` で `RISTA_REQUIRE_BROWSER=1` あり/なし、引数なし、無い DIST | 1、0（skipped）、2、1 |
| 呼んだ所からの DIST | scratchpad から `sh wt-ci/scripts/check-browser.sh wt-ci/dist-go`（`NODE_PATH` も相対） | 0 |
| クロスコンパイル | windows/amd64・windows/arm64・darwin/arm64・darwin/amd64・linux/arm64 で `go vet ./...`・`go build ./...`・パッケージごとの `go test -c` | すべて成功 |
| 改行の模擬 | 作業コピーを clone し、変更を index に入れ、`core.autocrlf=true` で取り出し直す | CR を含むのは `input.in` だけ。その取り出しで `go test -count=1 ./...` が全部 ok |
| YAML | `yaml.safe_load` で `ci.yml`・`action.yml`、ジョブとステップのキー | 6 ジョブ、`on` は push・pull_request・workflow_dispatch、`cpp-macos` の `if` と `env`（`CXX`・`MallocNanoZone`）、未知のキーなし |
| その他 | `git diff --check`、`sh -n scripts/check-browser.sh`、lockfile の sha512 の数 | 問題なし、問題なし、2 |

arm64 の `char` の模擬（`-funsigned-char`）は、`check-cpp.sh` と生成 C++ を変えていないので、やり直していない（上の 22:36 までの回の結果）。

## 未確認（GitHub の CI でしかわからない）

- `browser`: `playwright install --with-deps --only-shell chromium` がランナーで通ること、その時間、ジョブ全体の時間。
- ローカル action（`./.github/actions/setup-tinygo`）が GitHub で解決されること（構文は既存の手順と同じ）。
- `platforms`: macOS arm64・Windows x86-64・Linux arm64 で `go vet`・`go test`・`go build` が通ること。特に Windows での `TestExamplesProcess`・`TestExitStatusProcess`（パスの `\`、終了コード）、`internal/recogeval`（`ToSlash` の後で同じデータ集合になるか）、取り出しの改行（模擬は Linux の git で確かめただけ）。
- `ubuntu-24.04-arm`: GCC のサニタイザ（`libasan`・`libubsan`）がランナーのイメージにあること、本物の arm64 での生成 C++ の結果（手元は `-funsigned-char` の模擬だけ。メモリモデルや浮動小数点の違いは模擬できない）。
- `cpp-macos`: Apple clang・libc++ での生成 C++（`double` の `std::from_chars` があるか、`-Wpedantic -Werror` の警告、サニタイザと `MallocNanoZone=0` の効き目）。手元に libc++ が無く、まったく試していない。PR では動かないので、結果は `main` への push か手での実行（Actions の「Run workflow」）で初めてわかる。
- 各ジョブの実際の分の費用。`ubuntu-24.04-arm` が使えるか（公開リポジトリでのみ無料で使える場合がある）。

## 参照した資料

- README、TODO、docs/roadmap.md、ADR 0007・0016・0019、docs/owner-decisions.md、docs/building.md、CONTRIBUTING.md、既存の ci.yml と `tools/check.sh`・`scripts/check-*.sh`・`scripts/check-page-browser.mjs`。
- メンテナーの Private Vault は、この環境では参照していない（権限の確認ができないため）。再利用できる設計判断（「テストはバイトで比べるので `.gitattributes` で LF に固定する」「CI の skip は環境変数で失敗に変える」）は、Vault の規約に従って別の PR で反映する候補。

## 次回の最初のファイル/コマンド

1. PR を作り、GitHub の CI の `browser`・`platforms`（3 つ）・`cpp-macos` の結果と時間を見る（`gh pr checks`）。時間をこの報告と ADR 0023 の「費用」に足す。
2. 失敗した OS があれば、そのジョブのログから直す（Windows なら `cmd/rista/process_test.go` と `internal/recogeval/data_test.go` から）。
3. マージ後か手で `cpp-macos` を動かす（`gh workflow run CI --ref <branch>`）。通ったら `continue-on-error` と `if` を外す。`from_chars` で落ちたら D0023-6 をオーナーに聞く（ADR 0023 の見直し条件）。
4. オーナーの答え（D0019-4、D0023-1〜6）を待つ。

## 最初の CI の結果（2026-12-08T22:55Z に確認）

naki0227/rista#45 の head 06620bf で、すべてのジョブが通った: Go tests（macos-latest・windows-latest・ubuntu-24.04-arm）、Browser E2E（Playwright、Chromium）、既存の check・race・cpp。`cpp-macos`（Apple clang、実験）は PR では動かさない設定なので skipped で、まだ一度も動いていない（`main` への push か手での実行で初めて動く。D0023-6）。README・building.md・TODO の「未確認」をこの結果に直した。

## CRLF のソースを固定するテスト（2026-12-09T00:09Z）

レビュー（談話室スレッド 1 #2603〜#2610）で、`.gitattributes` の `eol=lf` が外れたときや Windows のエディタで保存したソースを、テストが何も固定していないと指摘された。挙動はもともと安全側（字句解析器は CR を空白として読み飛ばし、文字列リテラルの中の CR は「line break in string literal」のエラー）だが、変わっても気づけなかった。`internal/syntax/crlf_test.go` に 2 本足した。

- `TestCRLFSource`: `examples/*.rist` と `examples/atcoder/*.rist` の全部を CRLF に直して、LF 版と同じトークンが同じ位置で出ることを確かめる。
- `TestCRInStringLiteral`: リテラルの中の `\r`・`\r\n`・閉じない `\r` がエラーになる。

確認: `go test ./internal/syntax` が通る。`isSpace` から `'\r'` を外すと `TestCRLFSource` が失敗することを手元で確かめて元に戻した（ミューテーション確認）。
