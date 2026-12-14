# 2026-12-14 生成 C++ も配列を同じ予算で数える（ADR 0024 の D0024-17 (b)）

- 実測日時: 2026-12-14T09:04Z〜09:51Z ごろ（`date -u`。開始 09:04:01、最後の検査の終わり 09:50:28）
- ブランチ: `claude/cpp-array-budget`（`claude/class-fields` = PR #71 の上）。ADR 0024 は `claude/classes-adr` にあり、このブランチにはないので ADR 0024 への追記はしていない。ADR 0008・0005・0015 に日付つきの追記をした（決定の文は書き換えていない）

## 目的

オーナーが D0024-17 で (b) を採った:「C++ も累積の割り当てを同じ予算で数え、超えたらインタプリタと同じ誤りで止める（二つの実装の止まる所が一致し、差分テストで確かめられる。生成 C++ の数え方は配列の予算と共有）」。PR #71 の生成 C++ はオブジェクトだけを数えていた（`rista_object_count`）ので、レビュアーの t19（`CLASS C { a []Int }` で `keep = C(fill(3᛫ 0))` を 900,000 回）はインタプリタが 5:12 で止まり、C++ は最後まで走って `900000` を出していた。

## 変えたこと

- `internal/arrays`: 予算の数（配列・Heap・Set・Map・オブジェクト 1 つの 8、Set の新しい鍵の 2、Map の新しい鍵の 3）を定数 `ArrayCost`・`SetKeyCost`・`MapKeyCost` とその 10 進の文字列にし、インタプリタ（`arrayCost` などは別名になっただけで動きは同じ）と生成 C++ で共有する。`TestCostTexts` が文字列と数の一致を確かめる。
- `internal/cppgen/budget.go`（新規）: カウンタ `rista_elements`、`rista_charge(n, pos)`（足し算 1 回・比較 1 回）、`rista_budget_spent(pos)`（標準出力を流してから `pos: array limit exceeded (more than 16777216 elements made in one run)`、終了コード 1）。配列を使うプログラムにだけ出す。`VAR` のゼロ値もここ（`zeroValue`）。
- `rista_new_object` は自分のカウンタをやめ、`rista_charge` を使う（オブジェクトと配列が 1 つのカウンタ）。
- 数える補助関数は位置を受け取るようにした: `rista_push`・`rista_heap_push`・`rista_deep`（配列・Set・Map の多重定義と前方宣言）・`rista_fill`・`rista_set_add`・`rista_set_keys`・`rista_map_put`・`rista_map_keys`・`rista_chars`。
- C++ のゴールデンを `go test ./internal/compiler -run TestGolden -update` で作り直した（補助関数の文が変わるので、配列を使う全部）。

## インタプリタの数える所と C++ の対応

インタプリタの `m.alloc`・`m.count` を呼ぶ所を `grep -n "\.alloc(\|\.count(" internal/interp/*.go` で全部挙げ、命令を出す所（`compile*.go`）からたどった。下の表がその全部。`input`・`split` のような配列を作る入力関数はない（`readInt` などは値を 1 つ返すだけ）。レコード・String・`sort`・`reverse`・`join`・`slice`・`pop`・`delete`・`m[k]`（読み）は数えない（String はインタプリタでは別の予算）。

