# 作業報告: ステップ実行のデバッガの段階 0・1（ADR 0018、Go のコア）

- 日時: 2026-12-08 12:07〜12:42 UTC 頃（`date -u` で取得。基準のビルドから最後の検証まで。検証の時刻は下の表）
- ブランチ: `claude/step-debugger`（`claude/spatial-editor` の HEAD 52259bc の上。コードと文書の2つのコミット）
- 設計と判断は [ADR 0018](../adr/0018-step-debugger.md)（提案。オーナーの確認待ち）。段階 0・1 は主の WASM をほとんど変えず（+64 バイト以下）、オーナーの判断が要る問い（Q1〜Q8）を先に決めない。

## 目的

ページでステップ実行を作る前に、Go のインタプリタを「文の前で止まり、後で続きから走る」形にし、止まった位置・呼び出しの枠・変数の値を取れるようにする。ふつうの実行（タグなしのビルド）の出力・誤り・上限・速さ・WASM の大きさは変えない。

## 変更

- **段階 0**: `internal/interp/circle_equiv_test.go`（新規、タグなし）。例 6 本と入れ子のプログラムを、線形のソースと「`FromProgram` → 配置 → `LowerDiagram`」で下ろした魔法陣とでコンパイルし、命令・定数・関数の表が同じで、魔法陣の位置がすべて図の ID であることを確かめる。試作 dbg-spatial の `zz_` の試験を移したもの。
- **段階 1（タグ `ristadebug` の内側）**:
  - `debug_on.go`・`debug_off.go`: `const debugBuild`。タグなしでは false で、コンパイラが `if debugBuild && …` の枝を消す。
  - `debug_tables.go`（タグなし。コンパイラが埋める表）: 止まる位置 `stmts`、変数の範囲 `vars`（関数・スロット・`from`〜`to`・名前・型）、開いている変数の添字のスタック `open`、関数名、`fnAt`（二分探索）。
  - `debug.go`: `Session`（`Debug`・`Step`・`Done`・`Err`・`Output`・`Steps`・`Pos`・`Frames`）、`Frame`・`Var`。
  - `debug_show.go`: `show`。静的型で値を表示し、幅で切る（長い String は見せる分だけ復号し、長い配列は入る要素だけ見る）。Heap・Set・Map は「(size n)」。
  - `code.go`: `opStmt` を `opMapGet` の後（`opConcat` の下）に足した。増減なし。
  - `compile.go`: `compileWith(prog, info, dbg)`。文（Block・FuncDecl・For を除く）と FOR の `l.start` に `opStmt`。変数は格納の次の命令から、引数は関数の入口から、ブロックの終わり（引数は関数の終わり）まで。
  - `builtin.go`: `default` の中で `opStmt` を扱う（`case` は足さない）。`vm.go`: 止めは誤りの道で返し、再開は `m.paused` で。`interp.go`: `pc`・`base`・`steps`・`paused`。
  - `internal/compiler/debug.go`: `(*Compiled).Debug(input)`。
  - 試験: `debug_test.go`（`TestDebugStackInvariant`・`TestDebugMatchesRun`・`TestDebugLimitsMidStep`・`TestDebugRestartDeterminism`・`TestDebugCircleEqualsLinear`）、`debug_trace_test.go`（`TestDebugTraceGolden`・`TestShow`）、`debug_pace_test.go`（`TestDebugPaces`、TinyGo 以外）、`internal/compiler/debug_test.go`（`TestDebugMatchesRunGenerated`、progGen の乱数のプログラム）。`vm_test.go` の `TestStackBalance` は、タグなしでは `opStmt` を除き、タグありでは全プログラムをデバッグ用のコードでも走らせる。
- **CI**: `tools/check.sh` に `go vet -tags ristadebug ./...`、`go test -tags ristadebug ./internal/...`、`CGO_ENABLED=1 go test -race -tags ristadebug ./internal/interp/...`、`dist/rista.wasm` が 432,851 + 64 バイト以下の検査（レビューで、大きさを出すだけに変えた。下の「レビューへの対応」）。`.github/workflows/ci.yml` は `check` の仕事で `tools/check.sh` を動かすので変えていない。
- **文書**: ADR 0018（状態と「段階 1 で実装したこと」、確かめていないこと）、TODO の「認識とデバッグ」の行。

