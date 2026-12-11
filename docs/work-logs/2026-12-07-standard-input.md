# 作業報告: 標準入力（readInt・readString・readLine）

- 日時: 2026-12-07 06:21 UTC 頃（`date -u` で取得）
- ブランチ: `claude/atcoder-input`（`claude/phase2-strings` の d9685a8 から。String が要るため #18 の上に積んだ）

## 目的

オーナーの依頼「AtCoder を全部解けるくらいにする」の1段目。オーナーは、入力を空白区切りで読む関数と `readLine()` にすることを決めた（2026-12-07）。

## 変更

- [ADR 0007](../adr/0007-standard-input.md)（一部採用）。細かい規則は提案のまま。
- `internal/check/builtin.go`: 予約関数を表にまとめ（`len`・`readInt`・`readString`・`readLine`）、`len` 専用の処理を一般化した。読み取り関数を使うかを `Info.Reads` に記録する。
- `internal/stdin`: 診断文と整数の書式（`ParseInt`）。インタプリタと C++ 生成の両方が使う。
- `internal/interp/input.go`: 読み取り。`Run`・`RunLimited` は入力を引数に取る。
- `internal/cppgen/input.go`: C++ の補助関数。UTF-8 の検査は Go の `utf8.ValidString` と同じ規則。
- CLI: `rista run FILE` は、読み取り関数を使うプログラムのときだけ標準入力を読む（64 MiB まで）。
- WASM・ページ: 「標準入力」の欄、例「標準入力を読む」。`ristaEvaluate`・`ristaEvaluateCircle` の2つ目の引数。
- テスト:
  - ゴールデン6件（`.in` を入力に使う。`scripts/check-cpp.sh` も対応）
  - `stdin` の単体テスト
  - CLI のテスト
  - WASM の入力5件
  - `TestCPPInputDifferential`（CI の C++ ジョブで GCC のときに実行）
- 例 `examples/sum.rist`（`sum.in` を入力に、例のテストで実行）。

## 検証

- `sh tools/check.sh`: 成功。gofmt・vet・test・build・両版の WASM ビルドと一致検査を含む。
- `CXX=g++ sh scripts/check-cpp.sh`、`CXX=clang++ sh scripts/check-cpp.sh`: どちらも 23 ok。
- `RISTA_CPP_DIFF=300 CXX=g++ go test -run TestCPPInputDifferential`: 3,000 個の入力で一致。
- Playwright（ローカルの `dist/`）で次を確認した。コンソールエラーはなかった。
  - 例「標準入力を読む」を「▶ 実行」と「▶ 魔法陣から実行」で動かし、どちらも `60` / `Hello, ᚱᛁᛊᛏᚨ` / `runes and spaces`。
  - 入力を変えると、整数でない語の診断が出る。
- WASM: TinyGo 版 267,822 bytes、標準 Go 版 2,645,489 bytes。#18 の時点（260,870 と 2,617,720）から、それぞれ約 7 KB と約 28 KB 増えた。

## 未確認

- clang での `TestCPPInputDifferential`（CI の clang の段では回していない）。
- 公開ページでの確認（再配信はしていない）。
- 大きな入力（数 MiB）での速さ。配列を入れるときに測る。

## 次回

1. #18 がマージされたら、この PR の向き先を main に変える。
2. 配列（ADR 0008）: `[]Int` の型、参照の意味、`copy`、境界検査。最初のファイルは `internal/ast/ast.go`（`Type` の拡張）。

## レビュー対応: 語の形を範囲より先に見る（2026-12-09T01:52Z）

レビュー（談話室スレッド 1 #2621〜#2627）で、`99999999999999999999x` が「範囲外」になると指摘された。ADR 0007 は「語全体が符号と数字」でなければ「整数でない」と決めているので、仕様と食い違っていた。`internal/stdin.ParseInt` と生成 C++ の `rista_scan_int` の両方で、桁あふれに気づいても語の最後まで形を確かめてから「範囲外」を返すようにした。

- 先に失敗する試験: `TestParseInt` に `99999999999999999999x`・`-99999999999999999999x`・`x99999999999999999999`・0 を 29 個並べた `…0001`（1）・0 埋めの `-…9223372036854775808`（読める）と `+…9223372036854775808`（範囲外）を足した。直す前は 2 件が失敗した。
- 差分試験 `TestCPPInputDifferential` の断片に `99999999999999999999` と 0 を 21 個並べた語を足した。`RISTA_CPP_DIFF=300` で通る。生成 C++ を g++ で直接動かして、3 つの語でインタプリタと同じエラーと値になることも確かめた。
- 生成 C++ のゴールデン 4 本を `-update` で書き直した（実行時の関数の中身だけ）。ADR 0007 のエラーの節に順序を書いた。