| インタプリタ（命令・場所） | 数 | 位置 | 生成 C++ |
|---|---|---|---|
| 配列リテラル: `opArray`＋要素ごとの `opAppend`、最後に `opAlloc`（`builtin.go`、`compile_expr.go`） | 要素数 + 8（要素を全部評価した後） | リテラルの `[` | `arrayLit` が要素の後に `rista_charge(n+8, pos)` の文 |
| 値のない `VAR` の配列・Heap: `opEmptyArray`（`builtin.go`、`compile.go`） | 8 | `VAR` | `zeroValue` が `rista_charge(8, pos)` の文 |
| 値のない `VAR` の Set・Map: `opNewSet`（`set.go`） | 8 | `VAR` | 同上 |
| `push(a᛫ v)`: `opPush`（`builtin.go`、`alloc(1 - arrayCost)`） | 1 | 呼び出し | `rista_push` の中 |
| `push(h᛫ v)`: `opHeapPush`（`heap.go`） | 1 | 呼び出し | `rista_heap_push` の中 |
| `copy` の配列・Heap: `opCopy` → `deepCopy`（`array.go`） | 要素数 + 8、中の配列・Set・Map も同じく再帰で（オブジェクト・レコードは共有で 0） | 呼び出し | `rista_deep`（配列）が先に数えてから要素を `rista_deep` |
| `copy` の Set・Map、配列の中の Set・Map: `copySet`（`set.go`） | Set は 2×鍵 + 8、Map は 3×鍵 + 8、Map の値の配列などは `deepCopy` で | 呼び出し | `rista_deep`（Set・Map の多重定義） |
| `fill(n᛫ v)`: `opFill` → `fill`（`array.go`） | n が上限より大きければ数えずに誤り（`alloc(上限 + 1)`）。でなければ n + 8、`v` が配列・Heap・Set・Map なら要素ごとに `deepCopy` | 呼び出し | `rista_fill`: n < 0 の誤り、n > 上限なら `rista_budget_spent`、`rista_charge(n+8)`、要素ごとに `rista_deep(v, pos)` |
| `chars(s)`: `opChars`（`text.go`） | 文字数 + 8 | 呼び出し | `rista_chars` の中 |
| `keys(s)`・`keys(m)`: `opSetKeys`（`set.go`） | 鍵の数 + 8 | 呼び出し | `rista_set_keys`・`rista_map_keys` の中 |
| `add(s᛫ k)`: `opSetAdd`（`set.go`） | 新しい鍵なら 2 | 呼び出し | `rista_set_add`（`insert(k).second` のときだけ） |
| `m[k] = v`: `opMapStore`（`map.go`、`compile.go`） | 新しい鍵なら 3 | `m[k]` | `rista_map_put`（`insert_or_assign(...).second` のときだけ）、位置は `s.Target.Pos` |
| `C(...)`: `opNew`（`object.go`） | 8 + 欄の数 | 呼び出し | `rista_new_object` |

- 位置はインタプリタの命令の位置と同じにした（どれも 1 つの式・文の位置）。足す順もインタプリタと同じ（リテラルは要素の後、`copy`・`fill` は外側を先に）。足し終えるまで出力がないので、途中の順は結果を変えない。
- `-0` の鍵は C++ でも `0` と同じ鍵（新しい鍵にならない）。Float は NaN にならない（`internal/floats`）ので、`std::set` の順序が壊れる場合はない。

## 理由と選ばなかった案

- 数を `internal/arrays` の定数に移した: インタプリタと C++ が別々に 8・2・3 を書くと、片方だけ変えたときに差分テストまでずれに気づかない。C++ の補助関数の文は定数でなければならない（`textlib.go`：TinyGo が表を WASM から落とす条件）ので、10 進の文字列の定数も置き、テストで数と照らす（`DefaultElementsText` と同じやり方）。
- `fill(n᛫ v)` で n が上限より大きいときは数えずに止める: インタプリタの `alloc(上限 + 1)` は必ず上限を超えるので同じ結果になり、C++ では `n + 8` の符号つきの桁あふれを避けられる。
- 誤りは `rista_array_error` を使わず `rista_budget_spent` を別に置いた: Set・Map の頭（`setHead`・`mapHead`）より前に出す必要があり、`rista_array_error` は配列の補助関数の中にあるため。文と出し方は同じ。
- `[[unlikely]]` は付けなかった: `push` 10^7 回で付けても付けなくても差が測定のばらつきの内だった（下）。

## 速さ（g++ 13.3 `-O2`、この機械、10 回の最小）

| プログラム | 前 | 後 |
|---|---|---|
| `push(a᛫ i)` を 10,000,000 回 | 117 ms | 117 ms |
| 同じ（clang++ 18） | 110 ms | 116 ms |
| `fill(1000᛫ fill(100᛫ 0))` を 100 回 | 14 ms | 13 ms |