## 設計の判断

- **`run` の最初の数行は変えない**: 計画は「再開では `room` と上限の検査を飛ばす」。その形（`if` で分ける、別の関数に出す、変数を先に宣言する、の 4 通り）では、タグなしのベンチマークが 3〜10% 遅くなった（デバッグの枝はコンパイル時に消えるので、最初の数行の形の差で Go のコンパイラの出すループが変わったと考えている。原因は確かめていない）。元の数行のまま、`room` が `m.paused` のときに今のスタックを返し、その後で `pc`・`base`・`sp` を戻す形にした。上限の検査は再開のたびに通る（最初に通ったので結果は同じ）。
- **`base` を保存**し、深さ 0 から計算し直さない。`sp − locals == base` は試験で確かめる。
- **`opStmt` の位置**: 止まる位置は `stmts` の表に持ち、命令の `pos` は次の命令の位置に書き換える。最上位の枠が上限を超える誤りは `pos[0]` で報告するので、そうしないと `Run` と違う位置になる（試験で確かめた）。
- ELSE IF は If の文なので、そこで止まる。ELSE のブロックそのものでは止まらない。
- 止めの印は `\x00pause` の文字列と、タグありだけの `errPause`。`Session` の外には出ない。

## 測定

2026-12-08、TinyGo 0.45.0、Go 1.27.4、Node 24.23.0。

| | 前（HEAD 52259bc） | 後 |
|---|---|---|
| `dist/rista.wasm`（TinyGo、タグなし） | 432,851 | 432,821（−30 バイト） |
| 標準 Go の WASM（`GOFLAGS="-buildvcs=false -trimpath"`、タグなし） | 3,057,334 | 3,057,459（+125） |
| `dist-go/rista.wasm`（既定のビルド。パスと VCS の刻印で変わる） | — | 3,070,887 |
| TinyGo、タグ `ristadebug`（入口はまだ無いので `Session` は入らない） | — | 437,245 |

ふつうの実行の速さ:

- `go test -bench . ./internal/interp`（前と後のテストのバイナリを交互に 7 回、12:26:40〜12:27:40 UTC、最良、ns/op）: Loop 456,015 → 449,248、Calls 635,774 → 657,488（+3.4%）、Fib 356,245 → 349,466。Calls は同じバイナリでも回によって 633,966〜656,826 だった（前の版の 4 つの計測）ので、ばらつきの内側と見ている。
- node `dbg-time.mjs`（TinyGo の `dist`、各 7 回の最良を交互に 3 回、12:28:00〜12:28:16 UTC、ms）: 前 loop 68/68/66・calls 94/95/97・fib 40/40/40・arr 132/134/133、後 loop 65/71/69・calls 92/97/96・fib 40/41/40・arr 130/144/132。最良どうしで 66→65・94→92・40→40・132→130。
- 捨てた形（`run` の最初を変えたもの）の最良: Loop 489,674〜523,977、Calls 647,172〜715,317、Fib 352,341〜378,648。

タグなしの出力が変わらないこと: 前と後の `rista run` を、例 6 本・progGen の乱数のプログラム 3,000 本（種 70000〜72999）・上限に当たるプログラム 7 本（反復・スタック・出力・文字列・入力なし）の 3,013 本に、入力 `3 4 5` で動かし、標準出力・標準誤差・終了コードがすべて一致した（12:41 UTC 頃、最終の版で）。

## 検証

| コマンド | 結果 |
|---|---|
| `gofmt -l .` | 出力なし（12:39 UTC） |
| `go vet ./...`・`go vet -tags ristadebug ./...` | 成功 |
| `go test ./...` | 成功（14 パッケージ ok） |
| `go test -tags ristadebug ./internal/...` | 成功（interp 2.3 秒、compiler 7.9 秒） |
| `CGO_ENABLED=1 go test -race -tags ristadebug ./internal/interp/...` | 成功（10.9 秒、12:39:22〜12:39:35 UTC） |
| `sh tools/check.sh` | 終了コード 0（12:39:35〜12:40:41 UTC）。`wasmBytes` 432,821（TinyGo）・3,070,887（標準 Go）。ブラウザの検査（Playwright、Chromium 158）も `dist`・`dist-go` で実行 |
| `tinygo test -target wasm -opt z -stack-size 2MB -tags ristadebug -run '…' ./internal/interp` | ファイルを読まない 6 つ（`TestDebugStackInvariant`・`LimitsMidStep`・`RestartDeterminism`・`TraceGolden`・`TestShow`・`TestStackBalance`）が成功。例を読む 2 つは WASM にファイルが無いので動かない |
| `RISTA_DEBUG_GEN=20000 RISTA_DEBUG_GEN_SEED=50000 go test -tags ristadebug -run DebugMatchesRunGenerated ./internal/compiler` | 成功（2.5 秒。最初の形で） |

