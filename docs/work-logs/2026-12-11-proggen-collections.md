# 作業報告: 乱択の差分テストに Heap・Set・Map を入れる（2026-12-11）

- 日時: 2026-12-11T11:42Z（`date -u` で取得）
- ブランチ: `claude/proggen-collections`（`main` から）

## 目的

インタプリタと生成 C++ が同じ出力・同じ誤りになることを、乱択のプログラム（`progGen`）で確かめている。レコードは入れたが、`Heap`・`Set`・`Map` はまだ入っていなかった（[2026-12-11-struct-order](2026-12-11-struct-order.md) の残り）。AtCoder で使う入れ物の二つの実装を、例と手書きの試験の外でも比べる。

## 変更

- `internal/compiler/proggen_collections_test.go`（新規）:
  - 種類: `Heap[T]` と `Set[T]`（T は Int。プログラムにレコード R があれば R も）、`Map[K]Int`。
  - 操作: `push`・`pop`・`top`・`add`・`delete`・`first`・`last`・`atLeast`・`above`・`atMost`・`below`・`keys`・`get`・`m[k] = v`・`m[k]`・`has`・`len`。
  - 空のときの読み出しは、たいてい `IF len(c) > 0 { … }` で守る。5 回に 1 回は守らないので、「the heap is empty」「the set is empty」「key … is not in the map」の誤りも二つの実装で比べる。
- `proggen_test.go`: フラグ `collections` と、範囲にある入れ物 `colls` を足した。関数の中では見えず、ブロックを出ると忘れる（今の変数と同じ）。
  - 入れ物が無いときは乱数を引かない。そのため、入れ物の無いプログラムは前とまったく同じ。
- `cppdiff_test.go`・`debug_test.go`: 番号の 4 で割った余りが 2・3 のプログラムで入れ物を使う。レコードは今のとおり奇数で使う。

## 検証

- `gofmt`・`go vet ./internal/compiler`: 問題なし。
- `RISTA_CPP_DIFF=300 go test ./internal/compiler -run TestCPPDifferential -v`: 成功（g++、UBSan、`-Werror`）。300 本のうち 147 本は定数のあふれなどでコンパイル時に断られた（今までと同じ種類）。
- 一時的な試験で数えた（コミットしていない）:
  - 種 1〜2000 のうち、入れ物を使うプログラムは 782 本、そのうちコンパイルできたのは 444 本。
  - 入れ物の誤りで止まったものもあった（map の鍵が無い 4、set が空 2、heap が空 1）。
- `RISTA_CPP_DIFF=1000 RISTA_CPP_DIFF_SEED=5000 go test ./internal/compiler -run TestCPPDifferential`: 成功（1,000 本、うち 452 本はコンパイル時に断られた、282 秒）。
- `go test -tags ristadebug ./internal/compiler`（`TestDebugMatchesRunGenerated` を含む）: 成功。`go test ./internal/compiler`: 成功。
- `sh tools/check.sh` はこのブランチでは実行していない（変えたのは `internal/compiler` の試験だけ）。CI で確かめる。

## 未確認・残り

- 入れ物の誤りの割合は小さい（多くのプログラムは先に整数の誤りで止まる）。
- `Map` の値は Int だけ。入れ物の中の入れ物は入れていない。
- Vault: この環境では使えないため、参照も更新もしていない。

## 次回の最初

`internal/compiler/proggen_collections_test.go`。

## レビュー対応（2026-12-14 08:48Z、`date -u` で取得）

- 談話室 #3861〜#3865: 1000 本のうち 452 本がコンパイル時に断られ、比較まで届いたのは 548 本だけ。実行時エラーまで届いた本数も少ない、という指摘。
- `TestCPPDifferential` を直した。断られた（定数のあふれ・0 除算・シフト量）プログラムは、派生させた種（seed + i + try×1,000,003、最大 50 回）で作り直す。n 本すべてが比較まで届く。失敗の文には、実際に比べた種を出す。
- 記録に、比べた本数・そのうち実行時エラーで止まった本数・作り直した本数を出すようにした。
- `RISTA_CPP_DIFF=300 go test -run TestCPPDifferential ./internal/compiler`: PASS（176 s）。300 本を比較し、そのうち 104 本が実行時エラーで止まった。作り直しは 258 回。
- CI の「Generated C++ compiles and runs」が 15 分の上限で取り消された（2f58f2a）。作り直しのため、200 本すべてが C++ にビルドされるようになり、前の約 2 倍の本数になったため。前の実行は 11.5 分だった。上限を 25 分にした（09:04Z）。本数を減らして同じ時間に戻す案もあるが、比べる本数を保つほうを選んだ。
- 談話室 #3890〜#3894 を受けて、取り消された CI のログ（job 151509610296）と通った回（run 49250373615）を比べた（09:24Z）。本数は同じ（200 本比較、180 回作り直し）。取り消された回は、どの試験も約 1.8 倍遅い runner だった（TestCPPDifferential 108 s 対 69 s）。そのうえ TestCPPTextDifferential が 08:55:57 から 8 分近く止まり、そこで 15 分に達した。いつもは 15〜30 s で終わる試験で、入力は決まった種で作られ、同じ入力で通った回もある。原因は特定できていない。
- C++ のプログラムを1回動かすたびに 60 s の上限を付けた（`runBounded`、`cppinput_test.go`）。差分試験の全部が使う。上限に当たったら、プログラムと入力を出して失敗する。次に止まったら、どこで止まったかがわかる。
- `RISTA_CPP_DIFF=200 go test -run 'TestCPP(Input|Float|Builtin|Text|Heap|Set|Map|MapRef|Elem)?Differential' ./internal/compiler`: PASS（301 s）。go vet・gofmt も通った。
- 談話室 #3896: 失敗したときに、同じ種でもう一度動かせるようにしてほしい、という指摘（10:05Z）。上限に当たったときの文に、プログラムの番号・種・ソースと、同じ実行をもう一度するための環境変数（`RISTA_CPP_DIFF_SEED`・`RISTA_CPP_DIFF`）を出すようにした。上限を一時的に 1 µs にして、この文が出ることを確かめてから元に戻した。文字列の試験は種 3 で決まっているので、入力だけ出す。
