# 作業報告: 魔法陣のクラスと interface（ADR 0024 段階 5）

- 日時: 2026-12-14 19:43 UTC（`date -u`。作業の始まりは 19:2x 頃、正確な時刻は取っていない）
- ブランチ: `claude/circle-classes`（`claude/phase4-report` = PR #80 の先頭に `claude/editor-rects` を merge した上）

## 目的

ADR 0024 の 10 と段階 5: クラスと interface を魔法陣に描けるようにし、線形表記と同じ AST・同じ命令に下ろす。今までは「a magic circle cannot hold a CLASS/an INTERFACE yet」と断っていた。

## 決まっていたこと（オーナーの答え）と、それに従った形

- 2026-12-07: 中心に名前を書くのは関数とクラスだけ。2026-12-11: `STRUCT` は四角形。種別は形と予約語の両方で示し、推測しない（ADR 0024 の 10）。
- 2026-12-14「おすすめで」: D0024-1〜12・14・15・17 は提案どおり。D0024-12 = **クラスの欄は円周に書く**（円の中の名前の無い四角形の案は採らない）。interface の円周にメソッドの型を書く形もこの問いに含まれていて、提案どおり。
- 実装した形（`specification/spatial-grammar.md` の「クラスと interface の円」）:
  - クラス = いちばん外側の円の直下の、中心に `CLASS 名前` を書いた円。円周の区切りが欄（᛭ から時計回り、作るときの引数の順）。メソッドはその中の円で、中心に `FUNC 名前(...) [型]`、本体は関数の円の規則。
  - interface = いちばん外側の円の直下の、中心に `INTERFACE 名前` を書いた円。区切りごとに署名 1 つ。子の円は誤り。
  - 種別は中心の最初の予約語（パックの綴り）で決める。

## 変更

- `internal/syntax/scope.go`（新）: `Scope` を parser.go から移し、プログラム全体のクラスと interface（`DeclareObjects`）と「宣言済み」の集合を持たせた。魔法陣は円・四角形・区切りを 1 つずつ解析するので、線形の構文解析器が最初にプログラム全体のクラスに番号を振る（`findClasses`）のと同じことを、下ろす前に、いちばん外側の円の直下の円の中心を読み順に見て行う。これで、クラスの円より前の文（`VAR h Node`）も、後に描いた interface を名指すクラスも読め、`ast.Table` の番号は線形と同じになる。2 つ目の同じ名前は、線形と同じ文面「CLASS N is already declared」になる。`Trial` は誤りの場所を探す試しの解析が宣言を残さないための写し。
- `internal/spatial/class.go`（新）: `declareObjects`・`object`（クラスと interface を 1 つの関数で下ろす）・`parseDecl`（ラベルと区切りを線形の `CLASS N { 欄᛬ 欄 }` に直して解析し、失敗したら、ひとつだけで解析できない区切りを名指す）。四角形の `record` も `parseDecl` を使うようにした（重複を減らし、WASM を小さくするため。四角形の誤りの文面は変わらない）。
- `internal/spatial/lower.go`: 中心の語で関数・クラス・interface に振り分ける。関数の円の署名と本体を `signature`・`body` に分け、メソッドにも使う。円周の線形の `CLASS`・`INTERFACE` は「円で描いて」と案内する（`STRUCT` と同じ）。
- `internal/spatial/tree.go`: `FromProgramIn` がクラスを `{label: "CLASS 名前", items: [欄…, メソッドの円…]}`、interface を `{label: "INTERFACE 名前", items: [署名…]}` にする。
- `internal/spatial/rect.go`: `source` は欄の検査と並びだけを返す（連結は `parseDecl`）。
- `web/editor/chosen.mjs`: 選んだ円の説明を「（関数 …）」から「（…）」に（クラスの円も中心の文字を持つため）。
- 検査の除外を外した: `scripts/check-circle-invariance.mjs`（例 bst・shapes とページの例 classes も変換の不変性を試す）、`scripts/check-editor.mjs`・`check-editor-file.mjs`（ページの例 classes も編集・保存の往復）。`scripts/check-wasm.mjs` にクラスと interface の往復を 1 つ足した。
- `.ristc` の golden: `scripts/make-circlefile-golden.mjs` に `classes`（latin）と `classes-younger` を足し、`internal/circlefile/testdata/ok/classes*.rist(c)` を作った（既存の golden はバイト単位で同じ）。ファイルの形は変えていない（クラスの円は `label` を持つふつうの円）。
- 認識の評価（`internal/recogeval`）: データからクラスを外すのをやめ、配置の golden（`layout-golden.json`）に examples/bst.rist・shapes.rist の木と、`node scripts/check-recog-layout.mjs --write` で出した図を足した（既存の項目は同じ）。関門 `Gate` は円を揺らすので、クラスの円のための変更は要らなかった。
- 仕様: `specification/spatial-grammar.md` に節を足し、`language-spec.md` の「魔法陣ではまだ書けない」を直した。`examples/README.md`、TODO。

