# 作業報告: 空間エディタの段階 1（ADR 0017、試験と幾何の土台）

- 日時: 2026-12-08 11:16〜11:23 UTC 頃（`date -u` で取得。最初のビルドから文書を書き終えるまで。検証の時刻は下の表）
- ブランチ: `claude/spatial-editor`（HEAD 391e090 の上。コミットはまだしていない）
- 設計と判断は [ADR 0017](../adr/0017-spatial-editor.md)（提案。オーナーの確認待ち）。段階 1 はオーナーの判断が要らず、WASM を変えない。

## 目的

エディタを作る前に、「回転・拡大縮小・平行移動で意味が保たれる」を関数の円まで含めて試験で縛り、ページ（JS）と Go が許容値の境界で同じ答えを出すことを確かめる。エディタが使う DOM なしの幾何を `web/geometry.mjs` にまとめる。

## 変更

- **Go の試験**（`internal/spatial`）:
  - `transform_test.go`（新規）: `transform`・`transformDiagram` を `circle_test.go`・`diagram_test.go` から移し、`ID` と `Label` を写すようにした。**前の補助は `Label` を落としていた**ため、関数の円は変換のあとただのブロックとして下り、関数の円の不変性は試されていなかった（コンパイラの誤りではなく試験の補助の穴。補助を前に戻すと新しい試験が落ちることを確かめた）。
  - `TestFunctionCircleInvariance`: 関数の円 2つ（片方は IF/ELSE IF/ELSE）と FOR を持つ図を `FromProgramIn` と `layoutForTest` で作り、倍率 {1e-3, 0.013, 7.5, 1e3} × 回転 0〜333°（37° 刻み）× 平行移動 (±1e5, ∓1e5) の 80 通りで `FormatIn` の文が同じ。`latin`・`younger-draft` の両方。`TestNestedInvarianceTable` は `nested()` を同じ表で。`TestMirrorChangesMeaning` は 3本の軸の鏡映で別のプログラムか誤り。
  - `relation_test.go` と `testdata/relation-cases.json`（新規、27 件。レビュー後）: 包含 `d + rB·1.15 < rA·0.85` と分離 `d > (rA+rB)·1.15` の両側 ±1e-9（原点・(1e5, −1e5) の近く・斜め）、᛭ と隣の文の 2.99°・3.01°、最小の包含円が親、接する円（JS は入れ子にせず、Go は `goError` の誤り）。隙間の例は `at`（最初に近すぎる点の添字。Go では誤りの segment ID）で確かめる。
- **JS**:
  - `web/geometry.mjs`（新規、91 行、DOM なし）: `TOLERANCE`・`MIN_GAP_DEG`・`relation`・`parents`・`clockwiseDeg`・`transform`・`ambiguousAt`。
  - `web/circle.mjs`: 表示の親を `geometry.parents`（許容値つき、Go と同じ）にし、角度も `clockwiseDeg` を使う。FUNC を円周の見出しとしていた古い注釈を直した。`web/layout.mjs` は `TOLERANCE` を `geometry.mjs` から読む。
  - `scripts/check-circle-invariance.mjs`（新規。`check-wasm.mjs` が 292 行のため別のファイル）: `dist`・`dist-go` の両方で、ページの例 13・`examples/*.rist` 6（`sum.in` を入力に）・実行時に桁あふれするプログラム 1 を、`latin`・`younger-draft` で `tree` → `layout()` → 80 通りの変換 → `runCircle`。
- **組み立てと CI**: `scripts/build-wasm.sh` のコピーに `geometry.mjs`。`tools/check.sh` に `node --check`（2つ）、新しい検査、`dist*/geometry.mjs` の存在の確認。
- **文書**: ADR 0017（状態と「段階 1 で実装したこと」）、`specification/spatial-grammar.md`（ADR 0017 を指す1行）、TODO の2行。

## 設計の判断

- `parents` は ID ではなく円のオブジェクトを鍵にした `Map` を返す。ADR の案は `Map<id, parentId|null>` だが、JSON の欄では ID が欠けたり重なったりしても描くため。エディタは `get(c)?.id` で ID を引ける。
- `ambiguousAt` は ADR の一覧にない。JSON の隙間の例（2.99°・3.01°）を JS で Go と同じ規則で確かめるために足した。エディタの配置でも使える。
- `transform` は丸めない（0.01 に揃えるのは作るときと保存のとき。決定 3）。倍率は正だけで、鏡映はできない。
- 表示の親の探し方が許容値つきになったので、曖昧な（接する）円は入れ子として描かれなくなる。下ろすと同じ円が誤りになるので、表示と誤りが食い違わなくなる。

## 測定

- `dist/rista.wasm`（TinyGo 0.45.0）: 432,851 バイト（変わらない）。`dist-go/rista.wasm`: この場所の既定のビルドで 3,070,828 バイト。ただし既定のビルドはパスと VCS の刻印を埋めるので、この値は置き場所と作業ツリーの状態で変わる（レビューの写しでは 3,070,902）。`GOFLAGS="-buildvcs=false -trimpath"` で HEAD 391e090（`git archive` で展開）とこの変更をビルドすると両方 3,057,334 バイトで `cmp` も一致した（2026-12-08 11:29 UTC 頃）。コードの増分は 0 バイト。
- 不変性の検査: 各版 40 の実行（20 のプログラム × 2 パック）と 3,200 回の変換後の実行。幾何の例 27 件（レビュー後）。所要は 2つの版で約 5 秒。
- 変異の確認: `geometry.mjs` の許容値を 0.1500001 にすると境界の例が落ち、`transform` を鏡映にすると検査が落ちる（`dist` の写しで確かめて戻した）。

