# ADR 0023 — CI でのブラウザ E2E と他の OS での試験

- 状態: 提案（2026-12-08）。**どのプラットフォームを「対応」とするかは決めない**（[ADR 0019](0019-release-and-compatibility.md) の D0019-4。2026-12-22 に答え済み、下の見直し条件の追記）。この ADR は CI で「確かめる」範囲だけを扱う。下の「オーナーに決めてほしいこと」（D0023-1〜6）。
- 関連: [ADR 0016](0016-language-packs.md)（ブラウザの確認 `scripts/check-page-browser.mjs` を入れた）、[ADR 0019](0019-release-and-compatibility.md)、[ADR 0021](0021-page-wasm-reinstantiation.md)、[docs/building.md](../building.md)、[CONTRIBUTING.md](../../CONTRIBUTING.md)、[作業報告](../work-logs/2026-12-08-ci-platforms.md)

## 背景

[ロードマップ](../roadmap.md)の Phase 7 は「CI/E2E」と「第三者が対応 OS でビルドを再現できる」ことを求めている。TODO の Phase 7 の行の残りに「macOS・Windows・arm64 の確認」「E2E の拡充」がある。

- ページをブラウザで動かす確認（`scripts/check-page-browser.mjs`。辞書の表示、パックの切り替え、魔法陣の見出し、例の読み込み、重い実行の後の WASM の作り直し）は、Playwright が無いと `browser check: skipped (no playwright)` と出て、CI では一度も動いていなかった。CI に Playwright を入れていなかったから。
- CI は GitHub の `ubuntu-24.04`（Linux x86-64）だけで動いていた。macOS・Windows・arm64 では、Go のテストも一度も動いていない。

## 調べたこと（コードを読んで。2026-12-08）

他の OS で問題になりうる所を探した。macOS・Windows はこの環境で動かせないので、クロスコンパイル（`GOOS=windows/darwin`、`GOARCH=amd64/arm64` の `go vet ./...`・`go build ./...`・パッケージごとの `go test -c`）と、読んだうえでの推論にとどまる。

| 項目 | 見つけたこと | 扱い |
|---|---|---|
| 改行 | テストはバイトで比べる（`examples/*.out`、C++ のゴールデン、パックのゴールデン、`packs/*.tsv`）。Windows のランナーは `core.autocrlf=true` なので、そのままでは CRLF で取り出され、全部失敗する。今の追跡ファイルは `internal/compiler/testdata/input.in`（わざと CRLF の行を持つ、`readLine` が最後の `\r` を落とす確認。[ADR 0007](0007-standard-input.md)）を除いて LF だけ（`git ls-files --eol`） | `.gitattributes` に `* text=auto eol=lf`、`input.in` は `-text` |
| パスの区切り | `filepath.Glob` は Windows で `..\..\examples\x.rist` を返す。`internal/recogeval` はこの名前を雑音の種（`seedFor`）に使っていたので、Windows だけ別のデータ集合になる | `filepath.ToSlash` してから使う（Linux では何も変わらない） |
| OS の文面 | `internal/lexicon/packdata` のテストが「無いファイル」の誤りを `no such file` という文面で比べていた。Windows では `The system cannot find the file specified.` | ファイル名を比べ、種類は `errors.Is(err, fs.ErrNotExist)` で確かめる |
| 外のコマンド | `sh`・`g++` を呼ぶテストは、`RISTA_CPP_DIFF` を設定したときだけ動く差分テスト（`internal/compiler/cpp*_test.go`）だけ。ほかに `exec.Command` はテストにも本体にも無い | 既定の `go test ./...` は C++ 処理系なしで通る |
| 権限・一時ファイル | ファイルの権限を変えるテスト、`/tmp` の決め打ち、`os.Pipe`、記号リンクは無い。一時ファイルは `t.TempDir()` | 問題なし（推論） |
| ファイル名 | 大文字小文字だけが違うファイル名、Windows で使えない文字（`:*?"<>|`）、記号リンクは無い（`git ls-files`） | 問題なし |
| 標準入出力と終了コード | `cmd/rista` のテストは `run(args, stdin, stdout, stderr)` を同じプロセスで呼ぶだけで、OS の標準入出力・終了コードを通していなかった | 新しい `cmd/rista/process_test.go`: テストのバイナリ自身を `rista` として別プロセスで動かし（`TestMain`、環境変数 `RISTA_TEST_AS_COMMAND` に決まった合言葉の値。開発者のシェルに同じ名前の変数が残っていても、`1` などでは働かない）、全部の例の標準出力が `.out` とバイトで同じ（CRLF にならない）こと、終了コード 0・1・2 を確かめる。`go build` は要らない |
| 標準入力の CRLF | `readLine` が `\r` をどう扱うかは仕様（ADR 0007）の問題で、変えていない。例の `.in` は LF（`.gitattributes` で保つ） | 変えない |
| シェルスクリプト | `scripts/*.sh`・`tools/check.sh` は POSIX sh・`sha256sum`・`cmp`・TinyGo の deb を前提にする | Windows では動かさない（下の決定 2） |
| 生成 C++ | arm64 の Linux では `char` が符号なし。Apple clang は libc++ を使う。生成 C++ の `readFloat` は `double` の `std::from_chars`（`std::chars_format::general`、`internal/cppgen/float.go`）を使うが、libc++ が浮動小数点の `from_chars` を入れたのは新しい版（LLVM 20 と記憶している。未確認）で、Apple clang の libc++ には無いかもしれない。arm64 macOS の AddressSanitizer は標準エラーに `malloc: nano zone abandoned ...` と出すことがある | 決定 3 |

