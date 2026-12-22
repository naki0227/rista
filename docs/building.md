# ビルドと検査の再現手順

第三者が Rista をビルドし、CI と同じ検査を手元で再現するための手順。ここに書いたコマンドと数値は、2026-12-08（`date -u` で取得、13:48〜14:12 UTC 頃。レビューで直した手順は 14:21〜14:23 UTC 頃に再実行）に下の「確かめた環境」で実際に実行して得たもの。「準備」の手順は [ci.yml](../.github/workflows/ci.yml) から写したもので、14:21 UTC にこの文書のとおり実行した（TinyGo 0.45.0・g++・clang は既に入っていた。SHA-256 の照合は成功し、`dpkg -i` は同じ版を入れ直し、`apt-get` は `libclang-rt-dev` だけを新しく入れた）。Go と Node.js の入れ方は確かめていない。貢献の流れは [CONTRIBUTING.md](../CONTRIBUTING.md)（英語）、脆弱性の報告は [SECURITY.md](../SECURITY.md)、版と互換性の方針（提案）は [ADR 0019](adr/0019-release-and-compatibility.md) を参照。

## 対応する環境

| 環境 | 状態 |
|---|---|
| Linux x86-64、Ubuntu 24.04（GitHub Actions の `ubuntu-24.04`） | **対応**（すべて）。CI で毎回すべての検査（`tools/check.sh`、race、生成 C++、ブラウザ）を確かめる（ブラウザの `browser` ジョブは 2026-12-08 に足した。最初の CI で通った（naki0227/rista#45 の CI、head 06620bf、2026-12-08）） |
| Linux x86-64、Ubuntu 24.04.5 LTS（4 CPU、メモリ 15 GB） | この文書の手順を実行して確かめた |
| macOS arm64（`macos-latest`）、Windows x86-64（`windows-latest`）、Linux arm64（`ubuntu-24.04-arm`） | **CLI を CI で確かめている**。`platforms` で Go の部分だけ（`go vet ./...`・`go test ./...`・`go build ./...`）を確かめる（2026-12-08 に足し、最初の CI で 3 つとも通った（naki0227/rista#45 の CI、head 06620bf、2026-12-08））。生成 C++ も、Linux arm64 では GCC、macOS では Apple clang（`cpp-macos`、2026-12-16 から普通のジョブ）で確かめる。Windows の生成 C++ は確かめていない。TinyGo・WASM・ページ・`scripts/*.sh` はこれらの OS では確かめていない（POSIX sh・`sha256sum`・`cmp`・TinyGo の deb を前提にしている） |
| 他のディストリビューション、macOS x86-64、Windows arm64 | **確かめていない** |
| ブラウザ | **最新の Chromium 系で確かめている。Firefox と WebKit も CI で毎回確かめている。Safari そのものは未確認**。CI の `browser` で、Playwright 1.63.0 の Chromium（headless shell）を使い自動で確かめる（2026-12-08 に足した。最初の CI で通った（naki0227/rista#45 の CI、head 06620bf、2026-12-08））。2026-12-22 に Firefox と WebKit のジョブとタッチの確認を足した（同じ日の CI で通った、head 315cd73）。Playwright の WebKit は Safari そのものではなく、Safari では確かめていない |

「対応」の意味は、オーナーが答えた問い D0019-4 の説明文のとおり「その環境で動くことを約束し、動かなければ直す」（答え A、2026-12-22、[ADR 0019](adr/0019-release-and-compatibility.md) 問い 4 に引用）。直す期限や、セキュリティの報告への応答の期限は約束していない（[SECURITY.md](../SECURITY.md)）。約束するのは Linux x86-64 だけで、「CI で確かめている」は約束ではない。どの環境でも Go 1.27 以降が要る（`go.mod` の `go 1.27.0`）。CI の範囲の決め方は [ADR 0023](adr/0023-ci-browser-and-platforms.md)（提案）。

## ツールの版

CI の版は [.github/workflows/ci.yml](../.github/workflows/ci.yml) が正本。

