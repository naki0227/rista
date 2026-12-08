# 作業報告: インタプリタで `s = s + c` をその場で書き足す

- 日時: 2026-12-08 18:48 UTC 〜 19:37 UTC 頃、レビュー対応 19:50 〜 20:00 UTC 頃（`date -u` で取得）。設計と試作は別の作業で 18:09〜18:45 UTC（設計書 `append-design.md`）
- ブランチ: `claude/string-append`（`claude/stack-readme` の `910fe32` の上）。コミット・push はしていない
- 環境: Go 1.27.4、TinyGo 0.45.0、Node 24.23.0、g++ 13.3.0、clang 18.1.3、Playwright + Chromium 158.0.8127.88、4 コアの VM（時間のゆれは ±10% 程度）

## 目的

TODO「AtCoder の問題を解けるようにする」の残り。インタプリタで `s = s + c` をくり返すと、毎回 s 全体を作り直すので O(n²) で、文字列の上限に 5,789 回目で届いていた（ADR 0006 の上限の節と追記）。オーナーの依頼は「AtCoder の問題をすべて解けるように」「GC にも気をつけて」。言語の意味（String は変わらない値）を変えずに、1文字の追記を償却 O(1) にする。

## 変更

- `internal/ast/append.go`（新規）: `AppendPieces`・`Mentions`。cppgen の `appendTo` の判定を移した。`internal/cppgen/text.go` はそれを呼ぶ（出力は同じ。既存のゴールデンは1つも変わっていない）。
- `internal/interp/append.go`（新規）: `share`・`appendLoad`・`appendStore`・`appendPiece`。所有の規則と、ADR 0013 の性質を保つ理由をコメントに書いた。`unsafe` はこのファイルだけ。
- `internal/interp/compile_append.go`（新規）: 持ち主の変数を集める `findOwners`、追記の文を出す `appendTo`、読むだけの位置の `read`。
- `code.go`: 命令 `opLoadShare`・`opAppendLoad`・`opAppendStore`（`opPop` の後）と `opAppendPiece`（最後）。`vm.go`: 3 つの case。`text.go`: `opAppendPiece`。`compile.go`・`compile_expr.go`: 追記の文、`print`・比較・添字・`len` などの引数を `read` で読む。`interp.go`: `value` のコメント。
- テスト: `append_test.go`・`append_limit_test.go`・`append_diff_test.go`（`FuzzAppend` を含む）・`debug_append_test.go`（新規）、`vm_test.go`（`TestStackBalance` に 2 本）、`debug_test.go`（`debugPrograms` に追記の表、上限の表に追記、再現性の表に 2 本）、`debug_scope_gen_test.go`（生成器が追記の文も出す）、`bench_test.go`（`BenchmarkAppend5k`・`BenchmarkConcat`・`BenchmarkStringSort`）、`internal/ast/append_test.go`、`internal/compiler/text_test.go`（5788/5789 の行を書き換え、100 万文字の行を足した）、ゴールデン `string_append`・`string_append_error`（`.rist`・`.out`・`.err`・`.cpp.golden`）。
- `scripts/check-wasm-collector.mjs`: 作りたての WASM で 100 万回の追記と配列 15,000 個。4 秒の上限。
- `tools/check.sh`: `tinygo test` の `-run` に `TestAppend|TestDebugAppend` を足した。
- 文書: [ADR 0022](../adr/0022-string-append.md)（新規、提案）、ADR 0005・0006・0012・0013 に追記、`specification/phase2.md` の上限の行、[owner-decisions](../owner-decisions.md) に ADR 0022 の節（D0022-1・2）と X-WASM・関係する問いの行、TODO の AtCoder の行。

最初に `internal/compiler/text_test.go` の 100 万文字の行を書き、HEAD で `1:50: string limit exceeded` で落ちることを確かめてから実装した。

## 理由

- 設計書の案 (c) を採った（ADR 0022 の「選択肢」）。追記しないプログラムには何も足さず、ADR 0013 の 8 バイトの箱と `get()` を変えないため。
- 見分ける形は cppgen と同じにした。生成 C++ が速くなる形とインタプリタが速くなる形が一致する。
- 変数の見える値は文の終わりで変わる（作業値に書き足す）。エラーの位置、上限に届く `+`、デバッガの表示が `+` と同じになる。
- **設計書から変えたところ**（どれも測って決めた。ADR 0022 決定 6）:
  - 3 つの命令の番号を最後から `opPop` の後に移した。最後に置くと、標準 Go 版の Loop・Calls・Fib が 4〜12% 遅くなった（3 通りの書き方で同じ）。`textOp` に入れると標準 Go 版は戻ったが、TinyGo 版の追記が約 30% 遅くなった。`opPop` の後なら両方とも戻った。
  - `opConcat` の値全体の書き直し（設計書の「念のため」）はやめた。TinyGo 版が 15〜20% 遅くなった（`+` を使わないプログラムでも）。被演算子の `i` はいつも 0 なので要らない。
  - `ast.AppendPieces` で `slices` の総称関数を使わない（WASM が 914 バイト小さくなった）。