## 選択肢

### ブラウザを動かす道具

| 案 | 長所 | 短所 |
|---|---|---|
| **Playwright（採用）** | 今の `check-page-browser.mjs` がそのまま動く（`page.route` で辞書の JSON を差し替える確認を含む）。版ごとにブラウザの版が決まる。`--only-shell` で headless shell だけを入れられる | npm の依存が 2 つ（`playwright`・`playwright-core`、Apache-2.0）。ブラウザは Playwright の配布元から毎回ダウンロードし、そのハッシュをこのリポジトリでは照合していない（Playwright の版で中身が決まることに頼る）。Chromium だけ |
| Puppeteer | Chrome for Testing を入れる。CDP で `page.route` に近いこと（request interception）ができる | スクリプトを書き直す。依存の数は Playwright より多い。今の確認で得るものは増えない |
| WebDriver（ランナーの Chrome と chromedriver を HTTP で直接） | npm の依存なしにできる | 応答の差し替えが古典的な WebDriver に無い（BiDi の network intercept は実装の差が大きい）。ランナーのイメージの Chrome の版は固定できない。スクリプトを大きく書き直す |
| 入れない（今のまま skip） | 費用なし | ページの退行（パックの切り替え、XSS の確認、WASM の作り直し）が CI で見つからない。Phase 7 の E2E が進まない |

### Playwright の版の固定

| 案 | 長所 | 短所 |
|---|---|---|
| **`tools/e2e/package.json` と `package-lock.json`（採用）** | 版を厳密に固定し、lockfile の `integrity`（sha512）を npm が照合する。リポジトリのルートは依存なしのまま。`npm ci` で 2 パッケージ、手元で 1 秒未満 | スクリプトがルートの外の `node_modules` を見つけるために `NODE_PATH=tools/e2e/node_modules` が要る |
| `npx playwright@1.63.0` | ファイルが増えない | 推移的な依存のハッシュをリポジトリに残せない。`check-page-browser.mjs` が `require` で見つけられない（npx のキャッシュは `NODE_PATH` に無い） |
| ルートに `package.json` | `NODE_PATH` が要らない | 「npm のパッケージは要らない」という今のルートの約束を崩し、利用者全員の目に入る |

### 他の OS の組み合わせ