変異の確認（タグありの試験。戻した）: 再開の `base` を 0 にする、`opStmt` の位置を書き換えない、止めのあと `steps` を戻さない、ブロックの終わりを 1 つずらす、FOR で止まらない、引数を入口の次から見せる、`Steps` の数え方、呼び出し元の位置を 1 つずらす、Set の大きさを `len` にする、止める pc を 1 つずらす、再開で `room` がスタックを作り直す、の 11 個はどれも落ちた（レビュー前の報告で「13 個のうち 12 個」と書いたのは誤りで、11 個が落ち 1 個が生き残った）。変数の `from` を格納の位置にする変異は生き残る（格納の位置では止まらないので同じ動き）。

`scripts/check-cpp.sh` は動かしていない（C++ の生成は変えていない。CI の `cpp` の仕事で動く）。

## 未確認・残り

- （レビューで解消）TinyGo のビルドで止めている間に GC が来たときのペーサーの動きは、`TestDebugPausesDoNotPace` で確かめるようにした（下の「レビューへの対応」）。
- `go test -bench` の Calls の +3.4% がばらつきか本当の差かは、決めきれていない。
- WASM の大きさの予算は CI で検査しない（レビューへの対応）。予算と、マージ基点との比較を CI に入れるかはオーナーに確認したい（ADR 0018 Q1・Q8）。
- 段階 2 以降（WASM の入口・ページ）と、ADR 0018 の問い 1〜8 はオーナーの判断を待つ。Private Vault は参照していない。

## 次回の最初の作業

- `sh tools/check.sh` を走らせる。オーナーの ADR 0018 への返事（特に問い 1・3・4）を確かめ、段階 2 の `cmd/rista-wasm/debug.go`（タグ `ristadebug`）から始める。

## レビューへの対応（段階 0・1 のレビュー、2026-12-08）

- 日時: 2026-12-08、検証は 13:27:34〜13:32:35 UTC、この節を書いたのは 13:32:54 UTC（`date -u`）。修正を始めた時刻は取得していない。
- レビューの指摘 6 つのうち、5 は段階 2 の前に、と書かれていたが API の形が変わるので今入れた。飛ばした指摘は無い。

| 指摘 | 対応 |
|---|---|
| 1. `tools/check.sh` の大きさの固定の検査（432,851 + 64） | 外し、`dist/rista.wasm: N bytes (TinyGo 0.45.0, go1.27.4)` を出すだけにした。予算は ADR 0018 の決めないこと（Q1・Q8）で、CI の Go は `1.27.x` で動き、ほかの PR のマージでも落ちる。マージ基点との比較は CI の取得の深さ（`actions/checkout` は既定で 1）とビルド時間を増やすので、オーナーが予算を決めてから考える |
| 2. `show` が String の制御文字・双方向の文字・`᚜` をそのまま書く | `\n`・`\\`・`\᚜` はリテラルと同じ形で、C0・DEL・C1・U+2028/2029・双方向の制御文字（U+061C・200E/F・202A〜202E・2066〜2069）は `\u{202E}` の形で見せる。エスケープは幅で切るときも分けない。`TestShow` に 11 例。ADR 決定 6 と `debug_show.go` の説明を直した |
| 3. 終わった後の `Step` の試験が無い | `TestDebugStepAfterDone`（終わりと誤りの 2 本。終わった後の `Step(5)`×2・1・0・−1、止まっているときの `Step(0)`・`Step(-1)` で何も変わらない） |
| 4. 止めている間のペーサーの試験が無い | `TestDebugPausesDoNotPace`（TinyGo の WASM だけ。止めるたびに `runtime.GC()` を 2 回呼んでもヒープが増えない）。`tools/check.sh` で、ファイルを読まないデバッグの試験と一緒に `tinygo test -tags ristadebug` で動かす |
| 5. `Frames` の深さに限りが無い | `Frames(width, most)`：内側の most 個と最上位だけを作る。`Depth()` を足した。`TestDebugFramesDepth`（深さ 5,000 で most 0・1・3・Depth−1・Depth・Depth+5） |
| 6. 細かい不正確さ | 変異の数を直した（上）。ADR を「機械に `done` の欄は作らなかった」に。`Frames` の `v.fn == fn` は守りとして残し、注釈を書いた。`GOOS=js GOARCH=wasm go vet -tags ristadebug ./...` と、タグありの試験の `-timeout 5m` を `tools/check.sh` に足した |
| 推奨: 乱数の試験を取り込む | `debug_scope_gen_test.go`（生成）と `debug_scope_test.go`（`TestDebugScopes`、既定 100 本、`RISTA_DEBUG_SCOPES`・`RISTA_DEBUG_SCOPES_SEED`）。300 行を超えないように 2 つに分けた。既定を 100 本にしたのは、300 本で 10.6 秒（`-race` ではその約 10 倍）かかったため。100 本では 1.5 秒、`-race` で 9.8 秒 |

