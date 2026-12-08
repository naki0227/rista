# 作業報告: 言語パックのページ（ADR 0016 の段階 3）

- 日時: 2026-12-08 10:27 UTC 頃（`date -u` で取得。文書を書いた時刻。検証の時刻は下の表）
- ブランチ: `claude/packs-page`（`claude/packs-cli` の上に積んだ）
- 設計と判断は [ADR 0016](../adr/0016-language-packs.md)（提案。オーナーの確認待ち）。

## 目的

段階 2 の WASM の API（`{pack}`・`ristaConvert`・`ristaPacks`）を使い、ページでパックを選び、コードを変換し、語彙の由来を「辞書」の欄で見られるようにする。WASM は大きくしない。

## 変更

- **ページ** `web/packs.mjs`（新規、DOM なし）・`web/dictionary.mjs`（新規）・`app.mjs`・`index.html`・`style.css`・`circle.mjs`:
  - エディタの上に「言語パック」の選択。`rista.packs()` から作り、試案は「（試案）」と「試案」の印。既定は `latin`。
  - 切り替える前から「変換でレイアウトが整え直される」と書き、変換のあとも知らせる。断られたら文字と前のパックを残し、理由を赤で出す。空のエディタは変換しない（`convert` は空のプログラムを断るため）。
  - 実行・円の木・円からの実行に `{pack}`。円の IF・ELSE・FOR の印は辞書の綴りで見分ける（`renderCircle` の第3引数。`latin` では前と同じ正規表現）。
  - 例は `latin` のまま。ほかのパックでは `latin` から変換して入れる。
  - JSON の魔法陣データの欄は `latin` のまま（見本が `latin` のため。説明に書いた）。
- **辞書**: `tools/packgen -dict DIR`（`internal/lexicon/packdata/dict.go`）が `dist/packs/<id>.json` を作る。全列と `source_url`（出典の列全体が https の URL のときだけ）。`scripts/build-wasm.sh` が両方の版で走らせる。`zz_tables.go` と WASM は変わらない。値は `textContent` で入れ、リンクは https だけ。史料の状態は色・文字・枠の線で分ける。
- **フォント**: 同梱しない。`--runic`（Noto Sans Runic、Segoe UI Historic、Segoe UI Symbol、Junicode、BabelStone Runic、Quivira）を指定。
- **試験**: `scripts/check-page.mjs`（`packs.mjs` の切り替え・断り・空・例・綴り・出典の規則を Node で）、`scripts/check-dictionary.mjs`（JSON がパックごとに1つだけ、行数と各列が TSV と同じ、鍵が余分でない、https の規則、辞書の綴りが WASM の変換と同じ）、`check-wasm-packs.mjs`（13 個の例を各パックで実行して同じ出力、`latin` へ戻すと整形した `latin`、断りでパックが変わらない）、`packdata` の `TestSourceURL`・`TestDictionary`。`tools/check.sh` に足した。
- **文書**: ADR 0016（状態、決定 2 の辞書の置き場所、「段階 3 で実装したこと」）、仕様、README、TODO。

## 測定

- WASM（TinyGo 0.45.0）: 432,851 バイト（変わらない）。
- 辞書の JSON: `latin.json` 5,847 バイト、`younger-draft.json` 7,908 バイト。
- 標準 Go 版は 3,070,684 バイト。段階 2 の報告の 3,070,828 と違うが、この作業の前のコミット（HEAD）を別のディレクトリでビルドしても 3,070,655 で、置き場所で変わる。WASM に入るコードは変えていない。

## 検証

2026-12-08 10:20〜10:26 UTC に動かした（Go 1.27.4、TinyGo 0.45.0、Node 24.23.0）。

| コマンド | 結果 |
|---|---|
| `gofmt -l cmd internal tools` | 出力なし |
| `go vet ./...` | 成功 |
| `go test ./...` | 成功 |
| `sh tools/check.sh` | 終了コード 0。`page logic: ok`、`{"dictionaries":["dist","dist-go"],"packs":2,"rows":68}`、WASM 432,851 バイト |
| Playwright（headless Chromium、`deviceScaleFactor` 1） | FizzBuzz を `younger-draft` に変換して実行・円から実行で同じ出力、円の見出しがルーンの綴り、例「関数と再帰」が変換されて入る、辞書 17 行、`latin` に戻して同じ出力、`if := 1` の変換が断られて `latin` のまま。コンソールの誤り 0 |

`-race`・`scripts/check-cpp.sh` は動かしていない（Go と C++ の生成は変えていない）。

## 未確認・残り

- 今のデータの出典は「Zoëga ✔ b.html」のような文で、https の URL だけの列がないので、リンクは出ない。出典の列を URL にするか、別の列を足すかはデータの形の判断（決定 2）。
- 実行環境にルーンのフォントがないと豆腐（□）になる。今回の Chromium では表示された。
- 凡例の「IF・ELSE・FOR は…」と説明の文はラテン文字の綴りのまま。
- `auto`、綴りの採用、WASM の大きさの判断 11 は前のまま。

## レビュー対応（2026-12-08 10:30〜10:42 UTC、`date -u` で取得）

レビュー（指摘5件、すべて中・低）に対応した。