- 数え方は提案にとどめた（ADR 0005 の実行環境の上限だが、ADR 0006・0012 の数え方が提案のまま）。値と診断は変えない。

## 影響

- 出力・診断・位置は、上限に届いていたプログラム以外は同じ（追記を切った実行との比較、生成 C++ との比較）。上限に届いていたプログラムは先へ進む。
- 毎回 s を別の変数・配列に渡す形は今と同じ数え方（5,788 回まで）。
- 追記で作った String は最大 2 倍の容量を持つ。
- WASM は +8,540 バイト（レビュー対応の前は +7,892）。

## 測定

### 標準 Go 版（`go test -bench`、HEAD と交互に 12 回、`-benchtime 300ms`）

| ベンチ | HEAD 最小 / 中央値（ns/op） | 今回 最小 / 中央値（ns/op） |
|---|---|---|
| Append5k（5,000 文字の追記） | 12,082,685 / 13,420,452（10,026 回の割り当て、39.8 MB） | 268,379 / 298,392（53 回、59 KB） |
| Loop | 473,090 / 501,373 | 439,724 / 525,378 |
| Calls | 658,515 / 702,855 | 636,686 / 675,419 |
| Fib | 361,189 / 386,453 | 338,784 / 401,550 |
| Concat | 1,922,882 / 2,155,450 | 1,844,311 / 2,100,858 |
| StringSort | 2,111,333 / 2,342,917 | 1,953,255 / 2,314,149 |

Loop・Calls・Fib は、別の回（HEAD と交互に 16 回）でも最小値 −2.4%・−2.2%・+1.8%、中央値 −3.5%・−0.7%・−0.3%。

### TinyGo 版（Node、作りたてのインスタンス、HEAD と1回ずつ交互に 9 回の中央値。設計書の `ab.mjs` と `all.json`）

| プログラム | HEAD | 今回 |
|---|---|---|
| `s = s + ᚛x᚜` ×5,788 | 17 ms | 3 ms |
| `s = s + ᚛x᚜` ×1,000,000 | 上限で停止 | 103 ms、16 MB |
| 20 万文字を作り、全部を `s[i]` で読む | 上限で停止 | 59 ms |
| `s = s + ᚛abcde᚜` ×400,000 | 上限で停止 | 54 ms、32 MB |
| `s = s + toString(i) + ᚛ ᚜` ×200,000 | 上限で停止 | 149 ms、32 MB |
| ランレングス（毎回 `s[len(s) - 1]` を読む） | 上限で停止 | 80 ms |
| 関数の中で 50 万文字を作って返す | 上限で停止 | 206 ms、32 MB |
| 500 行 × 500 文字を配列に入れる | 上限で停止 | 38 ms |
| 毎回 `t = s`（10 万回） | 上限で停止 | 上限で停止（同じ位置） |
| `t := s + ᚛c᚜` ×100 万（15 回交互） | 173 ms | 182 ms |
| 文字列 90 万個を `push`（同） | 637 ms | 650 ms |
| 800 万個を持ったまま連結（同） | 314 ms | 327 ms |
| `toString(i) + ᚛ ᚜ + toString(7i)` を 30 万個持つ（同） | 580 ms | 592 ms |
| 5,000 個の前半を持つ（同） | 101 ms | 100 ms |
| 10 万個のソート（9 回） | 190 ms | 171 ms |

- 追記しない文字列のプログラムが、5 本中 4 本で 2〜5% 遅い側に出た。ゆれ（±10%）の内だが向きがそろっている。設計書の試作では差がなかった。原因は確かめていない（下の「未確認」）。
- `node scripts/check-wasm.mjs` の `collectorMs.append`（100 万回の追記と配列 15,000 個）: TinyGo 版 139〜143 ms、標準 Go 版 333〜345 ms。

### 命令の置き場所（決定 6 の根拠）