| 案 | 長所 | 短所 |
|---|---|---|
| **`macos-latest`（arm64）・`windows-latest`（x86-64）・`ubuntu-24.04-arm`（arm64）で `go vet`・`go test`・`go build`（採用）** | 3 つの OS と 2 つの CPU を 3 ジョブで覆う。Go の部分（CLI、インタプリタ、コンパイラ、例）は TinyGo なしで確かめられる | macOS x86-64・Windows arm64 は覆わない。TinyGo・WASM・ページは Linux x86-64 だけ |
| クロスコンパイルだけ | 費用がほぼ無い | 実行時の違い（改行、パス、終了コード）を見つけられない |
| 全部の OS で `tools/check.sh` | 一番広い | TinyGo の導入（deb）と POSIX sh を前提にしていて、Windows では動かない。macOS で TinyGo を入れる手順を新しく持つことになる。時間が数倍 |
| `macos-13`（x86-64）も足す | Intel の Mac も覆う | x86-64 の macOS ランナーは GitHub が順に廃止している。費用が増える |

### キャッシュ

| 案 | 長所 | 短所 |
|---|---|---|
| **キャッシュしない（採用）** | 鍵の管理が無い。キャッシュの汚染を心配しなくてよい | 毎回 npm の 2 パッケージ、headless shell と `--with-deps` の apt を取ってくる |
| `~/.cache/ms-playwright` をキャッシュする | ブラウザのダウンロードが無くなる | `--with-deps` の apt はキャッシュできず、節約は数十秒の見込み（未計測）。鍵を Playwright の版に結びつける手間 |

## 決定

### 1. ジョブ「Browser E2E」（`browser`）

- `ubuntu-24.04` で、`check` と同じ手順で TinyGo を入れる（SHA-256 の照合を含む。手順はローカルの composite action `.github/actions/setup-tinygo` に移し、`check` と共有した）。
- `npm ci --prefix tools/e2e --ignore-scripts` で `tools/e2e/package-lock.json` の Playwright 1.63.0 を入れ、`playwright install --with-deps --only-shell chromium` で headless shell と依存の apt パッケージを入れる。
- 2 つの WASM（`sh scripts/build-wasm.sh`、`sh scripts/build-wasm.sh go`）を作り、`sh scripts/check-browser.sh dist dist-go` を動かす。
- 環境変数 `NODE_PATH=tools/e2e/node_modules`（`check-page-browser.mjs` は `createRequire` で `playwright` を読む。CommonJS の解決なので `NODE_PATH` が効く）と `RISTA_REQUIRE_BROWSER=1`。
- 新しい `scripts/check-browser.sh DIST...` が、Playwright を読めなければ `browser check: skipped (no playwright)` と出して 0 で終わる。ただし `RISTA_REQUIRE_BROWSER=1` なら 1 で失敗する。`dist/index.html` が無いときも失敗する。こうして、このジョブは「ブラウザを動かさずに通る」ことがない。`tools/check.sh` も同じスクリプトを呼ぶ（`check` ジョブでは Playwright が無いので skip と出る。これは今までどおり）。
- `timeout-minutes: 15`。キャッシュしない。

**2026-12-22 の追記**（D0017-8 = B で、Phase 3 を終える前に Firefox・Safari・タッチを確かめることになったため）: ジョブを Chromium・Firefox・WebKit の 3 つの行列にした。