## 試験

- `internal/spatial/class_test.go`: クラス・メソッド・interface（どちらが先でも）の木と往復、全パック（latin・younger）での往復とラベルの綴り、拡大縮小・回転・平行移動での不変性と鏡像で意味が変わること。
- `internal/spatial/class_error_test.go`: 手で描いた図の往復（クラスの円より前の `VAR h N`）と、28 の誤り（メソッドの後の欄、中心に署名のない円・四角形、欄でない区切り・円周の `FUNC`、欄の重複、欄と同名のメソッド、メソッドの重複、メソッドの中の関数の円、ブロックやメソッドの中のクラス・interface の円、同じ名前の 2 つ目、`STRUCT` との衝突、宣言の無い型、interface の中の円・本体つきの署名・署名でない区切り、ラベルの誤り、円周の線形の `CLASS`・`INTERFACE`、見出しの直後のクラスの円）。空のクラスと interface。
- `internal/spatial/record_names_test.go`: マージで入った `TestTreeRecordNames` を、書き直した class_test.go から移した（中身は同じ）。
- `internal/interp/circle_equiv_test.go`: クラスを含む例（bst・shapes・segtree_monoid・segtree_rmq_class・unionfind_class）を外すのをやめ、`objects`（宣言より前の使用、互いを名指す interface とクラス、ブロックを持つメソッド、`STRUCT` を持つクラス、`Map[Int]Node` の欄）を足した。線形と魔法陣が同じ命令・同じ定数・同じ関数表に下がり、命令の位置が図の ID であること。同じ関数を使うステップ実行の試験（`ristadebug`）でも、魔法陣と線形が同じ歩みになる（`objects` の最初の版は実行時に `NIL` に当たり、この試験で見つけて直した）。

## WASM の大きさ（D0024-12 の答え「段ごとに測る」に従って報告する。未決定の問いではない）

| ビルド | 前（HEAD 0447f5f） | 後 | 増分 |
|---|---|---|---|
| `dist/rista.wasm`（TinyGo、`-opt z -no-debug`） | 588,923 | 600,932 | +12,009 |

- 最初の版は +16,039 だった。クラスと interface を 1 つの関数にまとめ、ラベルと区切りの `{}᛬` の前もっての検査を外し（解析の誤りと名指しで足りる）、四角形と名指しの処理を共有して +12,009 にした。内訳の目安（部分ごとに入れ替えて測った）: 木 約 +3.7 KB、`DeclareObjects` 約 +1 KB、誤りの名指し 約 +2 KB、残りが下ろす処理。区切りの検査はレビュー対応で戻した（下の「レビュー対応」、+1,829）。
- 標準 Go 版 `dist-go/rista.wasm` は 3,512,194 バイト（前は測っていない）。

## 確かめたこと

- `gofmt -l cmd internal`: 出力なし。`go vet ./...`: 通った。`go test ./...`: 全パッケージ通った（recogeval は約 45 秒。クラスの例が入って長くなった）。
- `go test -tags ristadebug ./internal/interp/`: 通った。
- `node scripts/check-wasm.mjs`、`check-circle-invariance.mjs dist dist-go`（94 本、変換 7,520 回）、`check-editor.mjs`、`check-editor-file.mjs`（golden 10）、`check-editor-rects.mjs`、`check-editor-screen.mjs`: 通った。
- `sh scripts/check-cpp.sh`: 終了コード 0（ゴールデン 121・例 32・魔法陣のファイル 9。classes の 2 つが増えた）。
- `sh tools/check.sh`: 終了コード 0（2026-12-14T19:51Z に終了を確認、`date -u`）。ブラウザの E2E（check-debug-browser を含む）も Chromium 158 で `dist`・`dist-go` の両方が通った。既知の不安定な失敗は起きなかった。

## 選ばなかった案

- クラスの円の欄とメソッドの署名をまとめて 1 つの線形の文にして解析する: 構文解析器が欄とメソッドの名前の重複を調べてくれるが、メソッドの位置がクラスの円になり、型の誤りやステップ実行の位置がメソッドの円を指さなくなる。メソッドは中心の署名をその円の ID で解析し、重複は下ろす側で調べる（文面は線形と同じ）。
- 欄とメソッドを読み順で混ぜてよいことにする: 線形表記が「欄が先」なので、同じ規則にして誤りにした（推測しない）。

