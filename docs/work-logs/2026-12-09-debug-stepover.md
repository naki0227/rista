# 作業報告: ステップ実行のデバッガのステップオーバー・アウト（ADR 0018、段階 4 の一部）

- 日時: 2026-12-09 02:20〜03:00 UTC 頃（`date -u` で取得。`tools/check.sh` は 02:49:20 UTC に開始。各時刻は作業環境の時計で、計測した時刻ではない）
- ブランチ: `claude/debug-stepover`（`claude/stack-note` = PR #48 の HEAD 8599596 の上。段階 0〜3 を含む。コミットはまだしていない）
- 設計と判断は [ADR 0018](../adr/0018-step-debugger.md)（提案。オーナーの確認待ち）の「段階 4（一部）で実装したこと」。オーナーの問い（Q1〜Q8）は決めず、選ぶ必要のあったところは ADR に「試案」と書いた。コレクションの中身の表示（Q6）と止まり点（Q7）は作っていない。

## 目的

ADR 0018 決定 1 の「ステップオーバー・アウトは段階 4 で、フレームの深さから作る」を実装する。関数を呼ぶ文を 1 歩ずつ追わずに越えたり、今より浅い所まで進めたりできるようにする（比べるのは深さだけ。下の「レビューでの指摘」）。主の WASM とふつうの実行は変えない。

## 変更

- `internal/interp/debug_over.go`（新規、タグ `ristadebug`）: `Session.StepOver(max)`・`StepOut(max)`・`StepTo(depth, max)` と、深さを追う `bases`・`follow`。
- `internal/interp/debug_over_test.go`（新規）: `TestDebugStepOverFilters`（例すべてで、オーバー・アウトの停止 = 1 歩ずつの停止を深さで絞ったもの。すべての停止で `follow` の深さ = `Depth()`）、`TestDebugStepOverBudget`（1・3・50 文に分けても同じ所に着く。着かないときはちょうど max 文進んで、より深い所にいる）、`TestDebugStepOverGolden`（再帰、FOR の条件の中の呼び出し、入れ子のブロックの中の RETURN、呼び出しの中の実行時の誤り、最上位のアウト）、`TestDebugStepOverEdges`（終わった後、max が 0 以下）、`TestDebugFollowDeep`（戻ったフレームと同じ `base` に別の呼び出し元から新しい呼び出しが来る場合、深さ 3,000 の再帰）。
- `cmd/rista-wasm/debug_over.go`（新規）: `ristaDebugStepOver([n])`・`ristaDebugStepOut([n])` と、途中のオーバー・アウトの目標。`cmd/rista-wasm/debug.go`: 登録、`n` の検査を `stepCount` に出して 3 つの入口で共有、開始・止める・1歩で目標を忘れる。
- `web/debug/session.mjs`: `continue(onState, how)` で `"over"`・`"out"` も 1 フレームに 10,000 文ずつ進め、`reached` で終わる。`web/debug/view.mjs`・`web/index.html`: ボタン「ステップオーバー」「ステップアウト」、途中で一時停止したときの状態の文。
- `scripts/check-debug-wasm.mjs`・`scripts/check-debug-browser.mjs`: 下の「検証」。`tools/check.sh`: ファイルを読まない新しい試験 3 つを TinyGo の `tinygo test` にも足した。
- 文書: ADR 0018、`TODO.md` の「認識とデバッグ」の行、この作業報告。

## 設計の判断と理由

- **1 文ずつ進めて深さを比べる**: 実行ループにも `opStmt` にも手を入れない（決定 2。主の WASM はバイト単位で同じ）。止まる位置が 1 歩ずつの停止の部分列になることが、定義からそのまま成り立つ。代わりに、機械に呼び出しの深さの数を持たせて `opCall`・`opReturn` で増減する案は、デバッグのビルドだけの分岐でも実行ループを変えるので選ばなかった。
- **深さは `base` の列で追う**: `Depth()` は全部のフレームをたどるので、深さ 100,000 の再帰では 1 文ごとに呼べない。呼び出しの最初に列を 1 回作り、1 文ごとに二分探索で直す。正しさは「2 つの停止の間に新しく入る呼び出しは高々 1 つ」に頼る（文のある関数のコードは `opStmt` から始まる）。前提が外れたと分かったときは全部たどり直す。前提を確かめる試験として、すべての停止で `Depth()` と比べる（例すべてと、取り違えやすい場合を作った `TestDebugFollowDeep`）。呼び出し元の `base` の確認を外す変異は `TestDebugFollowDeep` で、`chain[:i+1]` を `chain[:i]` にする変異は `TestDebugStepOverFilters` で落ちるのを見た。
- **最大の文数と続き**（試案）: ページが固まらないよう、1 回の呼び出しは最大 n 文（WASM で省くと 10,000）。着かなければ `reached: false`。WASM は目標の深さを覚え、次の同じ種類の呼び出しで続ける（Go のコアは状態を持たず `StepTo` に同じ深さを渡す）。「1歩」・もう一方・開始・止めるで忘れる。入口の引数は `ristaDebugStep` と同じにした。目標を忘れる・続けるを外す変異は、それぞれ node の検査で落ちるのを見た。
- **一時停止は「続ける」のボタン 1 つ**（試案）: オーバー・アウトの間も「続ける」が「一時停止」になる。オーバーの途中で一時停止すると「ステップの途中で止まっています（n 歩）。同じボタンで続きを進めます」と出す。

