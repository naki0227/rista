# 作業報告: 認識の関門の別 WASM と確認の画面（ADR 0020 段階 2、2026-12-22）

前半（関門の WASM）と後半（確認の画面）を、この順に書く。後半は下の「後半: 確認の画面」から。

- 日時: この報告 2026-12-22T03:35Z ごろ（`date -u`）。開始の時刻は記録していない。
- ブランチ: `claude/recog-confirm`（`f673ffb` から）
- 設計: [ADR 0020](../adr/0020-recognition.md) の「段階 2 の前半で実装したこと」

## 目的

認識器の読みを、ページで人が確かめる前に関門に通せるようにする。オーナーの答え（Go で書く、別の遅延読み込みの WASM、人が全要素を確かめる）に従い、関門を JS に書き直さず、Go の 1 つをページから呼ぶ。確認の画面は後半で作った。

## 変更

- `internal/recoggate`（新規）: 関門を `internal/recogeval` から移した。中身は同じで、評価と試験が使う 7 つの関数（`LowerProgram`・`Clone`・`Clean`・`CountPoints`・`RectRadius`・`TurnOf`・`DownOf`）を公開した。試験は 52 個すべて残した（配置やデータが要るものは `recogeval` に残した）。`TestBench`・`TestBenchDoubts` の表は前後で同じ。
- `Verdict.Reasons`: 要素ごとの理由。
- `check.go`・`input.go`・`inputdiagram.go`・`work.go`: 信用しない読みの検査、要素の一覧、仕事の量の上限。
- `cmd/rista-wasm/recognize.go`: タグ `ristarecognize` の `main`。`ristaCheckReading` だけを登録する。
- `web/recognize/gate.mjs`: 最初の検査で読み込み、検査ごとに新しいインスタンスを作って捨てる。
- `scripts/build-wasm.sh`・`scripts/check-recognize-wasm.mjs`・`tools/check.sh`。主の WASM の番は `recoggate` も禁じる。

## 大きさ（バイト）

| | 前 | 後 |
|---|---|---|
| `dist/rista.wasm` | 602,761 | 602,761（`cmp` で同じ） |
| `dist/rista-debug.wasm` | 639,004 | 639,004（`cmp` で同じ） |
| `dist/rista-recognize.wasm` | — | 503,967 |
| `dist-go/rista-recognize.wasm` | — | 3,385,729〜3,385,734（刻印で変わる） |

## 途中で見つけたこと

- 大きさの限りの中でも、483 点・文の合計約 60 KB の読みが TinyGo で 9 分たっても終わらなかった（打ち切った）。短い文の 483 点で約 17 秒。仕事の量の上限を足し、超えたら全要素を `confirm` にする。上限の近くの読みで 5.8〜6.9 秒（1 回ずつの計測）。
- いちばん深い図は goroutine のスタックを 1,057,752 バイト使い、2 MB の半分を超えた。この WASM だけ 3 MB にした。
- 標準 Go の `js.Value.Type` は BigInt で panic する。TinyGo の `int` は 32 ビットで、長さ 40 億の疎な配列が負になる。どちらも誤りとして返すようにし、検査に入れた。
- 関門が `confirm` を `accept` と答える変異を入れると、`check-recognize-wasm.mjs` が落ちることを確かめた。

## 検証

Go 1.27.4、TinyGo 0.45.0、Node 24.23.0、Chromium 158。

| コマンド | 結果 |
|---|---|
| `RISTA_REQUIRE_BROWSER=1 sh tools/check.sh`（Chromium。コードのコミットで） | 終了コード 0（03:29Z） |
| `CGO_ENABLED=1 go test -race ./internal/recoggate/... ./internal/recogeval` | 成功（23 秒・153 秒） |
| `go test ./internal/recoggate -fuzz FuzzCheck -fuzztime 30s` | 成功（約 209 万回。仕事の量の上限を足す前の版）。足した後の版でも 20 秒で成功 |
| `gate.mjs` を Chromium で両方のビルドから手で呼ぶ | 期待どおり。ページを開いただけでは取得しない。常設の試験ではない |

## 確かめていないこと

- （前半の時点）Firefox・WebKit。`gate.mjs` を呼ぶブラウザの試験は後半で足した。
- 全体の race（`go test -race ./...`）、`RISTA_RECOG_FULL=1` の全データの評価、`scripts/check-cpp.sh`、macOS・Windows・arm64。
- 実際の認識器の読み（認識器はまだ無い）。答え合わせの読みは合成。
- Vault はこの環境で使えず、参照も更新もしていない。

## 後半: 確認の画面

- 日時: 2026-12-22T03:34Z ごろから 03:53Z ごろ（`date -u`）
- 設計: ADR 0020 の「段階 2 の後半で実装したこと」

### 変更

- `web/recognize/draft.mjs`（DOM なし）: 確認の状態。実行できる図は `runnable()` からだけ出る。
- `web/recognize/order.mjs`（DOM なし）: 読む順と入れ子の表の行。
- `web/recognize/drawing.mjs`・`view.mjs`・`samples.mjs`: 図の印、画面、見本 3 つ。`web/circle.mjs` は `label` を公開しただけ。`web/app.mjs` は 2 行足して 220 行。
- `scripts/check-recognize-screen.mjs`（ブラウザなし、本物の関門で）と `scripts/check-recognize-browser.mjs`（マウスと 360px のタッチ）。`tools/check.sh`・`scripts/check-browser.sh` から呼ぶ。

### 大きさ

主・デバッガ・関門の WASM（TinyGo）は、後半の前後でバイト単位で同じ（602,761・639,004・503,967）。足した JS は 5 ファイル、合わせて約 27 KB（圧縮なし。ページを開くときに読む）。

### 途中で見つけたこと

- 1 行の入力欄では、長い文の後ろが切れて見えないまま確認できた。文に合わせて伸びる欄に変えた。
- 小さい入れ子の円の文字は図で読めない。選んだ要素の円を拡大するボタンを足した。
- 双方向の制御文字は字句解析が拒否するが、ゼロ幅の空白（U+200B）は通る。見えない文字を番号で出すようにした。
- 規則を壊す変異を 12 個入れ、10 個で検査が落ちた。残りの 1 個（`runnable` の関門の答えの条件）には試験を足した。もう 1 個（無効な「実行」にフォーカスを移す）は、ブラウザが無効なボタンにフォーカスを移さないので動きが変わらない。

### 検証

| コマンド | 結果 |
|---|---|
| `RISTA_REQUIRE_BROWSER=1 sh tools/check.sh`（Chromium。gofmt・vet・`go test ./...` を含む） | 終了コード 0（03:52Z） |
| 幅 1200px と 360px の画面を目で見る（明るい配色） | 横にはみ出さない。上の 2 つを直した |
| `examples/bst.rist` の図（99 要素、sigma 0）を手で動かす | 読み込み 147 ms、確認 1 回 19 ms（1 回だけの計測） |

### 確かめていないこと

- Firefox・WebKit（この環境に無い。CI で動く形にしたが、まだ動かしていない）。
- 実際の端末のタッチ、画面のキーボード、日本語入力の変換中の動き、読み上げソフト、暗い配色の見た目。
- 人が実際に誤りを見つけられるか（評価はしていない）。

## 戻し方

後半だけなら画面のコミットを、全部なら前半の 3 つのコミットも戻す。ほかの機能は使っていない。

## 次回の最初のファイル

段階 3（筆跡）: 認識器は `web/recognize/view.mjs` の `load` と同じ形の読み取りを出す。画面の規則は `web/recognize/draft.mjs`。