| 置き場所 | 標準 Go 版 Loop / Calls / Fib（最小値、HEAD 比） | TinyGo 版 100 万文字の追記 |
|---|---|---|
| 最後の番号、`run` の case（設計書と同じ） | +11.5% / +8.1% / +5.6% | 94〜99 ms |
| 最後の番号、`textOp` | −10〜+2%（5 回測った範囲。ゆれの内） | 129〜139 ms |
| `opPop` の後、`run` の case（採用） | −2.4% / −2.2% / +1.8%（16 回） | 96〜103 ms |

### CLI と大きさ

- `rista run`（100 万回の `s = s + ᚛x᚜`、プロセス全体、3 回）: 61〜84 ms。HEAD は `4:11: string limit exceeded` で 22 ms。
- `dist/rista.wasm`: 432,809 → 440,701 バイト（+7,892、+1.82%）。レビュー対応の後は 441,349 バイト（+8,540、+1.97%）。`slices` を使っていた版は 441,207。設計書の見込み（+5.5〜6.5 KB）は、cppgen が WASM に入らないので外れた。
- 数え方: 100 万回の1文字追記は 6,048,537（上限の 36%）、そのとき容量 3,145,722 バイトで長さ 3,000,000 バイト。

## 差分検査・ファジング

- `TestAppendDifferential`: 生成したプログラム 400 個（標準 Go 版と TinyGo 版で）。`FuzzAppend` を 90 秒（122,916 回）: 失敗なし。最初の 20 秒の回で、`+` が上限で止まり追記は先へ進んで出力の上限で止まる例が見つかり、比較の条件の誤り（追記側のエラーを文字列の上限に限っていた）を直して種に足した。
- 生成したプログラム 60 個を `rista run` と、`rista cpp` → g++（`-fsanitize=address,undefined`）で比べた: 標準出力と終了コードが 60 個とも同じ。
- 変異の確認: `share` が所有を手放さないようにすると、追記・差分・`TestStackBalance` のテストが失敗する（失敗の出力 742 行）。`read` をすべて共有にすると `TestAppendBuffer` が失敗する。

## レビュー対応（19:50 〜 20:00 UTC 頃）

1. **（重大）兄弟のブロックの同じ名前の Int・Float・Bool が 0 になる。** 持ち主を名前だけで集めていたので、`IF … { VAR s String᛬ s = s + ᚛a᚜ }᛬ IF … { s := 5᛬ t := s᛬ print(t) }` の `t := s` が `opLoadShare` になり、`i` に入っている 5 が 0 になった（HEAD は 5、直す前は 0）。検査器は兄弟のブロックに同じ名前で別の型の変数を許す。`compile_append.go` の `load` で、式の型が String のときだけ共有にした。`append_test.go` の `appendPrograms` に「the name of an owner in another block」（Int・Float・Bool・配列、関数の中も）を足し、直す前の実装で失敗（`in place "ab\n0\n0\nfalse\n0\n7\n"`）、直した後で成功を確かめた。`compile_append.go` のコメントと ADR 0022 の「調べたこと」・決定 2 の誤った前提（関数の中で名前は1つの変数）を直した。
2. **最悪のメモリを測った。** TinyGo 版、作りたてのインスタンス、`FOR i < 1000000 { s = s + piece᛬ IF i % k == 0 { push(a᛫ s) } }`（k = 1・2・3・5、片 1・5・50 文字。どれも両方の版で文字列の上限で止まる）。線形メモリは HEAD 64 MiB（k = 5 は 32 MiB）に対して 128 MiB。k = 1 は 64 MiB のまま。2 倍の設計の内で、ペーサーの 256 MB より小さい。ADR 0022 の「最悪でおよそ 100 MB」を測った値に直した。道具は scratch の `wmem.mjs`（レビュアーのもの）。
3. **持ち主の走査と追記の文の出し方が食い違ったら止める。** `appendTo` は `findOwners` が集めていない変数への追記で `panic` する（実行時の費用なし）。
4. **上限を大きくしたときの桁あふれ。** `RunLimited` に文字列の上限 357,913,941 文字（`ownedBudget`、2³⁰ バイト ÷ 3）より大きな値を渡すと、作業値の容量<<32 があふれうる。その上限では追記も `+` と同じく写し、`+` と同じに数える。`Limits.Strings` のコメントに書いた。`TestAppendLargeBudget`（数え方が `+` と同じ、表のプログラムの出力が既定の上限と同じ）を足し、分岐を外すと失敗することを確かめた。
5. **生成器が足りなかった。** `appendProgram` に、兄弟のブロックの同じ名前 z（追記する String と、Int・Float・Bool）、対応表・集合・ヒープへの出し入れを足した（16 → 22 種類。既存の種の意味は変わらない）。1 の修正を外すと `TestAppendDifferential` が多数失敗する。`TestDebugAppendPrograms` も同じ生成器を使うので、デバッガでも同じ形を通る。`debug_scope_gen_test.go` は名前をいつも新しく作る（`nm`）作りなので、同じ名前の場合は `appendProgram` の側で確かめる。