## レビューでの指摘（2026-12-09）

- **ボタンの説明と Go のコメントが動きと合わない**（本当だった）: 「ステップオーバー」の `title` は「今の呼び出しか呼び出し元の次の文まで進めます。呼び出した関数の中では止まりません」、「ステップアウト」は「今の関数から戻った先の文まで」、`StepOver`・`cmd/rista-wasm/debug_over.go` のコメントは「今の呼び出しか呼び出し元で止まるまで」と書いていた。実際は深さだけを比べるので、`g(1) + g(2)` の `g(1)` からのオーバーは `g(2)` の中（2:1、深さ 2、フレームは g n=2・f・最上位）で止まり、fib(2) が呼んだ fib(1) からのアウトは fib(3) が呼んだ fib(1) で止まる。ADR の定義（「深さが今以下の文の前」）とコードは合っていた。
  - 先に `TestDebugStepOverGolden` に `g(1) + g(2)` のオーバーとアウトを足して動きを確かめた（オーバーは `o 2:1 d2`。アウトは最初 `g(2)` で止まると予想したが、`f` に残りの文が無く深さ 1 の停止が無いので最上位の `print(x)`（8:1、深さ 0）まで進む。予想の方を直した）。この試験は動きを固定するもので、コードを変える前から通る。直したのは文の方なので、落ちる試験は作れなかった（ページの `title` の文面を検査する試験は足していない）。
  - 直したこと: コードは変えず（ADR の決定どおり深さで比べる）、`web/index.html` の 2 つの `title`、`StepOver`・`StepOut` と `cmd/rista-wasm/debug_over.go` のコメントを、深さで比べることと同じ深さの別の呼び出しで止まることを書く形に直した。ADR 0018 の「意味」に、同一性で比べない理由（実行ループを変えることになる。決定 2）と、gdb などとの違いを書き、オーナーの問い 2 に足した。
  - 直した後の検証: `gofmt -l .` は出力なし、`go test -tags ristadebug ./internal/interp/ -run TestDebugStepOver` 成功、`RISTA_REQUIRE_BROWSER=1 sh tools/check.sh` が終了コード 0（02:59:27〜03:02:45 UTC、`date -u`。`tinygo test` の `TestDebugStepOverGolden` を含む。ブラウザの検査は `dist`・`dist-go` の両方で Chromium 158.0.8127.88、skip なし）。WASM の大きさは変わらない（`dist/rista.wasm` 441,347、`dist/rista-debug.wasm` 473,920。コメントと `title` だけの変更）。

## 検証

