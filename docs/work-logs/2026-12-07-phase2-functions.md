# 作業報告: Phase 2 関数（`FUNC`・`RETURN`・呼び出し）

- 日時: 2026-12-07（UTC。コンテナの時計で 05:00〜06:00 頃）
- ブランチ: `claude/phase2-functions`（`claude/phase2-muldiv` の上に積む）

## 目的

ロードマップ Phase 2 の「関数」。`syntax.ebnf` の草案（`Function`・`Call`、区切り `᛫`）に沿って、関数の宣言・呼び出し・再帰を線形の構文に追加する。

## 変更

- `internal/ast/func.go`: `FuncDecl`・`Param`・`Return`・`CallStmt`・`Call`。
- `internal/syntax/func.go`: 宣言・`RETURN`・引数リストの解析と整形。`FUNC` はトップレベルだけ。呼び出しの括弧も入れ子の段数に数える。
- `internal/check/func.go`: 関数を先に登録してから本体を検査する（再帰・後方参照のため）。本体はトップレベルの変数を見ない。戻り値・引数の型、`RETURN` 漏れ（Go と同じ単純な規則）、名前の衝突を検査。
- `internal/interp`: 呼び出し、`RETURN` の流れ、**評価の深さの上限**（1,500。関数をまたいで合計）。
- `internal/cppgen/func.go`: プロトタイプと定義、`f_` の名前、呼び出しの一時変数。
- `scripts/build-wasm.sh`: TinyGo の goroutine スタックを 1 MB から 2 MB に。
- テスト: ゴールデン2件（`functions`・`recursion_overflow`）、否定テスト27件、深さの上限、整形と fuzz の種、`check-wasm.mjs` に5件（再帰が TinyGo と V8 のスタックを溢れさせないこと）。乱択差分テストの生成器を `proggen_test.go` に分け、関数（引数、早期 `RETURN`、ループ内の `RETURN`、呼び出しを含む式）を生成。CI の差分テストを 80 → 200 件に増やし、Clang は別の seed にした。
- 例: `examples/recursion.rist`（フィボナッチと最大公約数）。

## 判断

- **関数からトップレベルの変数は見えない**、**FUNC はトップレベルだけ**、**シャドーイング禁止**は、どれも後から緩められる側を選んだ暫定案。グローバル変数・クロージャ・入れ子関数は未決定のまま。
- **評価の深さの上限**: TinyGo 版は再帰が深いと、goroutine のスタック（`fatal error: stack overflow`）か V8 の WASM 用スタック（`RangeError: Maximum call stack size exceeded`）のどちらかで落ちる。ページが壊れた状態になるので、インタプリタの再帰（ブロックと式）を数えて止める。6種類の再帰の形（単純、ブロック20段・190段、式190段、単項190段、引数の入れ子）で、スタック 1 MB・2 MB と上限 1,000〜6,000 を実測した。2 MB で約3,000段まで動くので、上限 1,500 とした（約2倍の余裕）。単純な再帰は約200段まで。
  - 再帰の段数をもっと増やすには、インタプリタの再帰を減らす（明示的なスタックにする）必要がある。今回は見送り。
- 呼び出しごとの上限（Calls）も試したが、深さの上限に含まれるので削った。
- TinyGo のサイズ: 203,323 → 222,978 bytes（+19.6 KB）。標準 Go 版は 2,527,440 bytes。`print(7 - 3)` の平均実行時間は 0.10 → 0.25 ms に増えた（呼び出しごとの 2 MB のスタック確保が主因とみられるが未計測）。

## 検証

- `sh tools/check.sh`（Go 1.27.4・TinyGo 0.45.0・Node 24.23.0）: 成功。両版の出力・診断が一致。
- `sh scripts/check-cpp.sh`: GCC 13.3・Clang 18.1 でゴールデン16件成功。
- `RISTA_CPP_DIFF=250`（GCC、seed 1）、`RISTA_CPP_DIFF=200 RISTA_CPP_DIFF_SEED=9000`（Clang）: 一致。
- `FuzzParseFormat` 45秒: 整形が安定。

## 未確認・次

- 差分テストの約6割は定数の範囲外・ゼロ除算でコンパイル時に弾かれる（実行される分は1回あたり約100件）。
- ブラウザ（Chrome・Firefox・Safari）での深い再帰の挙動は未確認。Node.js（V8）でのみ実測。
- 次: 入れ子の魔法陣（子の円をブロックに下ろす）。最初に見るファイル: `internal/spatial/circle.go`、`specification/spatial-grammar.md`。
