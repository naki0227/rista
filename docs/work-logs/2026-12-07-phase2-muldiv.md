# 作業報告: Phase 2 乗算・除算・剰余（`* / %`）

- 日時: 2026-12-07（UTC。コンテナの時計で 05:00 頃）
- ブランチ: `claude/phase2-muldiv`（`claude/phase2-control-flow` の上に積む）

## 目的

ロードマップ Phase 2 の完了条件（階乗・FizzBuzz）に必要な `* / %` を、ADR 0004（proposed）の推奨案どおりに追加する。

## 変更

- `internal/intops`: `Mul`・`Div`・`Rem`・`Arith`、`Fault`（`Overflow`・`DivByZero`）。math/big と比べる境界テストと fuzz を新設（このパッケージには単体テストがなかった）。
- `internal/syntax`: `* / %` の字句と、`+ -` より高い優先順位。
- `internal/check/const.go`: 定数の乗除算の範囲外と、定数0の除数をコンパイルエラーにする。
- `internal/interp`: 演算を `intops.Arith` に一本化。
- `internal/cppgen/runtime.go`: 補助関数を `cppgen.go` から分離し、`rista_mul`・`rista_div`・`rista_rem`・`rista_div_by_zero` を追加。使う補助関数だけを出す（`%` だけのとき `rista_overflow` を出すと `-Wunused-function` になる。乱択差分テストで発見）。
- テスト: ゴールデン5件（`muldiv`・`fizzbuzz`・`div_zero`・`mul_overflow`・`rem_only`）、否定テスト7件、整形2件、差分テストの生成器に `* / %` と 0・-1 になりやすい除数、`check-wasm.mjs` に3件、例 `examples/factorial.rist`・`examples/fizzbuzz.rist`。

## 判断

- `x / 0` は被除数が変数でもコンパイルエラーにした（Go と同じ）。ADR 0004 の「定数なら」の解釈で、オーナーの判断で変えられるよう仕様に明記した。
- Hello world は文字列型が未決定（`language-spec.md` の未確定事項）なので、この PR では扱わない。FizzBuzz の例は文字列の代わりに負の数を出す。

## 検証

- `sh tools/check.sh`（Go 1.27.4・TinyGo 0.45.0・Node 24.23.0）: 成功。TinyGo 版の WASM は 203,323 bytes（+944）、標準 Go 版は 2,461,131 bytes。
- `sh scripts/check-cpp.sh`: GCC 13.3・Clang 18.1 でゴールデン14件成功。
- `RISTA_CPP_DIFF=300`（GCC）、`RISTA_CPP_DIFF=150 RISTA_CPP_DIFF_SEED=5000`（Clang）: 一致。
- `FuzzOps` 30秒: math/big と一致。

## 未確認・次

- ADR 0004 の採否はオーナー待ち。
- 次: 関数（`FUNC`・`RETURN`・引数・呼び出し）。最初に見るファイル: `specification/syntax.ebnf` の `Function`、`internal/check/check.go`。