## 検証

2026-12-08 11:19〜11:22 UTC に動かした（Go 1.27.4、TinyGo 0.45.0、Node 24.23.0）。

| コマンド | 結果 |
|---|---|
| `gofmt -l cmd internal tools` | 出力なし |
| `go vet ./...` | 成功 |
| `go test ./...` | 成功 |
| `CGO_ENABLED=1 go test -race ./internal/spatial` | 成功 |
| `sh tools/check.sh` | 終了コード 0。`{"dist":{"programs":40,"transformedRuns":3200,"geometryCases":26,"wasmBytes":432851},"dist-go":{…,"wasmBytes":3070828}}`。ブラウザの検査（Playwright、Chromium 158）も `dist`・`dist-go` で実行 |

`scripts/check-cpp.sh` は動かしていない（Go の本体と C++ の生成は変えていない）。GitHub の CI には Playwright がないので、そこではブラウザの検査は飛ばされる（新しい検査は Node だけで動く）。

## レビュー対応

2026-12-08、文書の更新を終えたのが 11:31 UTC（`date -u`。対応の開始時刻は取っていない。検証は 11:29:56〜11:31:05 UTC）。別の写しでのレビュー（変異 9 つのうち 2 つが生き残った）への対応。

- 指摘 1（JS の `clockwiseDeg` の向きを逆にしても通る）: `checkGeometry` で `clockwiseDeg` の絶対値（右 90°・下 180°・左 270°・᛭ 0°）を確かめる。隙間の例の欄 `ok` を `at`（最初に近すぎる点の添字、なければ −1）に替え、JS は `ambiguousAt` の値を、Go は `Lower` の誤りの segment ID（`s<at+1>`）を比べる。変異（`atan2` の2項を入れ替え）は `dist` の写しで「clockwiseDeg to {"x":100,"y":0} is 90」で落ち、絶対値の検査を外しても「neighbours 2.99° apart」（添字）で落ちる。Go の側は、隣の文が近すぎるときに前の文の ID を返す変異で `TestRelationCases` が落ちることを確かめた（どちらも戻した）。
- 指摘 2（`parents` を許容値なしの `d + r < R` に戻しても通る）: `relation-cases.json` の parents に「touching is not nested」（外 r=100、(80,0) の r=10）を足した。JS では親は null、Go の `tree` は `goError` の「touches or crosses」で断ることを確かめる。変異は「touching is not nested: edge」で落ちる。
- 指摘 3（標準 Go 版の大きさはパスと VCS の刻印で変わる）: 上の「測定」と ADR に、`-trimpath -buildvcs=false` での比較（3,057,334 バイト、一致）を書いた。`build-wasm.sh` に `-trimpath` を足すのは別の変更にする（この PR では変えない）。
- 指摘 4（ADR の行番号と参照）: `diagramFromJS` を `cmd/rista-wasm/circle.go:17-47` に、`spatial.Error` を `internal/spatial/circle.go:53-57` に、WASM の上限を `cmd/rista-wasm/circle.go:31,49` に直した。`tools/check.sh:46-50` は HEAD 391e090 の行番号で、作業ツリーでは 3 行下がると書いた。段階 2 からは `spatial-grammar.md` の参照（段階 1 で済み、29 行目）を外し、`language-spec.md:18` だけにした。
- 指摘 5（arm64 などの Go の FMA）: 今は失敗しえない（ページは WASM、例は 1e-9 で 1 ulp よりずっと広い）ので、コードは変えず `relation-cases.json` の comment に注意を書いた。
- 省いたもの: プレビューが見出しと子の円を読み順に結ぶことのブラウザでの検査（任意とされた）。読み順は `clockwiseDeg` の絶対値の検査で押さえたが、`renderCircle` の並べ方そのものを壊す変異はまだ検査していない。

| コマンド | 結果 |
|---|---|
| `gofmt -l .` | 出力なし |
| `go vet ./...` | 成功 |
| `go test ./...` | 成功（14 パッケージ ok） |
| `go test -race ./internal/spatial` | 成功 |
| `sh tools/check.sh` | 終了コード 0（11:30:01〜11:31:05 UTC）。`{"dist":{"programs":40,"transformedRuns":3200,"geometryCases":27,"wasmBytes":432851},"dist-go":{"programs":40,"transformedRuns":3200,"geometryCases":27,"wasmBytes":3070828}}`。ブラウザの検査も `dist`・`dist-go`（Chromium 158.0.8127.88）で実行 |

## 未確認・残り

- 不変性の検査で見つかったコンパイラの誤りは 0。見つかった穴は試験の補助の `Label` の落としだけ。
- ブラウザで、接する円を JSON の欄に入れたときの見た目の変化は目で見ていない。
- 段階 2 以降（ファイル形式・CLI・編集の核・画面）はオーナーの判断を待つ。Private Vault は参照していない。

## 次回の最初の作業

- `sh tools/check.sh` を走らせる。オーナーの ADR 0017 への返事（特に問い 1・2・6・9）を確認し、段階 2 で ADR を書き直す。
