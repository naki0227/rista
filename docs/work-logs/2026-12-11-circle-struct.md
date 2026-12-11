# 作業報告: 魔法陣のレコードを四角形で（2026-12-11）

- 日時: 2026-12-11T10:40Z（`date -u` で取得）
- ブランチ: `claude/circle-struct`（`claude/proggen-records` の上に積む）

## 目的

オーナーの答え「四角形で」（2026-12-11）に従い、魔法陣でレコード `STRUCT` を四角形として描けるようにする。今回は認識済みの図形データ（`spatial.Diagram`）からプログラムに下ろす部分だけを作る。

## 変更

- `internal/spatial/rect.go`（新規）: `Rect`（ID・見出し・4つの角・欄）。形の検査（直角・向かい合う辺・時計回り）、囲む円、欄を上から下に読んで線形表記 `STRUCT 名前 { 欄᛬ 欄 }` を作る処理。
- `internal/spatial/diagram.go`: `Diagram.Rects`。四角形を木の節（`node.rect`）にする。四角形の中の円、いちばん外側の四角形はエラー。
- `internal/spatial/lower.go`: 四角形を `StructDecl` に下ろし、宣言した名前を後の文・関数の署名の解析に渡す（`syntax.ParseStmtWith`・`ParseHeaderWith`、`internal/syntax` に追加）。円周の `STRUCT` は四角形で描くよう案内する。
- 仕様: `specification/spatial-grammar.md` の新しい節（細部は試案と明記）。ADR 0015、owner-decisions、TODO。

## 理由と、選ばなかった案

- 四角形は、囲む円として包含・分離・読み順を決める。円と同じ判定を使い、新しい許容値は角と欄の分だけにした。
- 欄の順序は上から下（角0→角1 を上の辺とする）。円周に欄を並べる案は、四角形に「回る向き」がないので選ばなかった。
- 線形表記の文字列に直して既存のパーサで読む。名前・型の規則を二重に持たないため。`{` `}` `᛬` を欄に書けなくして、別の文を差し込めないようにした。

## 検証

- `go test ./internal/spatial ./internal/syntax`: 成功。新しい試験 `rect_test.go`（線形と同じ、回転・拡大縮小・平行移動で不変、欄の順序、エラー 18 件）。
- `sh tools/check.sh`: 下の「CI」を参照。

## CI

PR の CI で確かめる。

## 未確認・残り

- 線形のコードから四角形を作る自動配置（`FromProgram`・`web/layout.mjs`）、WASM の入力（`ristaEvaluateCircle`）、魔法陣のファイル `.ristc`、エディタでの描画、認識（Phase 6）。今は線形の `STRUCT` を含むプログラムをページで魔法陣にすると、円周の `STRUCT` のエラーになる（前からの動作で、案内の文だけ変わった）。
- 許容値（直角 0.15、辺 15%、欄の間は等間隔の 25%）は試作の値。紙での実験で見直す。
- Vault: この環境では使えないため参照・更新していない。

## 次回の最初

`internal/spatial/tree.go` の `FromProgramIn` に四角形の項目を足し、`internal/recogeval/layout.go` と `web/layout.mjs` に配置を足す。