| ツール | CI | 確かめた版 | 備考 |
|---|---|---|---|
| Go | `1.27.x`（最新のパッチ） | go1.27.4 linux/amd64 | 1.27 以降が要る（`go.mod` は `go 1.27.0`。2026-12-22 に 1.23.0 から上げた）。それより古い Go（1.21 以降）は、既定の `GOTOOLCHAIN=auto` なら `go1.27.0` を自動で取りに行く |
| TinyGo | 0.45.0 | 0.45.0（LLVM 22.1.4、go1.27.4 を使う） | 公式の `tinygo_0.45.0_amd64.deb` を SHA-256 で照合する |
| Node.js | 24 | v24.23.0 | ルートに npm のパッケージは要らない。ブラウザの確認だけ `tools/e2e` の Playwright を使う |
| C++ | ランナーの `c++`（GCC 13）、続けて `clang++` | g++ 13.3.0、clang 18.1.3 | C++20。サニタイザに `libclang-rt-dev` が要る（clang） |
| Playwright + ブラウザ | `browser` だけ: `tools/e2e/package-lock.json` の Playwright 1.63.0 と、その版の Chromium headless shell・Firefox・WebKit（ジョブごとに1つ。Firefox と WebKit は 2026-12-22 の CI で通った） | Playwright 1.63.0、Chromium 158.0.8127.88（Firefox・WebKit は動かしていない） | `check` には入れない（ブラウザの確認は「skipped」と出る）。手元では任意 |
| Python 3 | 使わない | 3.13 | ローカルで `dist/` を配信するときだけ |

## 準備（Ubuntu 24.04 x86-64）

```sh
# Go 1.27.x（https://go.dev/dl/）と Node.js 24（https://nodejs.org/）を入れて PATH を通す
deb=tinygo_0.45.0_amd64.deb
dir=$(mktemp -d)
curl -fsSL -o "$dir/$deb" "https://github.com/tinygo-org/tinygo/releases/download/v0.45.0/$deb"
echo "f34269122b1dc0982f80d6a95483cffeecdb661f49e81b4307729dd7a33e96ce  $dir/$deb" | sha256sum -c -
sudo dpkg -i "$dir/$deb"
sudo apt-get install -y g++ clang libclang-rt-dev
go version && tinygo version && node --version
```

## CI の仕事を手元で再現する

リポジトリのルートで実行する。

### 1. `check`（整形・vet・テスト・ビルド・2つの WASM）

```sh
sh tools/check.sh
```

