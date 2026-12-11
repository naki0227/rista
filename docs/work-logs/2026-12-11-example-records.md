# 作業報告: レコードの例 examples/records.rist（2026-12-11）

- 日時: 2026-12-11T11:32Z（`date -u` で取得）
- ブランチ: `claude/example-records`（`claude/recog-noise-rects` の上に積む）

## 目的

値のレコード `STRUCT`（ADR 0015 の段階 2・3）と、その魔法陣での四角形は実装したのに、`examples/` にレコードの例が無かった。例は、パックの往復、魔法陣の同値性と不変性、デバッガ、生成 C++、認識の評価のデータに自動で入るので、1 本足すとそれらの試験すべてにレコードが入る。

## 変更

- `examples/records.rist` と `records.out`。内容:
  - 宣言と `Point(…)`、欄の読み書き。
  - 代入と引数は写しで、元は変わらない。
  - 欄にレコードを持つレコード。
  - 配列の `sort`（欄の宣言順の順序）。
  - `Heap[Task]`（優先度の小さい順に出る）。
  - `Map[String]Point` の値。
  - `==` と `<`。
- `internal/syntax/testdata/packs/{latin,younger}/records.rist`: パックのゴールデン（`go test ./internal/syntax -run TestPackGolden -update`）。
- `internal/recogeval/testdata/layout-golden.json`: `examples/records.rist` の木（Go の `FromProgram` から作った）を加え、座標は `node scripts/check-recog-layout.mjs --write` でページの配置から書いた。差分は追加だけで、ほかの例の座標は変わらなかった。
- `examples/README.md` の表、TODO。
- `internal/interp/circle_equiv_test.go`: 試験用の配置 `circleLayout` を直した。この例で見つかった問題が2つあった（どちらも試験の道具の欠陥で、本体の欠陥ではない）。
  - 区切りの ID を `'a'+i` で作っていたため、27 個目から文字でなくなり、「segment IDs must be …」で落ちた。番号の ID に変えた。
  - `STRUCT` の項目を、文字の空な区切りにしていた。子の円の位置に四角形として置くようにし、`diagramIDs` も四角形と欄の ID を含めた。

## 検証

- `go run ./cmd/rista fmt` の出力どおりに整形し、`go run ./cmd/rista run` の出力を目で確かめた:
  - 写しの 1 と 10、81、`1 101`、25。
  - 並べた点 `1,2` `1,5` `3,0` `3,1`。
  - `read` `draw` `write`、25、`true` `true`。
- 1 回目の `sh tools/check.sh` は終了コード 1 だった（`TestCircleCodeEqualsLinear` が上の理由で落ちた）。直した後の 2 回目は終了コード 0 で、ブラウザの E2E（Chromium）を含む。
- `RISTA_RECOG_FULL=1 go test ./internal/recogeval -run 'TestBench$'`（前のブランチ `claude/recog-noise-rects` の上で実行）: プログラム 412、種 5、成功（3 分 49 秒）。

## 未確認・残り

- Vault: この環境では使えないため、参照も更新もしていない。

## 次回の最初

エディタで四角形そのものを編集する操作（`web/editor/ops.mjs`）。
