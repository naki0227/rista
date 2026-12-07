# Phase 1 最小の縦切りの完了報告

2026-12-07 03:10 UTC（12:10 JST）時点。オーナーの goal「完成まで」に対し、ロードマップ Phase 1 の「次へ進む条件」を満たした範囲と、オーナーの操作が要る残りをまとめる。

## Phase 1 の条件と根拠

| 条件（docs/roadmap.md） | 状態 | 根拠 |
|---|---|---|
| 両表現の AST・結果が等しい | 満たした | `internal/spatial` のテスト（線形との同値、回転・拡大・平行移動で不変）、WASM の魔法陣6ケース |
| 型エラーを検出 | 満たした | `TestCompileErrors`（型・未定義・再宣言・リテラル範囲・定数オーバーフローなど26件） |
| 生成 C++ を実行 | 満たした | ゴールデン6件と乱択差分テストを GCC・Clang の両方で、`-Werror` と ASan/UBSan 付きで CI 実行 |

PR: naki0227/rista#5（CI）、#6（手書きパーサ）、#7（ADR 0004 proposed）、#8（線形の縦切り）、#9（魔法陣）、#10（CLI と本報告）。#5〜#7 はマージ済み、#8 以降は談話室のレビュー OK と Checks の確認後にマージする。

## オーナーの判断・操作が要ること

- ADR 0004（整数の意味）の採否。実装は推奨案 A。A 以外なら `internal/intops` と `internal/cppgen` の補助関数を差し替える。
- 公開ドメインへの再配信。公開は権限者の操作で、この作業環境には Cloudflare の権限がない。`sh tools/check.sh` の後、`dist/` を `rista-wasm`、`dist-go/` を `rista-wasm-go` に配信し、README のブラウザ計測手順で確認する。
- main のブランチ保護で `Format, vet, test, build, WASM (TinyGo and Go)`、`Race test`、`Generated C++ compiles and runs` を必須チェックにする（Settings → Branches）。

## 次（Phase 2）の最初の一歩

`specification/syntax.ebnf` の `If` と `Block` を `internal/syntax/parser.go` に加え、ブロックごとのスコープを `internal/check/check.go` に入れる。魔法陣側は、円の包含を `internal/spatial` でブロックに対応させる（spatial-grammar.md の包含条件）。乗算・除算は ADR 0004 の採否の後に入れる。

## Private Vault

参照・更新とも未実施（この作業環境から確認できる手段がない）。
