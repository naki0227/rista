# 魔法陣（円1つ）から共通 AST へ

2026-12-07 03:30 UTC 前後（12:30 JST 前後）に実装・検証した。目的は Phase 1 の「同じ AST に下がる小さな魔法陣」と、線形表記との同値性の確認。

## 変更

- `internal/spatial`: 円の幾何を検証し、᛭ から時計回りの角度で文を並べ、各文を `syntax.ParseStmt` で読んで `ast.Program` にする。仕様は [spatial-grammar.md](../../specification/spatial-grammar.md) の「Phase 1 の実装」。
- `cmd/rista-wasm`: `ristaEvaluateCircle` を追加した。JavaScript のオブジェクトを `syscall/js` で読み、`encoding/json` は使わない（談話室での相談で出た「JS で読んで WASM には値だけ渡す」案）。結果には同じ意味の線形表記 `linear` を含める。
- `web/`: 魔法陣データの編集欄、SVG プレビュー（文字は `textContent` で入れ、マークアップとして解釈しない）、実行ボタンを追加した。

## 検証

- `go test ./internal/spatial`: 線形との同値性、データの並び順に依存しないこと、平行移動・拡大縮小・回転で不変、鏡映で順序が変わること、境界（半径の許容差の内側と外側）、不正入力12種。
- `sh tools/check.sh`: TinyGo 版と標準 Go 版で、魔法陣の6ケース（正常、回転、曖昧、文の構文エラー、形の不正2種）が一致。
- Chromium（Playwright）で `dist/` を開き、線形と魔法陣の実行、SVG 描画、JSON の不正と実行時エラーの表示を確認した。コンソールエラーはなし。
- 展開後の WASM: TinyGo 184,259 bytes（`math` の三角関数などで +27 KB）、標準 Go 2,404,243 bytes。

## 未確認・残課題

- 許容値（半径±15%、3°）は仮の値で、紙での実験が必要。
- ネストした円、反復、`.rist` の保存形式は未着手。公開ドメインへの配信は未実施（Cloudflare の権限が要る）。

## ロールバック

この PR を revert すると線形入力だけに戻る。