中身は [CONTRIBUTING.md の Checks](../CONTRIBUTING.md#checks) に一覧がある。要点: `gofmt`・`go vet`・`go test ./...`・`go build ./...`、ビルドタグ `ristadebug` のテストと race、`GOOS=js GOARCH=wasm go vet`、TinyGo の WASM 上のテスト（`./internal/pace` とデバッガの一部）、ページのスクリプトの検査、2つの WASM のビルドと同じ入力での一致（重い実行の後に WASM を作り直すこと、[ADR 0021](adr/0021-page-wasm-reinstantiation.md)、を含む）、辞書、魔法陣の変換の不変性、Playwright があればブラウザでの確認。最初の失敗で 0 以外で終わる。

実測: 2026-12-08 13:54:13 UTC から終了コード 0 で 140 秒、14:10:07 UTC から最終の状態で 117 秒。Playwright があったのでブラウザの確認も実行された（`{"browser":".../dist","chromium":"158.0.8127.88",...}` の行）。無い環境では `browser check: skipped (no playwright)` と出る。これは成功ではなく「実行していない」（CI では下の `browser` ジョブが skip を許さずに動かす）。

### 2. `race`

```sh
CGO_ENABLED=1 go test -race ./...
```

### 3. `cpp`（生成 C++ のコンパイルと実行）

```sh
sh scripts/check-cpp.sh
RISTA_CPP_DIFF=200 go test -run 'TestCPP(Input|Float|Builtin|Text|Heap|Set|Map|MapRef|Elem|Class)?Differential|TestCPPSpeed' -v ./internal/compiler
CXX=clang++ sh scripts/check-cpp.sh
CXX=clang++ RISTA_CPP_DIFF=200 RISTA_CPP_DIFF_SEED=100000 go test -run 'TestCPP(Float|Builtin|Text|Heap|Set|Map|MapRef|Elem|Class)?Differential|TestCPPSpeed' -v ./internal/compiler
```

`check-cpp.sh` は `internal/compiler/testdata/*.cpp.golden` を `-std=c++20 -Wall -Wextra -Wpedantic -Werror -fsanitize=address,undefined -fno-sanitize-recover=all` でコンパイルし、`.in` を標準入力にして実行し、`.out`・`.err`・終了コードが Go のインタプリタと同じか確かめる。続けて `cmd/rista` を `go build` し、`examples/*.rist` の生成 C++（`rista cpp`）を同じフラグでコンパイルし、`<name>.in` を標準入力にして実行し、標準出力が `examples/<name>.out` と同じで、標準エラーが空、終了コードが 0 か確かめる（`go` が要る。例 10 個の分で g++ 約 +9 秒、clang++ 約 +6 秒）。`RISTA_CPP_DIFF` は乱数で作るプログラムの数（未設定なら差分テストは skip）、`RISTA_CPP_DIFF_SEED` は最初の種。ただしクラスのプログラムを比べる `TestCPPClassDifferential` は、1 本の C++ のコンパイルに約 1 s かかるので `RISTA_CPP_DIFF` の半分（切り上げ）だけ比べる（200 なら 100 本）。`RISTA_CPP_DIFF` があるときは `TestCPPSpeed` も動き、テストの中で作った大きな入力（`[]String` の 100×10,000 の迷路、20 万回呼ぶ String の引数、2×10^6 個の Int の読み取り）で生成 C++ を `-O2` で動かし、時間の上限（遅かったころの生成 C++ が超える値）を超えたら失敗する（[atcoder-gaps.md](atcoder-gaps.md) の G-3・G-4・G-8）。`CXX` はコンパイラ（既定は `c++`）。

### 4. `browser`（ページをブラウザで確かめる）

`tools/check.sh` もブラウザの確認を呼ぶが、Playwright が無ければ skip する。CI の `browser` ジョブは Playwright を入れ、skip を許さない（[ADR 0023](adr/0023-ci-browser-and-platforms.md)）。CI と同じ手順（ブラウザの入手を除いて手元でも同じ）:

```sh
npm ci --prefix tools/e2e --ignore-scripts --no-audit --no-fund       # Playwright 1.63.0（lockfile の sha512 で照合）
tools/e2e/node_modules/.bin/playwright install --with-deps --only-shell chromium   # headless shell と apt の依存（sudo を使う）。ほかは firefox、webkit
sh scripts/build-wasm.sh && sh scripts/build-wasm.sh go
NODE_PATH=$PWD/tools/e2e/node_modules RISTA_REQUIRE_BROWSER=1 sh scripts/check-browser.sh dist dist-go   # RISTA_BROWSERS="chromium firefox webkit" で 3 つとも
```

- `scripts/check-browser.sh DIST...` は、DIST とブラウザ（`RISTA_BROWSERS`、既定は `chromium`）ごとに、ページ・デバッガ・エディタ・文字盤・読み取りの確認の画面（`scripts/check-recognize-browser.mjs` と、うっかり確認にならないことの `scripts/check-recognize-care.mjs`）・手で描く欄（`scripts/check-draw-browser.mjs`・`check-draw-care.mjs`、確認の画面との行き来の `check-draw-confirm.mjs`、ポインタの `check-draw-pen.mjs`）の確認を動かす（ページ・エディタ・文字盤・確認の画面・描く欄はタッチでも。指で描く確認は Chromium だけ）。挙げたブラウザが入っていなければ失敗する。DIST と相対の `NODE_PATH` は、呼んだ所のディレクトリから見たもの。Playwright を読めないと `browser check: skipped (no playwright)` と出して 0 で終わるが、`RISTA_REQUIRE_BROWSER=1` なら 1 で失敗する。`DIST/index.html` が無いときも失敗する。
- `NODE_PATH` は、ルートの外（`tools/e2e/node_modules`）の Playwright を `check-page-browser.mjs` の `require` に見つけさせるため。リポジトリのルートには `package.json` を置かない。
- 実測（この環境、ブラウザは入れ済み）は [作業報告](work-logs/2026-12-08-ci-platforms.md)。

### 5. `platforms`（macOS・Windows・Linux arm64 の Go）

各 OS で次を動かす（Windows の既定のシェルは PowerShell だが、どれもそのまま動く）。

```sh
go vet ./...
go test ./...
go build ./...
```

`go test ./...` は、例を同じプロセスで動かす `TestExamples` に加えて、テストのバイナリ自身を `rista` として別プロセスで動かす `TestExamplesProcess`・`TestExitStatusProcess`（`cmd/rista/process_test.go`）を含み、OS の標準入出力と終了コードを通す。Linux arm64 では続けて `sh scripts/check-cpp.sh` と、`TestCPPSpeed` を除いた差分テスト（`RISTA_CPP_DIFF=200 go test -run 'TestCPP(Input|Float|Builtin|Text|Heap|Set|Map|MapRef|Elem|Class)?Differential' -v ./internal/compiler`）を動かす。macOS の Apple clang では同じものを `CXX=clang++`・`MallocNanoZone=0`・`go test -timeout 50m` で動かす（`cpp-macos`。2026-12-15 に初めて通り、2026-12-16 から普通のジョブ）。`TestCPPSpeed` の時間の上限は Linux x86-64 で測った値なので、他の CPU では動かさない。

- 取り出しの改行は `.gitattributes`（`* text=auto eol=lf`）で LF に固定している。テストは `.out` やゴールデンをバイトで比べるので、Windows で `core.autocrlf=true` でも LF で取り出される必要がある。わざと CRLF を含む `internal/compiler/testdata/input.in` は `-text`。
- macOS・Windows はこの文書の書き手の環境では動かせない。クロスコンパイル（`GOOS=windows`・`darwin`）の `go vet`・`go build`・`go test -c` が通ることだけを確かめた。実行の結果は GitHub の CI で初めてわかる。

## 2つの WASM

WASM の標準は TinyGo（[ADR 0003](adr/0003-tinygo-wasm-distribution.md)）。標準 Go 版は比較用。

| | コマンド | 出力 | 実際のビルド | 大きさ（2026-12-08） |
|---|---|---|---|---|
| TinyGo 版（配信の本命） | `sh scripts/build-wasm.sh` | `dist/` | `tinygo build -target wasm -opt z -no-debug -stack-size 2MB -o dist/rista.wasm ./cmd/rista-wasm` | 432,809 バイト |
| 標準 Go 版（比較用） | `sh scripts/build-wasm.sh go` | `dist-go/` | `GOOS=js GOARCH=wasm go build -o dist-go/rista.wasm ./cmd/rista-wasm` | 3,071,159 バイト（この作業ツリーで、2026-12-08 17:56 UTC） |
| 標準 Go 版、刻印なし | `GOOS=js GOARCH=wasm go build -trimpath -buildvcs=false -o "${TMPDIR:-/tmp}/rista-go.wasm" ./cmd/rista-wasm` | `${TMPDIR:-/tmp}/` | — | 3,057,709 バイト |

- どちらも、ビルドしたツールチェーンの `wasm_exec.js`、`web/` のスクリプトとスタイル、`tools/packgen` が `packs/*.tsv` から作る辞書 `packs/<id>.json`、版の名前を埋めた `index.html` を同じディレクトリに置く。
- **標準 Go 版の大きさは、置き場所と VCS の刻印で変わる。** 既定の `go build` は、ビルドしたディレクトリのパスと git のリビジョン・変更の有無を埋める。版どうしを比べるときは `-trimpath -buildvcs=false`（または `GOFLAGS="-buildvcs=false -trimpath"`）で作る。実測（2026-12-08 17:56 UTC）: 同じソースを git の外の別のパスに写してビルドすると、既定の標準 Go 版は 3,071,434 バイト（作業ツリーでは 3,071,159）、`-trimpath -buildvcs=false` では両方 3,057,709 バイトで `cmp` も一致した。TinyGo 版は別のパスでも 432,809 バイトで `cmp` が一致した（他の版の TinyGo・Go では確かめていない）。
- **公開用のビルド**は `sh scripts/build-wasm.sh --release`（標準 Go 版は `--release go`）。コミットしていない変更があるか（`+dirty`）、リビジョンが分からなければ（`unknown`）、終了コード 1 で失敗し、出力先を空にしてから作る。既定のビルドは印を付けるだけで失敗しない。リリースの手順は [release-checklist.md](release-checklist.md)。
- 主の `rista.wasm` のほかに、使うときだけ読み込む WASM を 2 つ、どちらの版でも作る: デバッガの `rista-debug.wasm`（タグ `ristadebug`、[ADR 0018](adr/0018-step-debugger.md)）と、筆跡の認識器と認識の関門の `rista-recognize.wasm`（タグ `ristarecognize`、[ADR 0020](adr/0020-recognition.md)。TinyGo 581,396 バイト、`-stack-size 3MB`、2026-12-22）。後者は、ページの「読み取った魔法陣を確かめてから実行する」で最初に読み取りを確かめるときか、「魔法陣を手で描いて実行する」で最初に読み取るときに取得する。
- `tools/check.sh` は TinyGo 版の大きさを表示するだけで、上限で落とさない（予算はオーナーが決めていない）。大きさの変化は作業報告に記録する。
- TinyGo の goroutine のスタックは伸びない（wasm の既定 64 KB）。パーサ・型検査・コンパイラは構文木を再帰する。入れ子の上限（`internal/syntax` の `maxDepth` 200）ちょうどのプログラムで最大約 616 KB（615,792 バイト、魔法陣 1 つの中の 200 段の呼び出し）を使うので、`-stack-size 2MB`（`scripts/build-wasm.sh` の `stack_size`）はその 3.41 倍。あふれはその場で捕まらないため、`tools/check.sh` がタグ `ristastack` のビルド（`sh scripts/build-wasm.sh stack`、`dist-stack/`）で使う量を測り、2 倍を切ると失敗する（`scripts/check-wasm-stack.mjs`）。実行中のプログラムは再帰しない（[ADR 0011](adr/0011-stack-machine.md) の「スタックの大きさの見直し」）。

## ページをローカルで開く

```sh
sh scripts/build-wasm.sh
python3 -m http.server 8000 --bind 127.0.0.1 --directory dist
```

ブラウザで `http://127.0.0.1:8000/` を開く（ファイルを直接開く `file://` は確かめていない）。`.wasm` は `application/wasm` で配る必要がある（Python 3.13 の `http.server` はそうしていることを確かめた）。標準 Go 版は `--directory dist-go`。

## CLI

```sh
t=$(mktemp -d)                       # 作ったファイルはリポジトリの外に置く
go build -o "$t/rista" ./cmd/rista   # またはそのまま go run ./cmd/rista …
"$t/rista" run examples/answer.rist                      # インタプリタで実行（42 と true）
"$t/rista" run examples/dijkstra.rist < examples/dijkstra.in   # 標準入力を読むプログラム
"$t/rista" check examples/answer.rist                    # 構文と型の検査だけ
"$t/rista" fmt examples/answer.rist                      # 正規の整形を出す
"$t/rista" fmt -to younger examples/answer.rist > "$t/a.rist"  # 言語パックを変えて出す（新フサルク）
"$t/rista" run -pack younger "$t/a.rist"                 # パックを指定して読む
# 生成 C++ はふつうのネイティブのプログラム。隔離も実行の上限も無いので、信頼できないプログラムはインタプリタ（run）で動かす（SECURITY.md）
"$t/rista" cpp examples/answer.rist > "$t/answer.cpp" && c++ -std=c++20 "$t/answer.cpp" -o "$t/answer" && "$t/answer"
"$t/rista" packs                                         # 言語パックの一覧
"$t/rista" version                                       # 版・リビジョン・Go の版
```

- ファイル名に `-` を渡すとソースを標準入力から読む（そのときプログラムの入力は空）。終了コードはコンパイル・実行時エラーで 1、使い方の誤り（知らないパックを含む）で 2。
- `rista version` は `runtime/debug.ReadBuildInfo` の内容を出す。git の作業ツリーで `go build` すると、たとえば `rista v0.0.0-20261208134731-801bdab06114+dirty`、`revision: 801bdab…（全桁） (modified)`、`go: go1.27.4 linux/amd64`。`go run` や `-buildvcs=false` では `rista (devel)`・`revision: unknown` になる。リリースはまだ無いので、タグの版は出ない。
- 例の一覧は [examples/README.md](../examples/README.md)。

## 制約

- **実行の上限**（[ADR 0005](adr/0005-execution-limits.md)、[ADR 0011](adr/0011-stack-machine.md)。`internal/interp` の `DefaultLimits`）: FOR の反復 1,000,000 回、関数の呼び出し 1,000,000 回、出力 1 MiB、スタック 1,000,000 値、作った文字列の合計 16 Mi 文字、1回の実行で作った配列（`chars` の結果を含む）とコレクション（Heap・Set・Map）の要素の合計 2^24 個。CLI と WASM で同じ。上限はプログラムの意味ではなく実行環境の制限で、生成 C++ には無い。
- **CLI の読み込み**: ソース 1 MiB、プログラムの標準入力 64 MiB まで。
- **ページ**: WASM はメインスレッドで動く。ソースの大きさの上限はまだ無い（TODO.md）。重い実行の後に WASM のメモリは戻らない。TinyGo 版はヒープの空回りを自分の仕組みで止めている（[ADR 0014](adr/0014-collector-pacing.md)、オーナーの確認待ち）。
- **生成 C++**: C++20 の処理系が要る。サンドボックスではない（[SECURITY.md](../SECURITY.md)）。
- **魔法陣**: CLI は線形の `.rist` だけを読む。魔法陣の保存形式は未決定（[ADR 0017](adr/0017-spatial-editor.md)、提案）。
- **言語パック**: `latin` 以外の綴りは試案（[ADR 0016](adr/0016-language-packs.md)、提案）。
- ライセンス: コードは MIT（`LICENSE`）、文書・仕様・言語パックのデータは CC BY 4.0（`LICENSE-docs`）。範囲は [LICENSING.md](../LICENSING.md)（オーナーの決定 2026-12-11）。
