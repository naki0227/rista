# 作業報告: 二重の線で描いた円を読む（ADR 0020 段階 3、試案、2026-12-22）

- 日時: 開始 2026-12-22T08:09Z、この報告 2026-12-22T09:11Z（`date -u`）
- ブランチ: `claude/double-ring`（origin/main の 5f5a579 から）
- 設計・評価の表・未決定の問い: [ADR 0020](../adr/0020-recognition.md) の「追記 — 二重の線で描いた円（試案）」

## 目的

オーナーの依頼: 円の線に沿って文字を並べた、絵のような魔法陣を、これまでの決まりで書けるようにする。この作業は手書きの側だけで、ページとエディタの円の描き方（文字を弧に並べる）は別のブランチ。言語・コンパイラ・ファイル形式は変えていない。

## 変更

- `internal/recogstroke/double.go`・`doublemark.go`（新規）: 2 本の線の組、円の半径、᛭ の選び方、中の円かもしれないときの疑い。`rings.go`・`marker.go`・`segments.go`・`assign.go` はその呼び出し。`Result.Doubles`、`Issues` の `SameCentre`・`DoubtfulRings`。
- `rings.go`: 切れ目のある線に、横を通る別の線をつなげないようにした。`rings.go` は 305 行（目安 300 行を少し超える。輪を集める手順を 2 つに分けると追いにくいので、そのまま）。
- `internal/recogeval`: 二重の線・線の間の文字・᛭ の場所を合成の筆跡に足し、条件を 8 つ足した。
- `web/recognize/found.mjs`・`paper.mjs`・`web/index.html`: 2 本とも円の印を付け、1 つの円と読んだことを言い、描き方の説明を足した。
- 検査: `scripts/check-draw.mjs` に「two lines」、`scripts/check-draw-double.mjs`（新規。描く → 読む → 打つ → 確かめる → 実行を、マウスと指で）。

## 大きさ（バイト）

| | 前 | 後 |
|---|---|---|
| `dist/rista.wasm` | 602,761 | 602,761（`cmp` で同じ） |
| `dist/rista-debug.wasm` | 639,004 | 639,004（`cmp` で同じ） |
| `dist/rista-recognize.wasm` | 581,396（gzip -9 で 218,760） | 599,154（+17,758。gzip -9 で 225,246） |
| `dist-go/rista-recognize.wasm` | 測っていない | 3,660,872 |
| `web/recognize/found.mjs` | 6,973 | 8,322 |

## 途中で見つけたこと

- 線の間では `+` が ᛭ と同じ形になる。最初は離れた十字だけを ᛭ としたが、᛭ の 1〜2 割を失った。線の上のものを先に選び、残りは疑いを付けて選ぶようにした。それでも、線の間だけに置いた ᛭ は 6〜12% で決まらない（止まって、そう言う）。
- 帯の内側を「内側の線の 0.85 倍まで」とすると、中の円の文字を外の円の文に取り込んだ。言語の帯と同じ、円の半径の 0.85 倍までにした。
- 言語では同じ中心の円はもともと誤り（`internal/spatial/circle.go` 156 行目）なので、正しい図の読みを変えずに済む。

## 検証

Go 1.27、TinyGo 0.45.0、Chromium 158。

| コマンド | 結果 |
|---|---|
| `RISTA_REQUIRE_BROWSER=1 sh tools/check.sh` | 成功（終了コード 0。08:53Z ごろ〜09:10Z。Chromium だけ） |
| `RISTA_RECOG_FULL=1` の `TestBenchStrokes` | 前からの 20 条件と `STRUCT` の表は、変更の前のバイナリの出力と全部同じ。黙った誤りは新しい条件で 0。このとき新しい条件 `band, no start` の検査が 1 つ落ちた（下） |
| `RISTA_RECOG_FULL=1` の `TestStrokesInvariant`（28 条件の逆順と 45°） | 成功（491 秒） |
| `FuzzRecognize` 40 秒 | 成功（最後の版） |
| `CGO_ENABLED=1 go test -race ./internal/recogstroke` | 成功（最後の版） |
| `tinygo test -target wasm -opt z -stack-size 2MB ./internal/recogstroke` | 成功（最後の版） |
| 変異 48 個（しきい値と手順を 1 つずつ壊す） | 全部、`internal/recogstroke` の試験で落ちた。途中で生き残ったものには図を足すか、要らない手順なら消した |

- **落ちた検査**: `no start` の「᛭ の無い図が正しい結果にならない」を `band, no start` にも当てていたところ、全データの 1,338 件中 17 件が、要確認の正しいプログラムになった（文が 1 つの円で `+` を ᛭ とみたもの）。受理は 0 件。この条件だけ「受理されないこと」と「字のとおりに打つ人では正しくならないこと」を見る形にした。前からの `no start` の検査は変えていない。直した後の全データの再実行はしていない（既定のデータでは成功。数は上の全データの出力から条件を満たす）。
- golden は変えていない。前からの試験も変えていない（fuzz の種を足しただけ）。

## 未確認・残り

- Firefox と WebKit では動かしていない（この環境に無い）。CI は、push していないので動いていない。
- 人の手書き、本物のペン。数字はすべて合成の筆跡。
- 3 本以上の線、飾り（星・月・三角）は読まない。飾りは余りになり、消すまで進めない。
- ADR の問い 6 つはオーナーの答え待ち。
- Vault: この環境では使えないため、参照も更新もしていない。

## 次回の最初

`internal/recogstroke/double.go` と ADR 0020 の「二重の線で描いた円」の問いを読む。`go test ./internal/recogstroke`、`node scripts/check-draw-double.mjs dist`。
