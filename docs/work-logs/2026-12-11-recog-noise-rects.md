# 作業報告: 認識の評価で四角形のレコードを乱す（2026-12-11）

- 日時: 2026-12-11T11:30Z（`date -u` で取得）
- ブランチ: `claude/recog-noise-rects`（`claude/gate-rects` の上に積む）

## 目的

前の PR で関門（`Gate`）が四角形を揺らすようにした。評価の側（ADR 0020 の段階 1）は、まだ四角形を乱さず、データにもレコードが無かったので、四角形での黙った誤りを測れなかった。その続き。

## 変更

- `internal/recogeval/noise.go`:
  - `Apply` は、すべての円の後で四角形を乱す。角と欄のアンカーは、四角形を囲む円の半径 × Sigma の円板の中に一様に動かす。見出しと欄の文字は TextRate で読み違え、AltRate で真の文字を候補として伝える。欄は DropRate で落とす。
  - 円の後に回したので、四角形のない図は前と同じ乱数の列になり、これまでの評価の結果は変わらない。
  - 読み違えの共通部分を `misread` にした（四角形だけが使う。円の側の手順は乱数の順を保つため変えていない）。
- `internal/recogeval/alternatives.go`: 字形の候補の行き先に、四角形の見出しと欄を足した。前は欄の ID の候補を「読みに無い要素」として `Reject` にしていた。
- `internal/recogeval/data_test.go`: 評価のデータにレコードのプログラム 4 本（`records`）を足した。2 つのパックで 8 件。
- 試験（`gate_rects_test.go`）:
  - `TestApplyRects`: 角の動きが境の内側にある。欄が読み違えられ、候補が付き、関門がそれを断らない。同じ種なら同じ読みになる。四角形を足しても円の乱し方が変わらない。
  - `TestGateRectAlternatives`: 欄の別の読みが有効な別のプログラムになるなら確認。知らない ID は `Reject`。
- ADR 0020 の雑音の説明に追記（試案）。TODO を更新。

## 検証

- `gofmt -l internal`: 出力なし。`go vet ./internal/recogeval`: 成功。
- `go test -race ./internal/recogeval`: 成功。
- `go test ./internal/recogeval -run 'TestBench$' -v`: プログラム 108（前は 100、レコード 8 件を足した。飛ばし 0）。CI の閾値（正直な較正で黙った誤り 0 など）は通った。黙った誤りの一覧（過信・欠落の条件。報告だけ）にレコードは出なかった。

## 未確認・残り

- 全データの実行（`RISTA_RECOG_FULL=1`）はしていない。
- Vault: この環境では使えないため、参照も更新もしていない。

## 次回の最初

`examples/` にレコードの例（`.rist` と `.out`）を足す。`layout-golden.json` の再生成（`scripts/` の配置のゴールデン）と例の索引も要る。