- 動かすブラウザは `RISTA_BROWSERS`（既定は `chromium`）で選ぶ。手元は Chromium だけで動き、動かさなかったブラウザの名前を最後に出す。名前を挙げたブラウザが入っていなければ失敗する（skip しない）。空や知らない名前も失敗する。Chromium のジョブの名前は変えていない。
- ページとエディタの確認は、マウスのほかにタッチ画面のコンテキスト（`hasTouch`）でタップでも動かす。文字盤の確認は両方を自分で動かす。`timeout-minutes` は 20 にした。
- Chromium だけで確かめること: 古い WASM のメモリの解放（GC を呼ぶ手段が Chromium にしかない）、指でのドラッグ（Playwright に無く、Chromium の DevTools の命令で送る。ほかのブラウザのドラッグはマウス）。各スクリプトは確かめなかったことを `not checked` や `"drag":"mouse"` と出す。
- **Playwright の WebKit は Safari そのものではない**。同じエンジンの Linux 向けのビルドで、macOS・iOS の Safari の画面・キーボード・ダウンロードの動きは確かめられない。
- 結果（2026-12-22、[CI](https://github.com/naki0227/rista/actions/runs/50955505527)、head 315cd73）: 3 つとも通った。Firefox は最初から通り、WebKit は 4 回落ちてから通った。そのうち 2 つはエディタの不具合で、直した（[作業報告](../work-logs/2026-12-22-rune-palette.md)）。作業環境には Firefox と WebKit が無いので、動かすのは CI だけ。
- `scripts/check-browser.sh` は、1 つの確認が落ちても残りを動かし、最後に失敗する。1 回の CI で落ちるものを全部見るため。
- D0023-4 は同じ日に「続ける」と答えをもらった（問い 4）。どのブラウザを「対応」と約束するかは D0019-4 のままで、変えていない。

### 2. ジョブ「Go tests」（`platforms`）の行列

- `macos-latest`（arm64）、`windows-latest`（x86-64）、`ubuntu-24.04-arm`（arm64）。`fail-fast: false`（1 つの OS の失敗で他を止めない）。
- 各 OS で `go vet ./...`、`go test ./...`（例を同じプロセスで動かす `TestExamples` と、別プロセスで動かす `TestExamplesProcess`・`TestExitStatusProcess` を含む）、`go build ./...`。
- `gofmt` は `check` で 1 回だけ。race・TinyGo・WASM・ページは Linux x86-64 だけ。
- これは**確かめる**だけで、どの OS を「対応」とするかは D0019-4 のまま決めない。

### 3. 生成 C++ は OS ごとに決める

- **`ubuntu-24.04-arm`**: `scripts/check-cpp.sh`（GCC、サニタイザつき）と差分テスト（`RISTA_CPP_DIFF=200`）を動かす。arm64 では `char` が符号なしなので、生成 C++ の文字の扱いの違いが出るならここで出る。手元では x86-64 の g++ に `-funsigned-char` を足して同じ確認を通した（作業報告）。
- **`TestCPPSpeed` は他の OS では動かさない**。時間の上限は `ubuntu-24.04`（x86-64、g++ 13.3）で測った値なので、別の CPU では意味が無い。
- **macOS**: 別のジョブ「Generated C++ with Apple clang (experimental)」（`cpp-macos`）で、`CXX=clang++` の `check-cpp.sh` と差分テストを動かす。Apple clang と libc++ ではまだ一度も試していないので、`continue-on-error: true`（ジョブは失敗と表示されるが、ワークフローは失敗にしない）。一度通ったら普通のジョブにする（見直し条件）。
  - 通るまでは PR では動かさず、`main` への push と手での実行（`workflow_dispatch`）だけにする（`if: github.event_name != 'pull_request'`）。失敗が見込まれるジョブが毎回の PR に赤く出ると、赤い確認を見過ごす癖がつくため。
  - 環境変数 `MallocNanoZone=0`。arm64 macOS の AddressSanitizer が標準エラーに出しうる `malloc: nano zone abandoned due to inability to reserve vm space.` を止める。`check-cpp.sh` は例の標準エラーが空であること、ゴールデンの `.err` とバイトで同じことを求めるので、これが出ると全部失敗する。
  - **失敗が見込まれる点**: (a) 生成 C++ の `readFloat` が使う `double` の `std::from_chars` が Apple の libc++ に無ければ、Float を使うゴールデン・例のコンパイルが失敗する。`check-cpp.sh` は `RISTA_CPP_DIFF` で動くテストではないので、skip で済ませる道は無い。直し方（生成 C++ の意味を変えずに補助関数を書き直す、Homebrew の LLVM を使う、macOS では生成 C++ を試さない）はオーナーに聞く（D0023-6）。(b) `-Wpedantic -Werror` の警告が GCC・Clang 18 と違う可能性。どれも手元で試せないので、最初の実行の結果で決める。
  - 差分テスト（`RISTA_CPP_DIFF` で動く）だけが libc++ で失敗したら、生成 C++ の意味を変えずに直すか、理由を書いて skip する。
- **Windows**: 生成 C++ は試さない。`check-cpp.sh` は POSIX sh で、サニタイザのフラグも GCC/Clang のもの。MSVC や MinGW での確認は別の判断（D0023-3）。

### 4. 改行とパス

- `.gitattributes` で全部のテキストを LF で取り出す。`input.in` だけ `-text`。
- テストを OS に合わせて直した所は 2 つ（`internal/recogeval/data_test.go` の `ToSlash`、`internal/lexicon/packdata/packdata_test.go` の `errors.Is`）。どちらも Linux での結果は変わらない。仕様（`readLine` の `\r` など）は変えていない。

## テスト

- `scripts/check-browser.sh` の 3 つの道筋（Playwright あり → 2 つの DIST で実行、なし → skip で 0、なし＋`RISTA_REQUIRE_BROWSER=1` → 1）を手元で確かめた（作業報告）。
- `cmd/rista/process_test.go` を足した。Linux で通ることは確かめた。Windows・macOS で通るかは GitHub の CI で初めてわかる。

## 費用（見込み。未計測）

- 公開リポジトリの標準ランナー（`ubuntu-24.04`・`ubuntu-24.04-arm`・`macos-latest`・`windows-latest`）は、執筆時点の GitHub の案内では無料。非公開のフォークでは分の倍率がかかり（macOS が最も高い）、`ubuntu-24.04-arm` は非公開リポジトリでは標準ランナーとして使えないことがある。料金と提供の条件は変わるので、正本は GitHub の文書。
- 1 回の PR で増えるジョブは 4 つ（`browser`、`platforms` ×3）。`cpp-macos` は `main` への push と手での実行だけ。`browser` は TinyGo の導入・2 つの WASM のビルド・ブラウザの確認で数分、`platforms` はそれぞれ `go test ./...` の数分と見込む。実際の時間は最初の CI の実行で測り、作業報告に足す。

## 欠点

- npm の依存が増える（CI と、ブラウザの確認をしたい人の手元だけ。ルートと成果物には入らない）。Playwright のブラウザ（headless shell）のダウンロードはこのリポジトリでハッシュを照合していない。`--with-deps` が入れる apt のパッケージも版を固定せず、ランナーの apt の署名の確認に頼る。
- GitHub の action（`actions/checkout@v5` など）はタグで指定していて、コミットの SHA で固定していない（この変更の前からそう）。SHA で固定するかは D0023-5 と一緒に考える。
- 実機の Safari での退行は見つからない（Firefox と Playwright の WebKit は 2026-12-22 に足した。上の追記）。
- macOS・Windows では TinyGo・WASM・ページ・シェルスクリプトを試さない。macOS x86-64・Windows arm64 は試さない。
- Apple clang のジョブは、通るまで失敗を見逃しうる（`continue-on-error`）。PR では動かないので、PR が macOS の生成 C++ を壊しても、`main` に入ってから気づく。
- 他の OS のジョブが不安定（ランナーの混雑、Windows の遅さ）だと、PR の待ち時間が延びる。

## オーナーに決めてほしいこと

1. **D0023-1**: 新しいジョブ（`browser`、`platforms` の 3 つ、`cpp-macos`）を、ブランチ保護の必須の確認にするか。提案: `browser` と `platforms` は数回続けて通ったら必須にする。`cpp-macos` は実験の間は必須にしない。ブランチ保護の設定はオーナーの操作。
2. **D0023-2**: CI の分の使い方。他の OS のジョブを毎回の PR で動かすか、`main` への push と定期実行だけにするか。提案: 公開リポジトリで無料の間は毎回の PR。**この変更は、答えが出るまでの仮の既定として毎回の PR で動かす**（ワークフローの 1 行で戻せる）。これは決定ではない。
3. **D0023-3**: Windows で生成 C++ を試すか（MSVC・MinGW・clang-cl のどれか）。提案: 試さない（AtCoder の提出先は GCC/Clang）。
4. **D0023-4**: **答え（2026-12-22）: 続ける**。Chromium・Firefox・WebKit を毎回の CI で動かす。WebKit でエディタの不具合が 2 つ見つかったので、開発側のおすすめを「Chromium だけ」から変えて聞き直した。もとの問い: ブラウザの確認を Firefox・WebKit にも広げるか。提案: 今は Chromium だけ。対応するブラウザは D0019-4 で決める。
5. **D0023-5**: Playwright の版の上げ方。提案: 手で上げる（`tools/e2e` で `npm install playwright@<版> --save-exact` し、lockfile を見て PR）。Dependabot などの自動化は新しい設定なので、入れるなら別に判断する。あわせて、GitHub の action をコミットの SHA で固定するか。
   - 別案（談話室の指摘、2026-12-08、未採用・未検証）: `browser` ジョブを Playwright 公式のコンテナイメージ（`mcr.microsoft.com/playwright:v1.63.0-noble`）で動かし、`@sha256:<digest>` で固定する。`--with-deps` の apt とブラウザのダウンロードがイメージにまとまり、版が固まる。イメージのタグは lockfile の Playwright と同じ版でなければブラウザが見つからない（Playwright の Docker の説明）。digest で固定するとタグが更新されても気づかないので、採るなら更新の手順を決める: (1) `tools/e2e` の Playwright を上げる、(2) 同じ版のタグのイメージの digest を取り直す、(3) `ci.yml` の `container:` を両方そろえて1つの PR にする。digest の取得とコンテナでの TinyGo の導入（今の `setup-tinygo` は `sudo dpkg` を使う）は試していない。
6. **D0023-6**: Apple clang の libc++ で生成 C++ が通らないとき（とくに `double` の `std::from_chars` が無いとき）どうするか。案: (a) 生成 C++ の補助関数を、意味（受け付ける綴りと値）を変えずに libc++ でも通る形に書き直す、(b) macOS の CI だけ Homebrew の LLVM（新しい libc++）を使う、(c) macOS では生成 C++ を試さない。提案: 最初の `cpp-macos` の結果を見てから決める。生成 C++ の提出先（AtCoder）は GCC/Clang の Linux なので、(c) でも提出には影響しない。

どのプラットフォームを「対応」とするかは D0019-4（[ADR 0019](0019-release-and-compatibility.md)）で、この ADR は決めない。

## 見直し条件

- `cpp-macos` が一度通ったら、`continue-on-error` と `if: github.event_name != 'pull_request'` を外して普通のジョブにする。libc++ だけの失敗が見つかったら、D0023-6 の答えに従って直すか、試さない理由をこの ADR に足す。
  - 2026-12-16 の追記: `cpp-macos` は 2026-12-15 に、差分テストの時間上限（`go test -timeout`）を 50 分に上げて初めて通った（run 49525126275。それまでの失敗は既定の 10 分で切れていただけで、結果の食い違いは無かった）。libc++ だけの失敗は出なかったので D0023-6 の場面は起きていない。オーナーの答え（2026-12-16「普通のジョブに書いてもらっていい」）で `continue-on-error` と `if: github.event_name != 'pull_request'` を外し、名前の「(experimental)」も外した。PR ごとに macOS のジョブが約 35 分増える。
- D0019-4 の答えで対応の OS が決まったら、行列をそれに合わせる（対応しない OS を外す、または対応する OS で `tools/check.sh` 相当まで広げる）。
  - 2026-12-22 の追記: D0019-4 の答えは A（Linux x86-64 はすべて対応、ほかの 3 つの OS は CLI を CI で確かめている、ブラウザは Chromium 系）。今の行列のとおりなので、ジョブは変えない。D0023-1〜5 は未回答のまま。
- `browser` のジョブが 10 分を超えるようになったら、ブラウザのキャッシュか、`check` の `dist/` を成果物として受け渡す形を考える。
- Playwright の版を上げて headless shell の挙動（`--js-flags=--expose-gc` など）が変わったら、`check-page-browser.mjs` と一緒に見直す。
- E2E を拡げる（認識・エディタの画面）ときは、`tools/e2e` の Playwright を使い、同じ `RISTA_REQUIRE_BROWSER` の約束に乗せる。