レビュアーが写しで `git stash` / `git stash pop` を実行した件: `git stash list` は空、作業ツリーの差分と未追跡ファイルは残っていた（この作業の最初に確認）。

## CI

- ワークフローは変えていない。`check` の仕事が `tools/check.sh` を、`cpp` の仕事が `scripts/check-cpp.sh` を呼ぶ。新しい検査はその中に入る。
- `tools/check.sh` の時間は 2 分 36 秒（この環境）。`tinygo test` に足したテストは約 1 秒。

## 検証

| コマンド | 時刻（UTC） | 結果 |
|---|---|---|
| `go test -run TestTextRun ./internal/compiler`（実装の前） | 18:51 | 失敗（期待どおり。100 万文字の行が `1:50: string limit exceeded`） |
| `sh tools/check.sh` | 19:28〜19:31（2 分 36 秒） | 成功（exit 0）。ブラウザの確認も実行された（Playwright あり） |
| `CGO_ENABLED=1 go test -race ./...` | 19:31〜19:32（55 秒） | 成功 |
| `go test -tags ristadebug ./internal/...` | 19:32 | 成功 |
| `CXX=g++ sh scripts/check-cpp.sh` / `CXX=clang++ sh scripts/check-cpp.sh` | 19:32〜19:35 | 成功（ゴールデン 81、例 10。どちらも） |
| `tinygo test -target wasm -opt z -stack-size 2MB -tags ristadebug -run 'TestAppend\|TestDebugAppend\|TestStackBalance' ./internal/interp` | 18:57 | 成功（11 個。`tools/check.sh` の中でも実行） |
| `go test -run '^$' -fuzz FuzzAppend -fuzztime 90s ./internal/interp` | 19:25〜19:26 | 成功 |
| `node scripts/check-wasm.mjs` | `tools/check.sh` の中 | 成功 |
| （レビュー対応の後）`gofmt -l .`・`go vet ./...`・`go test ./...` | 19:53 | 成功（`gofmt` の出力なし） |
| （同）`go test -tags ristadebug ./internal/...` | 19:53 | 成功 |
| （同）`sh tools/check.sh` | 19:53〜19:55（2 分 22 秒） | 成功（exit 0）。`dist/rista.wasm` 441,349 バイト。TinyGo の `-tags ristadebug` のテストに新しい `TestAppendLargeBudget` も入る。ブラウザの確認も実行 |
| （同）`CGO_ENABLED=1 go test -race ./...` | 19:55〜19:56（51 秒） | 成功 |
| （同）最悪のメモリ（`node wmem.mjs head.wasm new.wasm`） | 19:56〜19:57 | 上の「レビュー対応」2 |
| （同）`go test -run '^$' -fuzz FuzzAppend -fuzztime 60s ./internal/interp`（広げた生成器） | 19:58〜19:59 | 成功（78,927 回） |

レビュー対応では C++ の生成とゴールデンを変えていないので、`scripts/check-cpp.sh` は単独では実行し直していない（`tools/check.sh` が含む部分は実行）。

## 未確認

- TinyGo 版で、追記しない文字列のプログラムが 2〜5% 遅い側に出る原因（コードの並びと見ているが、確かめていない）。
- 実際の AtCoder の問題を解いて提出した確認はしていない（文字列を組み立てる典型の形を、測定の表のプログラムで代わりにした）。
- Vault（Repository-Memories/rista.md）はこの環境から読めないので参照していない。再利用できる設計判断（「GC の都合で箱を変えずに、所有の印を変数の欄に持たせる」）はメンテナーの環境で反映を判断してほしい。

## 次回の最初のファイル/コマンド

- オーナーの答え（D0022-1・D0022-2）を待つ。答えが「今の数え方のまま」なら、`internal/interp/append.go` の `appendPiece` の in-place の場合も `made((n + k) / text.Width)` にし、`internal/compiler/text_test.go` の 100 万文字の行を戻す。
- TinyGo 版の 2〜5% の調査: `node <scratch>/ab.mjs gen.json 15 base.wasm final.wasm`（設計書の道具）で、`internal/interp/vm.go` の case の書き方を変えて比べる。