変異（新しい試験で確かめ、戻した。`go test -tags ristadebug ./internal/interp/`、`TestDebugPausesDoNotPace` だけ `tinygo test`）:

- 落ちた（15）: `Step` の `s.done ||` を除く（`TestDebugStepAfterDone`）、`Frames` の限りを除く・1 つずらす、`Depth` が最上位も数える（`TestDebugFramesDepth`）、双方向・C1・行の区切り・`᚜`・改行・`\` のエスケープを除く、ALM を双方向から除く、エスケープを分けて切る、省略記号の前で 1 文字だけ・何も除かない（`TestShow`）、`Step` から `pacer.Start()` を除く（`TestDebugPausesDoNotPace`、ヒープが 16,268,855 から 264,055,429 バイトに増えた）。
- 生き残った（1）: `Step` の `n <= 0` を `n < 0` にする。`Step(0)` は `opStmt` ですぐ止まり歩数も変わらないので、ホストでは同じ動き（違いは `pacer.Start()` を呼ぶことだけ）。

| コマンド（Go 1.27.4、TinyGo 0.45.0） | 結果 |
|---|---|
| `gofmt -l .` | 出力なし（13:27:34 UTC） |
| `go vet ./...`・`go vet -tags ristadebug ./...`・`GOOS=js GOARCH=wasm go vet -tags ristadebug ./...` | 成功（13:27:34〜13:27:36） |
| `go test ./...` | 成功（14 パッケージ ok、13:27:36〜13:27:44） |
| `go test -tags ristadebug ./internal/...` | 成功（interp 4.2 秒、compiler 8.2 秒、13:27:44〜13:27:53） |
| `CGO_ENABLED=1 go test -race -tags ristadebug ./internal/interp/...` | 成功（23.1 秒、13:27:53〜13:28:18） |
| `sh tools/check.sh` | 終了コード 0（13:28:20〜13:30:27）。`tinygo test -tags ristadebug` の 9 つの試験が成功（5.4 秒）。`dist/rista.wasm: 432821 bytes`（この対応の前と同じ。HEAD 52259bc の 432,851 から −30）、標準 Go 3,070,887。ブラウザの検査（Chromium 158）も `dist`・`dist-go` で実行 |
| `RISTA_DEBUG_SCOPES=2000 RISTA_DEBUG_SCOPES_SEED=100000 go test -tags ristadebug -run TestDebugScopes ./internal/interp/` | 成功（2,000 本のうち型の通る 1,228 本、759 本が実行時の誤りで終わり 126 本が上限。131.6 秒、13:30:23〜13:32:35） |

全体の検証（13:33〜13:47 UTC）: `sh tools/check.sh`・`-race`・g++ と clang のゴールデン（79 ok）と差分テストがすべて成功。clang の差分は、まとめた実行が時間切れで止まったので単独でやり直した。

次回の最初の作業は上と同じ（`sh tools/check.sh`、オーナーの ADR 0018 への返事、段階 2）。段階 2 の入口は `Frames(width, most)` と `Depth()` を使う。
