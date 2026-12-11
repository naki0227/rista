# 2026-12-11 レコードの順序（ADR 0015 段階 3）

- 実測日時: 2026-12-11 09:55〜10:20 UTC（`date -u`）
- ブランチ: `claude/struct-order`（`claude/struct`、PR #58 の上）

## 目的

AtCoder の G-2（組・レコードがない）を閉じる。段階 2 で入れた値のレコード `STRUCT` に順序をつけ、`sort`・`Heap`・`Set`・`Map` の鍵に使えるようにする。ダイクストラを `Heap[Item]` で、詰めずに・あふれずに書けるようにする。

## 変えたこと

- 順序: 欄を宣言の順に比べ、最初に違う欄で決まる（ADR 0015 の表の A に書いてあった形。細部は試案）。`<`・`>`・`<=`・`>=`、`sort([]R)`、`Heap[R]`、`Set[R]`、`Map[R]V`。
- 型（`internal/ast/keyed.go`）: 頭 15 を「レコードの Heap・Set・Map」にし、種類を 2 ビット、番号をその上に置いた。`Map[R]V` は鍵と値の組の共有の表の番号。どれも 1<<23 未満で、`Map` の値に入る。定義の表は 32,767 → 8,191 個に減らした。`Record.Leaves` に葉の並び（String か否か）を持つ。
- 構文: `Heap[P]`・`Set[P]`・`Map[P]V` を読む。宣言していない名前は「undefined type Q (declare it with STRUCT …)」。誤りの文の型の一覧に「or a STRUCT」を足した（既存のテストを書き換え）。
- 型検査: `<` 系と `sort` が `ast.Ordered` を使う。
- インタプリタ（`internal/interp/record_order.go`）: `compareRecord`、`opLtRecord`〜`opGeRecord`、レコードのヒープ、`sort`、木の `cmp`・欄の置き方・消し方、`copy`。`Map[R]V` のない鍵は、鍵を書かない誤り（段階 2 では `key 0 is …` になる誤りだった。段階 2 では鍵にレコードを使えないので表に出ていなかった）。
- C++: `bool operator==… = default` を `auto operator<=>(…) const = default` に替えた（`#include <compare>`）。レコードのあるプログラムだけ `rista_map_missing` のテンプレートを足す。
- 検査: `scripts/check-wasm.mjs` に順序の例、`scripts/check-wasm-collector.mjs` に頂点 10 万・辺 20 万のダイクストラ（時間の上限 20 秒）。

## 確かめたこと

- `gofmt -l` 空、`go vet ./...`、`go test ./...`、`go test -tags ristadebug ./internal/interp` 通過。
- 新しいテスト: `TestKeyedEncoding`（ast）、`TestRecordOrder`（乱択 20 回、`sort`・`Heap`・`Set`・`Map` を Go の並べ方と比べる）、`TestRecordOrderLimit`（4 つの形で呼び出しの上限）、`TestRecordErrors` に 8 つ、`TestShowOrderedRecords`、`TestStackBalance` に 4 命令。
- ゴールデン: `record_order`・`record_dijkstra`・`record_map_key_missing`（インタプリタと C++ が同じ）。`sh scripts/check-cpp.sh`: 90 ok、例 26、魔法陣 5（g++ 13.3、ASan・UBSan）。
- WASM（TinyGo、`-opt z -no-debug`）: 471,155 → 485,261 バイト（+14,106）。
- `sh tools/check.sh`: exit 0（10:25 UTC ごろ。WASM の検査・辞書・魔法陣の不変性・エディタ・ブラウザ E2E を含む）。ダイクストラ（辺 20 万）は TinyGo 版 511 ms、標準 Go 版 1,229 ms。

## 未確認・残り

- Apple clang（CI では experimental で飛ばしている）。古い libc++ に `std::u32string` の `operator<=>` がないと、レコードに String の欄があるとき比べられない。CI の g++ と clang（Linux）では確かめる。
- 差分テストの乱択プログラム（`proggen_test.go`）にレコードを入れていない。
- examples/atcoder と examples/dijkstra.rist の書き換え（例は魔法陣の同値性の試験も読むので、魔法陣でのレコードの扱いと合わせて決める）。
- 比べる関数を渡す `sort`（関数の値がないので、入れていない）。
- Private Vault は、この環境では使えないので参照・更新していない。

## CI

- ローカルの `tools/check.sh` は通過。GitHub Actions の結果は PR で確かめる。

## 次回の最初

- `internal/compiler/proggen_test.go` を読み、レコードを生成に足す。
- `go test ./internal/compiler -run 'TestRecord'`

## 追記: 乱択プログラムにレコード（10:40 UTC ごろ、ブランチ `claude/proggen-records`）

- `progGen` に `records` を足し、半分の乱択プログラム（`TestCPPDifferential`・`TestDebugMatchesRunGenerated`）で `STRUCT R { a Int᛬ b Bool }` を使う。宣言（`VAR r R`・`r := R(…)`）、欄の書き込み、まるごとの代入（写しなので共有しない）、`r.a`・`r.b` の読み、`==`・`!=`・`<`〜`>=`、`R(…).a`。
- 確かめたこと: 種 0〜1999 で、レコードありの 1,114 本が通り（定数のあふれなどで落ちるのは今までと同じ種類だけ）、うち 928 本がレコードを使う。`RISTA_CPP_DIFF=300 go test ./internal/compiler -run TestCPPDifferential` 通過（g++ 13.3、UBSan）。`go test -tags ristadebug ./internal/compiler` 通過。
- 残り: `Heap`・`Set`・`Map` を乱択プログラムに入れること。