| コマンド | 結果 |
|---|---|
| `gofmt -l .` | 出力なし |
| `go vet ./...`・`go vet -tags ristadebug ./...` | 成功 |
| `GOOS=js GOARCH=wasm go vet -tags ristadebug ./cmd/rista-wasm/` | 成功 |
| `go test ./...` | 成功（15 パッケージ ok、3 つは試験なし） |
| `go test -tags ristadebug ./internal/interp/... ./cmd/...` | 成功（interp 18.5 秒、cmd/rista 0.25 秒） |
| `tinygo test -target wasm … -tags ristadebug -run 'TestDebugStepOverGolden\|TestDebugStepOverEdges\|TestDebugFollowDeep'` | 成功（最初は `1 << 40` の定数が 32 ビットの `int` を超えてコンパイルできなかったので `1 << 30` にした） |
| `node scripts/check-debug-wasm.mjs dist dist-go` | 成功。`{"programs":24,"states":296,…}`（前は 10 本。オーバー・アウトの 14 本が増えた） |
| `RISTA_REQUIRE_BROWSER=1 sh scripts/check-browser.sh dist dist-go` | 成功（Chromium 158.0.8127.88、両方の版） |
| 主の WASM の比較（`cmp`、基点 8599596 を `git archive` で別のディレクトリに出してビルド） | TinyGo の `dist/rista.wasm` は同じ。標準 Go は `-trimpath -buildvcs=false` で同じ。既定のビルドの `dist-go/rista.wasm` は 18 バイト違う（3,094,830 と 3,094,848。ディレクトリと VCS の刻印の違いで、Go のファイルの差ではない） |
| `RISTA_REQUIRE_BROWSER=1 sh tools/check.sh` | 終了コード 0（02:49:20〜02:52:41 UTC）。タグ `ristadebug` の `internal/interp` 21.7 秒、`-race` 15.3 秒、`tinygo test` 2.7 秒。ブラウザの検査は `dist`・`dist-go` の両方で実行（Chromium 158.0.8127.88、skip なし） |
| 変異: ページのループを `reached` で終えず `done` だけで終える | ブラウザの検査が失敗（歩数の検査） |

`scripts/check-cpp.sh` は動かしていない（C++ の生成は変えていない）。

## 測定

2026-12-09、TinyGo 0.45.0、Go 1.27.4（linux/amd64）、Node 24.23.0。一度だけ、1 台で測った。

| | 前（8599596） | 後 |
|---|---|---|
| `dist/rista.wasm`（TinyGo） | 441,347 | 441,347（`cmp` で同じ） |
| 標準 Go の WASM（`-trimpath -buildvcs=false`） | 3,081,359 | 3,081,359（`cmp` で同じ） |
| `dist/rista-debug.wasm` | 468,883 | 473,920（+5,037） |
| `dist-go/rista-debug.wasm`（既定のビルド） | 3,166,475 | 3,176,978（+10,503） |

node での 1 回の呼び出し（7 回の最良、ms、TinyGo・標準 Go）: ループの `ristaDebugStep(10000)` 0.98・0.79、関数の中のループの `ristaDebugStepOver(10000)` 2.65・1.53、深さ 100,000 の再帰の中で `ristaDebugStep(10000)` 8.87・5.11、`ristaDebugStepOut(10000)` 13.56・8.79（測った台本は作業環境の一時ファイルで、取り込んでいない）。

## 影響

- ページの「ステップ実行」の欄にボタンが 2 つ増える。主の WASM・Go のふつうの実行・CLI は変わらない。デバッグの WASM は TinyGo で約 5 KB 増える。
- `ristadebug` の試験が増える（タグありの `internal/interp` は手元で約 18〜22 秒。新しい試験は合わせて約 6 秒）。

## 未確認・残り

- 魔法陣を対象にしたオーバー・アウトの node とブラウザの検査（Go は `TestDebugStepOverCircle` を後から足した。下の「魔法陣の試験」）。
- Firefox・Safari、遅い端末で 10,000 文が 1 フレームに収まるか。
- Private Vault は参照していない（この環境では権限を確かめていない）。

## 次に

- 最初に開くファイル: `docs/adr/0018-step-debugger.md` の「段階 4（一部）で実装したこと」と「オーナーに決めてほしいこと」。
- 段階 4 の残り（Set・Map・Heap の中身）は Q6 の答えを待つ。コマンド: `go test -tags ristadebug ./internal/interp/ -run StepOver`。

## 魔法陣の試験（2026-12-09T03:13Z）

PR を出した後、未確認に挙げた「魔法陣でのオーバー・アウト」を Go で確かめる `internal/interp/debug_over_circle_test.go`（`TestDebugStepOverCircle`、タグ `ristadebug`）を足した。例（`examples/`・`examples/atcoder/`）と入れ子の試験のプログラムを、ページと同じ形の魔法陣に描いて（`circleLayout`）下ろし、オーバー・アウトそれぞれで、止まる歩数・深さの列と最後の出力・誤りが線形のコードと同じこと、魔法陣の止まる位置の区切りの ID がどれも図にあることを確かめる。区切りの ID の集合を空にすると失敗することを確かめた（`nested: paused at "cab-b", which is not in the diagram`）。この試験は線形との同値を見るもので、オーバー・アウトそのものの正しさは `TestDebugStepOverFilters` が見る。`go test -tags ristadebug ./internal/interp` が通る（20.6 秒）。