- `TestCPPSpeed`（`RISTA_CPP_DIFF=1`）: 前 grid_bfs 105.7 ms・row_scan 4.7 ms・row_scan_builtin 8.8 ms・string_param 6.2 ms・Int 2,000,000 個の読み込み 158.7 ms。後 grid_bfs 96〜140 ms（4 回）・row_scan 6.0 ms・row_scan_builtin 6.6 ms・string_param 7.1 ms・読み込み 158.2 ms。すべて限度内。grid_bfs の幅はばらつき（同じコードで 96・110・98 ms）。

## WASM の大きさ

- `dist/rista.wasm`（TinyGo 0.45.0、go1.27.4、`-opt z`）: 515,670 → 515,670 バイト（差 0）。`dist/rista-debug.wasm`: 551,201 → 551,201。変更前（`eb2593e`）を別の作業ツリーで作って `cmp` し、2 つとも同じバイト列だった（インタプリタの変更は定数の別名だけ、`cppgen` はページの WASM に入らない）。

## 確かめたこと

- `gofmt -l cmd internal`: 空。`go vet ./...`・`go test ./...`: 通過（`tools/check.sh` の中で）。
- `sh scripts/check-cpp.sh`: exit 0。C++ のゴールデン 107（新しい 6 つを含む）、例 26、魔法陣 5（g++ 13.3、AddressSanitizer・UBSan）。
- `CXX=clang++ sh scripts/check-cpp.sh`: exit 0。同じ 107・26・5（clang 18.1.3）。
- `RISTA_CPP_DIFF=300 go test -run TestCPPDifferential -timeout 30m ./internal/compiler`: exit 0（`TestCPPDifferentialBudget` 40 本のうち 17 本が上限で止まり、すべて一致。`TestCPPDifferential` 300 本も通過）。
- `RISTA_CPP_DIFF=300 go test -count=1 -timeout 30m ./internal/compiler`（`TestCPPElemDifferential`・Heap・Map・Set・入力・速さなど、`RISTA_CPP_DIFF` で走る C++ の検査を全部）: exit 0（444.6 秒）。
- `TestCPPDifferentialBudget` が誤りを見つけるかの確認: C++ の `rista_push` を 2 と数えるように一時的に変えると「program 8 differs」で失敗した（戻してある）。
- 新しいゴールデン: `budget_arrays`（配列リテラルだけ、5:12）、`budget_class_array`（レビュアーの t19、5:12。変更前の C++ は `900000` を出して終了コード 0 だったことを確かめた）、`budget_push`（配列と Heap の `push`、5:5）、`budget_collections`（Set・Map・`keys`・`chars`・`copy`、13:10）、`budget_exact`（`fill(16777208᛫ FALSE)` でちょうど上限、次の `[1]` で 2:6）、`budget_fill_over`（`fill(16777217᛫ 0)` を数えずに 2:11）。
- `sh tools/check.sh`: 3 回とも exit 1。止まったのはどれも `scripts/check-debug-browser.mjs`（1 回目は `waitStatus` の 30 秒の時間切れ、2・3 回目は「paused deep in the recursion: NaN」）。ステップ実行の一時停止の時刻による揺れで、この変更の前のコミット `eb2593e` で作った WASM（変更後と同じバイト列）でも 4 回中 3 回同じく失敗した。PR #71 の作業報告にも同じ揺れがある。その検査の後ろの `tools/check.sh` の残り（C++ の補助関数が WASM にないこと、`wasm_exec.js` の一致、ページの文言）は切り出して走らせ exit 0。ページと エディタのブラウザ検査（`check-page-browser.mjs`・`check-editor-browser.mjs`）は `dist`・`dist-go` で通過。

## 未確認

- `check-debug-browser.mjs` の揺れの原因（この変更とは無関係だが、`tools/check.sh` を通しで緑にできなかった）。
- macOS（Apple clang・libc++）と Windows の C++ は CI まかせ（この機械では走らせていない）。
- ADR 0024 の本文（D0024-17 の「残り」の記述）の更新は、`claude/classes-adr` のブランチで行う必要がある。
- Vault: このセッションからは共通知識 Vault に入れないので、参照も更新もしていない。

## 次に

- PR #71 のマージ後にこのブランチを上に載せ直す。最初に見るファイル: `internal/cppgen/budget.go`。最初のコマンド: `RISTA_CPP_DIFF=40 go test -run TestCPPDifferentialBudget ./internal/compiler`。
- `claude/classes-adr` の ADR 0024 に、D0024-17 (b) の実装済みを追記する。

