# Rista

A spatial programming language inspired by historical runes.

Rista derives its name from Old Norse *rísta* (to carve or incise). Source files use the **`.rist`** extension.

Rista aims to make magic circles executable programs, combining historical writing systems with programming education. Elder Futhark is the primary script; Younger Futhark is planned as an alternative. The language targets static typing, object-oriented programming and C++ code generation.

**Status: early design. A minimal Go compiler prototype supports subtraction and print.**

## 開発方針
- [開発エージェント共通規約](AGENTS.md)
- [コントリビューションガイド](CONTRIBUTING.md)
- [開発ロードマップ](docs/roadmap.md)

## 設計資料
- [背景・先行研究・命名](docs/research-and-background.md)
- [初期言語仕様](specification/language-spec.md)
- [字句規則草案](specification/lexical.regex)
- [線形構文の検証用草案](specification/syntax.ebnf)
- [空間文法・レイアウト](specification/spatial-grammar.md)
- [歴史語彙・数詞・記号](specification/language-packs.md)
- [型・実行・デバッグ](specification/runtime.md)
- [ADR候補](docs/adr/0001-frontend-semantics.md)
- [Todo](TODO.md)
- [作業報告](docs/work-logs/2026-12-05-design-capture.md)

実装言語・既存コードの再利用・ライセンスは未決定。CLIコマンド例は将来の構想であり、実行可能な機能ではない。

## WASM 試作

Go 1.23 以上で、同じツールチェーンの `wasm_exec.js` と静的ページを `dist/` にまとめる。入力範囲と整数の扱いは [ADR 0002](docs/adr/0002-minimal-compiler-prototype.md) を参照。

```sh
sh scripts/build-wasm.sh
node scripts/check-wasm.mjs  # Node.js 22 でオフライン検証・計測
python3 -m http.server 8000 --bind 127.0.0.1 --directory dist
```

ブラウザで `http://127.0.0.1:8000/` を開き、実行を押すと `print(7 - 3)` の出力 `4` が表示される。末尾に `;` を加えて実行すると診断が表示される。

### TinyGo 版

TinyGo 0.45 の `tinygo build -target wasm -opt z -no-debug` で同じ `./cmd/rista-wasm` をビルドする。サイズを優先して最適化し、デバッグ情報を省く。TinyGo 同梱の `$(tinygo env TINYGOROOT)/targets/wasm_exec.js` を WASM と一緒に `dist-tinygo/` に配置する。

```sh
sh scripts/build-wasm.sh tinygo
node scripts/check-wasm.mjs tinygo
python3 -m http.server 8001 --bind 127.0.0.1 --directory dist-tinygo
```

`http://127.0.0.1:8001/` で TinyGo 版を試せる。両版の Node.js 検証は上記のコマンドで個別に実行する。同じ期待値で正常出力、空入力と不正入力の診断、符号付き64ビット整数の範囲外診断、試作で表現可能な正負の最大絶対値、1,000回の連続評価を確認する。

### Cloudflare Workers Static Assets

- [標準 Go 版](https://rista-wasm.enludus.com/)
- [TinyGo 版](https://rista-wasm-tiny.enludus.com/)（[workers.dev](https://ai-rista-wasm-tiny.nakinakipal.workers.dev/)）

TinyGo 版は `sh scripts/build-wasm.sh tinygo` の出力 `dist-tinygo/` を別 Worker `ai-rista-wasm-tiny` に配信する。標準 Go 版の配信先には下記の手順で `dist/` を使う。

[Cloudflare CLI 公式手順](https://developers.cloudflare.com/cf/projects/#deploy-a-static-assets-directory)に従い、`cf` を利用できる環境でリポジトリのルートから実行する。`cloudflare.config.ts` の Worker 名は `rista-wasm-prototype`。

```sh
sh scripts/build-wasm.sh
cf auth login
cf deploy ./dist
```

デプロイ結果に表示された公開 URL を開き、ローカルと同じ正常入力と不正入力を確認する。計測時は同じブラウザと端末を使い、開発者ツールでキャッシュを無効化してページを5回再読み込みする。各回の「実行可能まで」と、初回クリック時の「実行」を記録する。WASM サイズは画面に表示される展開後のバイト数を使う。起動時間は WASM の取得開始から Go の評価関数が呼び出せるまで、実行時間は JavaScript から評価関数を呼び出して結果を受け取るまで。計測には HTML と JavaScript の取得や画面描画は含まれない。ブラウザのバージョン、端末、回線、日時とともに記録する。

ローカルの Node.js 実測と条件は [WASM 作業報告](docs/work-logs/2026-12-05-wasm-prototype.md) を参照。
TinyGo とのオフライン比較は [TinyGo 作業報告](docs/work-logs/2026-12-06-tinygo-wasm.md) を参照。
公開 URL の転送量と TTFB は [公開比較の作業報告](docs/work-logs/2026-12-06-public-wasm-comparison.md) を参照。
