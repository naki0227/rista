# 作業報告: Phase 2a 制御構文（ブロック・IF・FOR・スコープ）

- 日時: 2026-12-07（UTC。コンテナの時計で 04:00〜05:00 頃）
- ブランチ: `claude/phase2-control-flow`

## 目的

ロードマップ Phase 2（基本文法）の最初の縦切りとして、ブロック、`IF`／`ELSE IF`／`ELSE`、`FOR`（条件付き・無条件）、`BREAK`／`CONTINUE`、ブロックスコープを追加する。階乗・FizzBuzz に必要な `* / %` と関数は後続の PR に分ける（ADR 0004 の除算の扱いを含むため）。

## 変更

- `internal/ast/control.go`: `Block`・`If`・`For`・`Branch` を追加。
- `internal/syntax`: 予約語・`{ }`、文の並び（`}` で終わる文の後は `᛬` 省略可）、整形（4スペース字下げ）、入れ子の上限200段。
- `internal/check`: スコープの積み上げ、シャドーイングの禁止、条件の Bool 検査、`FOR` 外の `BREAK`／`CONTINUE` の検出。
- `internal/interp`: スコープ、制御の流れ、反復回数と出力量の上限（`RunLimited`・`DefaultLimits`）。
- `internal/cppgen/control.go`: C++ の `if`／`for (;;)` への生成。条件の外側の括弧を外して Clang の `-Wparentheses-equality` を避ける。
- テスト: ゴールデン3件（`if_else`・`loops`・`loop_overflow`）、否定テスト22件、上限、整形と fuzz の種、乱択差分テストの生成器に `IF`・`FOR`・`BREAK`・`CONTINUE` を追加、`check-wasm.mjs` に7件。
- 仕様: `specification/phase2.md`。

## 設計判断

- **シャドーイングは当面エラー**。許可は後から互換に足せるが、逆は壊れる。初学者の取り違えも防げる。関数導入時に再検討。
- **入れ子の上限と TinyGo のスタック**: 既存の Phase 1 でも、TinyGo 版は括弧が50段ほどで `fatal error: stack overflow` になっていた（goroutine のスタックが 64 KB で伸びない）。解析器の入れ子を200段に制限し、TinyGo のビルドに `-stack-size 1MB` を付けた。256 KB では括弧200段で落ち、512 KB で通ったので、1 MB は約2倍の余裕。WASM のファイルサイズは変わらない。標準 Go に切り替える必要はない。
- **実行の上限**はインタプリタだけに置き、言語の意味には含めない（生成 C++ は上限なし）。
- TinyGo のサイズ: `defer` を使うと 14.5 KB 増えたため、スコープの出入りは明示的に書いた。WASM は 184,259 → 202,379 bytes（+18 KB、制御構文の分）。標準 Go 版は 2,457,065 bytes。

## 検証

- `sh tools/check.sh`（Go 1.27.4・TinyGo 0.45.0・Node 24.23.0）: 成功。両版の出力・診断が一致。
- `sh scripts/check-cpp.sh`: GCC 13.3 と Clang 18.1 で9件とも成功（ASan・UBSan）。
- `RISTA_CPP_DIFF=150`（GCC、seed 1）と `RISTA_CPP_DIFF=150 RISTA_CPP_DIFF_SEED=1000`（Clang）: 一致。
- `FuzzParseFormat` 60秒（約670万入力）: 整形の不動点が成り立つ。

## 未確認・残り

- ページの見本は直線の式のまま。制御構文の見本はページに足していない。
- 公開ドメインへの再配信はこの PR のマージ後に別途依頼が必要。
- 次: `* / %`（ADR 0004 の除算規則）→ 関数 → 入れ子の魔法陣。最初に見るファイル: `docs/adr/0004-integer-semantics.md`、`internal/intops/intops.go`。
