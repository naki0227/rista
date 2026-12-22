# 作業報告: 認識の関門を別の WASM にする（ADR 0020 段階 2 の前半、2026-12-22）

- 日時: この報告 2026-12-22T03:35Z ごろ（`date -u`）。開始の時刻は記録していない。
- ブランチ: `claude/recog-confirm`（`f673ffb` から）
- 設計: [ADR 0020](../adr/0020-recognition.md) の「段階 2 の前半で実装したこと」

## 目的

認識器の読みを、ページで人が確かめる前に関門に通せるようにする。オーナーの答え（Go で書く、別の遅延読み込みの WASM、人が全要素を確かめる）に従い、関門を JS に書き直さず、Go の 1 つをページから呼ぶ。確認の画面はこの変更では作っていない。ページのどこからも、まだ読み込まない。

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

- Firefox・WebKit（この環境に無い。CI でも、`gate.mjs` を呼ぶブラウザの試験はまだ無い）。確認の画面の試験で通す。
- 全体の race（`go test -race ./...`）、`RISTA_RECOG_FULL=1` の全データの評価、`scripts/check-cpp.sh`、macOS・Windows・arm64。
- 実際の認識器の読み（認識器はまだ無い）。答え合わせの読みは合成。
- Vault はこの環境で使えず、参照も更新もしていない。

## 戻し方

この変更の 3 つのコミットを戻す。ページは使っていないので、ほかに影響は無い。

## 次回の最初のファイル

`web/recognize/gate.mjs` と `internal/recoggate/check.go`（答えの形）。確認の画面は `elements` を全部確かめさせる。
