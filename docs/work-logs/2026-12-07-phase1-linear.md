# Phase 1 の線形の縦切り

2026-12-07 03:00 UTC 前後（12:00 JST 前後）に実装・検証した。目的は、ロードマップ Phase 1 の「整数・Bool・変数・加算・print、型検査、C++ 生成」を、線形入力で一通り動かすこと。仕様は [phase1.md](../../specification/phase1.md)。

## 判断

- 整数は ADR 0004（proposed）の推奨案 A（検査付き 64 bit）で実装した。オーナーから goal「完成まで」を受け、判断待ちで止めない指示と解釈した。A は誤りを黙って通さない保守的な案で、後から B（折り返し）へ緩めるのは `internal/intops` と C++ の補助関数の差し替えで済む。採否はオーナーが決める。
- 責務ごとにパッケージを分けた。`ast`（共通 AST）、`syntax`（字句・構文・整形）、`check`（型検査・定数の範囲検査）、`interp`（基準となる意味）、`cppgen`（C++ 生成）、`intops`（検査付き演算）、`compiler`（パイプライン）。ADR 0001 に沿い、魔法陣の入力も `ast` に下ろす。
- WASM に入るパッケージでは `fmt` と `strconv.Quote` を使わない。TinyGo 版で `fmt`（と reflection）が約37 KB、引用符処理の表が約22 KB を占めたため。標準 Go に切り替える必要はなかった。

## 検証（Go 1.27.4 / TinyGo 0.45.0 / Node 24.23.0 / GCC 13.3.0）

- `sh tools/check.sh`、`go test -race ./...`: 成功。
- `sh scripts/check-cpp.sh`: ゴールデン6件（正常、短絡評価、実行時オーバーフロー、評価順、C++ の予約語と衝突する名前など）を `-Werror` と ASan/UBSan でコンパイル・実行し、Go インタプリタの出力・診断・終了コードと一致。
- `RISTA_CPP_DIFF=600 go test -run TestCPPDifferential ./internal/compiler`: 乱択600件で一致（246件は定数の範囲外でコンパイルエラーになり比較対象外）。最初の実行で、自分自身との比較（`v1 < v1`）が GCC の `-Wtautological-compare` で `-Werror` に落ちる不具合を見つけ、生成コードでその警告を無効にした。
- `go test -fuzz FuzzParseFormat` 45秒（約557万入力）: 整形の不動点が成立。
- 展開後の WASM: TinyGo 157,308 bytes（手書きパーサ時点の 102,338 から増加、言語の拡張分）、標準 Go 2,324,454 bytes。
- Clang 18.1.3（`libclang-rt-18-dev` を導入）でもゴールデン6件と乱択400件が一致。その過程で、自己代入（`v0 = v0`）が Clang の `-Wself-assign` で `-Werror` に落ちる不具合を見つけ、Clang のときだけその警告を無効にした。CI の cpp ジョブに Clang での同じ検査を加えた。

## 互換性

以前は不正だった `print(7 - 3 - 1)` や `print(-7 - 3)` が正しいプログラムになった。診断文は位置つきの新しい形式に変わった。WASM の評価関数は実行時エラーのとき `output` と `error` の両方を返す。

## 次回

魔法陣データ（1つの円）から同じ AST を作る前段（`internal/spatial`）を別 PR にする。その次に WASM とページから魔法陣データを実行できるようにする。

## ロールバック

この PR を revert すると手書きパーサの段階（受け付けるのは `print(<整数> - <整数>)` のみ）に戻る。