## レビューとマージ（2026-12-14 10:36Z、`date -u` で取得）

- 社内レビュー（別のエージェント）で、インタプリタが数える場所をすべて C++ と照らし合わせた。上限の手前で 400 通りの大きさを試し、g++ と clang++ で比べ、評価順と短絡も確かめた。sanitizer と -Werror でもビルドした。再現できる誤りは無かった。
- レビューは、生成 C++ が FOR の回数の上限（1,000,000）を数えないことも挙げた。手元で確かめると、2,000,000 回のループはインタプリタでは止まり、C++ では最後まで走る。これは ADR 0005 の決定 1 のとおりの差で、誤りではない（反復・呼び出し・深さの上限は実行環境のもので、C++ は同じ診断を保証しない。要素の上限だけが D0024-17 で例外）。一度 TODO に書いたが、取り下げた。
- #71 の修正（クラスの表をプログラムごとに）をマージした。`cppType`・`mapArgs` が `gen` のメソッドになったので、`budget.go` の `zeroValue` を合わせた。
- `go test ./...` と `sh scripts/check-cpp.sh`: 通った。
- `sh tools/check.sh`: そのままでは、デバッガのブラウザ確認のちらつき（#73 で直す）で exit 1。#73 版のその試験だけを一時的に置いて流すと exit 0。試験は元に戻した。
- 11:23Z: CI の arm64 の job（ubuntu-24.04-arm）で、`scripts/check-cpp.sh` が何も出さずに 20 分の上限で取り消された。やり直しても同じだった（job 151574636879・151587946783）。#71 の head（be884ad）では同じ job が通っている。x86 の手元では、新しい予算のゴールデンは ASan つきで合わせて約 13 s、最大 351 MB だった。どのプログラムで止まるかを知るため、`check-cpp.sh` のゴールデンを 1 本ずつ `timeout 300` で動かし（`timeout` がある所だけ）、10 s 以上かかったものの名前と秒数を出すようにした。

## arm64 CI の遅さ(2026-12-14T12:00:14Z、`date -u`)

- 症状: ubuntu-24.04-arm の「Generated C++ compiles and runs (GCC)」が 2 回、ジョブの上限で止まった。各ゴールデンに `timeout 300` をかけて名前を出すようにしたところ、上限近くまで要素を使う予算ゴールデンだけが遅いとわかった。budget_arrays 123 s、budget_class_array 139 s、budget_collections 276 s で、budget_exact は 300 s を超えた。手元の x86-64(ASan+UBSan)では 1.5〜4.3 s で終わる。
- 計測: 一時的なスクリプト(55be55d。この後のコミットで削除)で、arm 上の budget_exact を 60 s の上限つきで動かした。
  - `-O0`: 354 ms
  - `-O0 -fsanitize=undefined`: 789 ms
  - `-O0 -fsanitize=address`: 60 s を超えた
  - `-O1 -fsanitize=address`: 120 ms
  - ASan に `ASAN_OPTIONS=detect_stack_use_after_return=0` を付けると 714 ms。`detect_leaks=0` だけでは 60 s を超えたまま。
- 原因: aarch64 で、ASan の fake stack(detect_stack_use_after_return)が関数呼び出しの多い -O0 のコードを極端に遅くする。GCC は同じ 13.3.0。
- 直し方: check-cpp.sh は aarch64 では、ASAN_OPTIONS が未設定のときだけ detect_stack_use_after_return=0 にする。x86-64 の C++ ジョブ(GCC と Clang)は今までどおりこの検査を有効にして動かす。
- あわせて: `fill` の要素が数値(`std::is_arithmetic_v<T>`)のときは、要素ごとの `push_back` をやめて `std::vector<T>(n, v)` で一度に作る。budget_exact は手元で 2.1 s から 15 ms になった。予算の数え方と誤りのメッセージは変えていない。そのため配列を使うゴールデンには `#include <type_traits>` の 1 行が増えた。
- 次回: CI の arm ジョブが通ったら、談話室スレッド 1 でレビューを頼む。