- **URL の規則を1つに**: リンクにできる出典は `packdata.SourceURL` だけで決める。ASCII（非 ASCII はパーセントエンコード）、小文字の DNS 名（最後の区切りは英字で始まる）、ユーザー・ポートなし、パスつき（少なくとも `/`）、`%` は必ず2桁の16進、`.`・`..`（`%2e` も）の区切りなし、`url.Parse` で同じ形。`http://`・`https://` で始まるのに合わない出典は `Check` が「a source URL must be https, percent-encoded ASCII, with a lower-case host, no port and a path」で止める。`web/packs.mjs` の `sourceLink` は同じ正規表現と `new URL(href).href === href` を確かめる。例は `internal/lexicon/packdata/testdata/source-urls.tsv`（56 件。レビューの「末尾の / なし」「非 ASCII のパス」「大文字のホスト」「:443」「|」「%zz」を含む）にまとめ、Go（`TestSourceURL`・`TestCheckSourceURL`）、Node（`check-page.mjs`）、Chromium（`check-page-browser.mjs`）の3つで同じ答えになることを確かめる。`check-dictionary.mjs` は独自の正規表現をやめ、`source_url` が空か出典そのもの、URL らしい出典は必ずリンク、`sourceLink` が Go の書いたものをそのまま受ける、を確かめる。
- **再建形の `*`**: 値に `*` がひとつもないときだけ前に付ける（「skila < *skulōną」はそのまま）。
- **切り替えの知らせ**: 前からの注意（`#pack-note`）は消さず、切り替えの結果は別の `<p id="pack-status" role="status">` に出す。同じパックを選び直しても何もしない（前の誤りも残る）。
- **ADR 0016 の段階の計画**: 辞書は `dist/packs/<id>.json`、リンクは https の URL の出典だけ、今の行にはまだない、と直した。段階 3 の節にも URL の規則とブラウザの試験を書いた。
- **`exampleIn`**: `typeof got.text === "string"` を確かめ、壊れた答えは誤りにする（試験を追加）。
- **ブラウザの試験** `scripts/check-page-browser.mjs`（新規）: 組み立てた `dist` を Node の `http` で出し、Playwright の Chromium で開く。辞書の JSON を `page.route` で差し替えて悪意ある行と題を入れ、文字のままであること・リンクは https の1行だけ（`rel`・`target` つき）、試案での実行・円・円からの実行が `latin` と同じ出力、断られた切り替えで文字・パック・選択が残り注意も消えない、同じパックの選び直しで知らせが変わらない、FizzBuzz の例が変換されて入り円の見出し5つが試案の綴り、を確かめる。`tools/check.sh` は `node -e "require('playwright')"` が通るときだけ `dist`・`dist-go` で動かし、通らなければ `browser check: skipped (no playwright)` と出す。**GitHub の CI には Playwright がないので、CI ではこの試験は飛ばされる。**
- **変異の試験**（`dist` の写しを変えて `check-page-browser.mjs` を動かした）: w1（出典を `innerHTML`）、w2（`withPack()` が `{}`）、w3（断られたあと選択を戻さない）、w4（円が見出しの引数を無視）、w5（例を変換しない）はすべて落ちた。追加の w6（同じパックで知らせを消す）、w7（知らせを注意の行に書く）、w9（`rel` を消す）も落ちた。w8（`*` を `startsWith` に戻す）はブラウザの試験では残るが、`check-page.mjs` が落とす。

### 検証（2026-12-08 10:41〜10:42 UTC）

| コマンド | 結果 |
|---|---|
| `gofmt -l cmd internal tools` | 出力なし |
| `go vet ./...` | 成功 |
| `go test ./...` | 成功 |
| `sh tools/check.sh` | 終了コード 0。`page logic: ok`、辞書 2 パック 68 行、ブラウザの試験を `dist`・`dist-go` で実行（Chromium 158、URL の例 56 件）。WASM 432,851 バイト（変わらない）、標準 Go 版 3,070,684 バイト |

- 未確認: Playwright のない環境での `skipped` の分岐は、モジュール名を変えた同じ `if` で表示だけ確かめた。Ctrl+Z が変換のあと乱れる件（ブラウザの標準の取り消しはプログラムからの代入を扱えない）は残る。
- 次回の最初の作業: `sh tools/check.sh`。CI に Playwright を入れるかはオーナーと決める（依存と実行時間が増える）。

### 最終の検証（2026-12-08 10:48〜11:00 UTC）

レビューの再確認で、試案の印が隠れても通る試験の穴が見つかったので、`check-page-browser.mjs` に印の表示・非表示の確認を足した（印を常に隠す版が失敗するのを確かめた）。そのあと最終の状態で動かした。どれも終了コード 0。

| コマンド | 結果 |
|---|---|
| `sh tools/check.sh` | 成功。`dist/rista.wasm` は 432,851 バイト（変わらず）。`page logic: ok`、辞書 2 パック 68 行、ブラウザの検査を `dist`・`dist-go` で実行（Chromium 158） |
| `CGO_ENABLED=1 go test -count=1 -race ./...` | 成功 |
| `CXX=g++ sh scripts/check-cpp.sh`・`CXX=clang++ sh scripts/check-cpp.sh` | `C++ goldens: 79 ok` |
| g++・clang の差分試験 | PASS |

GitHub の CI には Playwright がないので、そこではブラウザの検査は `browser check: skipped (no playwright)` と出て動かない。

## 次回の最初の作業

- オーナーの判断 11（WASM の大きさ）と、出典のリンクの形への返事を確認する。
- `sh tools/check.sh` を走らせ、`python3 -m http.server -d dist` でページを開いて「言語パック」と「辞書」を確かめる。