## 未確認・残り（オーナーに聞くこと）

- ADR 0024 の欠点にある「紙で試してから決まりにする」（クラスの円周の欄と文の見分けやすさ、メソッドの子の円とブロックの取り違え）は、紙での実験をしていない。今の形は D0024-12 の答えどおりだが、細部は試案のまま。
- `STRUCT` のメソッドの図の形（D0024-10。段階 3 は任意で、まだ実装していない）は決まっていない。
- 「欄はメソッドより前」を図でも求めるか（線形に合わせて誤りにした。円の上では順序をゆるめてもよいか）は、オーナーの確認を受けていない実装上の選択。
- 認識（手書きの円の中心の `CLASS`・`INTERFACE` を読む）とエディタの雛形（クラスの円を足すボタン）は無い。
- ADR 0024 は PR #64（`claude/classes-adr`）にあって、このブランチには無いので、ADR の本文（段階 5 の「実装した」）は更新していない。ADR を merge するときに書き足す。
- Vault: この環境では使えないので、参照も更新もしていない。

## 次に最初に見るもの

- `internal/spatial/class.go` と `specification/spatial-grammar.md` の「クラスと interface の円」。

## レビュー対応（2026-12-14、042447d..d0219cd のレビュー）

- 日時: 19:58〜20:10 UTC 頃（`date -u`）。Vault はこの環境で使えないので、参照も更新もしていない。
- **指摘 1（採用）: 1 つの区切りに 2 つ以上の欄・署名、円周の本体つきメソッドが通っていた。** `object` は区切りを `᛬` でつないで解析するだけで、区切りの中の `{` `}` `᛬` を調べていなかった（WASM を減らすために外した前もっての検査）。先に誤りの試験を足して落ちることを確かめた（`class_error_test.go`: 円周の本体つきメソッド、欄とメソッドを 1 つの区切りに、欄 2 つを 1 つの区切りに、`᛬` で終わる欄、空白だけ・空の欄、interface の署名 2 つ・空白だけの区切り）。直し: `object` で区切りごとに、文字が無いか `{}᛬` と改行を含めば、その区切りを名指して断る（四角形の `source` と同じ規則）。こうすれば区切りは欄か署名を高々 1 つしか持てないので、数の検査は足していない。
- **指摘 2（採用、指摘 1 の直しで解決）:** 空白だけ・空・`v Int᛬` の区切りは、つないだ文の桁（`cls:1:14` など）ではなく区切りの ID で名指す。上の試験で固定した。
- **指摘 3（採用）:** クラスの円の中の `CLASS K`・`INTERFACE K` の円は「いちばん外側の円の直下に」の文面で断る（中心の語を見て `object` の深さの誤りを返す）。試験を 2 つ足した。
- **指摘 4（採用、文書）:** WASM の増分は D0024-12「段ごとに測る」に従った報告で、未決定の問いではない。「未確認・残り」から外し、WASM の節の見出しをそう直した。
- 仕様: `specification/spatial-grammar.md` の「誤りにする所」に、1 つの区切りに 2 つ以上・本体つきのメソッド（`{` `}` `᛬`・改行・空の区切り）と、クラスの円の中のクラス・interface の円を足した。ADR 0024 の「区切りごとに 1 つ」に沿う直しで、新しく決めた仕様ではない。
- 誤りの試験は 28 から 39 になった。
- WASM: `dist/rista.wasm` 600,932 → 602,761（+1,829。段 5 全体で +13,838）、`dist-go/rista.wasm` 3,512,194 → 3,514,204（+2,010）。指摘の「数バイト」より大きい。数の検査の案とは比べていない。
- 確かめたこと: `go test ./internal/spatial`（新しい試験を含む）通った。`sh tools/check.sh > cc5-check2.log` は終了コード 1: `scripts/check-debug-browser.mjs dist-go` の「paused deep in the recursion: NaN」（既知の不安定な失敗、PR #73 で直す）。1 回だけやり直した `cc5-check3.log` も同じ所で終了コード 1。そこより前の段（gofmt・vet・go test・race・TinyGo の試験・build・check-wasm・不変性 94 本・エディタの検査・dist のブラウザ E2E・dist-go のページの E2E）はどちらも通った。止まった後の段は手で走らせた: `node scripts/check-debug-browser.mjs dist-go`（単独では通った）、`node scripts/check-editor-browser.mjs dist-go`、check.sh の 120 行目から最後まで（終了コード 0）。つまり `tools/check.sh` 全体を 1 回で通したことは、この直しの後には無い。
- 次に最初に見るもの: `internal/spatial/class.go` の `object` と `class_error_test.go`。
