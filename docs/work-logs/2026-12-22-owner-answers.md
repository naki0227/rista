# 作業報告: オーナーの 6 つの答えの反映、Go 1.27、公開用ビルドの歯止め（2026-12-22）

- 日時: 2026-12-22T01:00Z〜01:17Z（作業環境の `date -u`）
- 目的: オーナーが 2026-12-22 に「全部おすすめで」と答えた 6 つの問い（W-3 = A、D0017-8 = B、D0019-2 = C、D0019-4 = A、D0020-3 = A、D0020-12 = A）を記録し、文書と設定だけで済むものを反映する。ほかの問いは開いたまま。

## 変えたこと

- 答えの記録: [owner-decisions.md](../owner-decisions.md)、ADR 0017・0019・0020（答えた問いだけ。ADR 全体の状態は提案のまま）、ADR 0023 の見直し条件（CI の行列は変えない）。
- W-3: [phase4-report.md](../phase4-report.md) の末尾に、Phase 4 を**達成**とする追記。前の本文と判定は変えていない。TODO.md と roadmap.md の Phase 4 の記述を合わせた。
- D0019-4: `go.mod` を `go 1.23.0` から `go 1.27.0` に。[building.md](../building.md) に対応の表。README・CONTRIBUTING・`ci.yml` の注釈の古い記述も直した（building.md の、Apple clang を実験のジョブとする記述を含む）。CI の版（Go 1.27.x、TinyGo 0.45.0）は変えていない。
- D0019-2: `scripts/build-wasm.sh --release`（`+dirty`・`unknown` なら終了コード 1、出力先を空にしてから作る）、試験 `scripts/check-release-guard.sh`（`tools/check.sh` から動く）、[release-checklist.md](../release-checklist.md)。**タグ・リリース・公開・配信はしていない。**

## 選んだ形と理由

- `go 1.27` ではなく `go 1.27.0`: 古い Go が自動で取りに行くツールチェーンの名前は `go.mod` の版から作られる。proxy.golang.org に `go1.27.0` は有り（302）、`go1.27` は無い（404）。
- 歯止めは既定のビルドには掛けない。開発中と CI は `+dirty` でもページを作る必要がある。`--release` はビルドの前と後の 2 回確かめる（途中の変更を見逃さない）。`git status` が失敗したときも、分からないものとして断る。
- 試験は、一時的なリポジトリと、`tinygo`・`go` の代わりの小さなスクリプトで本物の `build-wasm.sh` を動かす。実際の作業ツリーの状態に頼らず、1 秒かからない。歯止めを外すと落ちることを確かめた。
- 点検表の `tar` に `--mode` を付けた。付けないと、umask の違う clone で SHA-256 が変わった。付けると 2 つの場所で同じになった。

## 確認（go1.27.4、TinyGo 0.45.0、Node 24.23.0。コミット `d7720e0`。その後の変更はこの報告と点検表の `--mode` だけ）

| 検査 | 結果 |
|---|---|
| `gofmt -l .`・`go vet ./...`（01:04Z） | 出力なし・終了コード 0 |
| `go test ./...`（01:04:47Z〜01:05:55Z） | すべて ok |
| `sh tools/check.sh`（01:05:55Z〜01:12:56Z） | 終了コード 0。Chromium 158.0.8127.88 の確認も両版で動いた（skip なし） |
| `sh scripts/check-cpp.sh`（g++ 13.3.0、〜01:15:40Z） | 終了コード 0。ゴールデン 121・例 32・魔法陣のファイル 9 |
| `sh scripts/build-wasm.sh --release`（きれいな作業ツリー、別の clone、`--release go`） | 成功。追跡していないファイルを 1 つ置くと終了コード 1 |

大きさ（`go.mod` を上げる前 → 後）: TinyGo の `rista.wasm` 602,761 → 602,761、`rista-debug.wasm` 639,004 → 639,004（どちらも `cmp` で一致）。標準 Go 版（`-trimpath -buildvcs=false`）3,500,167 → 3,499,377（−790）。

動かしていないもの: clang での `check-cpp.sh`、`go test -race ./...` の全体、`RISTA_CPP_DIFF` の差分テスト、macOS・Windows・arm64（PR の CI で見る）。タグからのビルドの `rista version` と `go install …@版`（タグが無い）。

## 残り

- オーナーの操作・判断: 最初の版の番号と時期（D0019-5）、タグ、GitHub Releases、配信。配布物にライセンス文を入れるか（点検表の「確かめる」）。
- 別の PR: ルーンの文字盤と Firefox・Safari・タッチの確認（Phase 3 の終わり）、`Reading` の疑いの欄（D0020-12）。
- Vault: この環境では使えないので、参照も更新もしていない。

## 次回の最初のファイル

[release-checklist.md](../release-checklist.md)（リリースするとき）、`web/editor/view.mjs`（文字盤）。
