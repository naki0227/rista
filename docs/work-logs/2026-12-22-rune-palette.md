# 作業報告: ルーンの文字盤（最小限）と、ブラウザの確認の Firefox・WebKit・タッチ（2026-12-22）

- 日時: 2026-12-22T01:02Z 開始、`tools/check.sh` は 01:15Z から（作業環境の `date -u`）
- 目的: オーナーの答え（2026-12-22、D0017-8 = B）。Phase 3 は、パックの字母から作る最小限のルーンの文字盤を足し、Firefox・Safari・タッチ操作を確かめて終える。
- **Phase 3 はまだ終わりと書かない**。Firefox と WebKit は作業環境に無く、一度も動かしていない。CI の結果を待つ。

## 変えたこと

- 文字盤: `web/editor/palette.mjs`（新規）、`view.mjs`・`index.html`・`style.css`。字母は辞書 `packs/<id>.json` の新しい鍵 `letters` から作る（`internal/lexicon/packdata/dict.go`。`lexicon` の `Alphabet` を公開しただけで、表は1つのまま）。`web/app.mjs` は変えていない（218 行）。
- `web/examples.mjs`: フォーカスを移さずに入れる `insertAt` を `inputAt` から分けた。
- 保存の Blob の URL を捨てるのを 60 秒後にした（予防。手元で失敗を見たわけではない）。
- ページの説明: 文字盤の使い方を足し、「ファイルのパックが優先する」という古い文を今の動き（同じパックのファイルだけ開く）に直した。
- ブラウザの確認: `scripts/browser-engine.mjs`（新規。ブラウザの選択、タッチ、ドラッグ）、`check-browser.sh`（`RISTA_BROWSERS`）、CI の `browser` を 3 つの行列に。
- 文書: ADR 0017（段階 7c）、ADR 0023、`docs/building.md`、`CONTRIBUTING.md`、`specification/spatial-grammar.md`、TODO。`docs/owner-decisions.md` は別のブランチが答えを記録するので触っていない。

設計の理由と選ばなかった案は ADR 0017 の「段階 7c（最小限）で実装したこと」と ADR 0023 の 2026-12-22 の追記。

## 大きさ

| ファイル | 前 | 後 |
|---|---|---|
| `dist/rista.wasm`（TinyGo） | 602,761 | 602,761（SHA-256 も同じ） |
| `dist/rista-debug.wasm` | 639,004 | 639,004（SHA-256 も同じ） |

## 確認

- `gofmt -l cmd internal tools`: 出力なし。`go vet ./...`・`go test ./...`: 成功。
- `sh tools/check.sh`: 終了コード 0（7 分 17 秒）。ブラウザは Chromium 158.0.8127.88 で、両方のビルドに、ページとエディタをマウスとタッチ、デバッガをマウス、文字盤を両方で動かした。最後に `firefox was not run`・`webkit was not run` と出る。
- 文字盤の確認が壊れたコードを見つけること: 遅れた辞書の番、タップでのフォーカス、᚛᚜ のカーソルをそれぞれ壊し、どれも失敗した。
- `RISTA_BROWSERS=firefox`・`webkit`: 入っていないので終了コード 1（skip しない）。空・知らない名前は 2。

## 途中で分かったこと

- Chromium では、指を動かしたまま離すと「はじき」になり、すぐ後のタップが click にならない（ページではなくブラウザの動き）。試験のドラッグは、指を止めてから離す。

## 確かめていないこと

- Firefox・WebKit（CI で初めて動く）。Playwright の WebKit は Safari そのものではない。実機の Safari・スマートフォン・読み上げソフトは未確認。
- WebKit のタップが pointer イベントの種類を `touch` と伝えるか。違えば「タップで欄にフォーカスを移さない」の確認が CI で落ちる。
- Firefox・WebKit での指のドラッグ（Playwright に無い）と、古い WASM のメモリの解放。
- `go test -race ./...` と生成 C++ の検査は手元で動かしていない（CI で動く。C++ の生成は変えていない）。
- Vault: この環境では使えないので、参照も更新もしていない。

## 未決定のまま残した問い

- D0017-13（ローマ字の入力、代用、フォントの同梱）、D0017-10（C++ プレビュー）、D0023-4（3 つのブラウザをずっと動かすか）。

## 次回の最初のコマンド

PR の CI の `Browser E2E (Playwright, Firefox)` と `Browser E2E (Playwright, WebKit)` の結果を見る。落ちたら `scripts/check-palette-browser.mjs` と失敗したスクリプトから。
