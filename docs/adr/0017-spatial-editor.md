# ADR 0017 — 空間エディタと魔法陣ファイル（Phase 3）

- 状態: 提案（2026-12-08。日時は作業環境から取得したもので、計測した時刻ではない）。**オーナーの確認待ち**。段階 1（試験と幾何の土台。オーナーの判断が要らず、WASM は 0 バイト）を実装した（2026-12-08、下の「段階 1 で実装したこと」）。段階 5 のうち DOM なしの編集の核（`ops.mjs`・`history.mjs`。ファイルの形に頼らない部分）を試案として実装した（2026-12-09、下の「段階 5（一部）で実装したこと」、WASM は 0 バイト）。段階 6 のうち、入れ物に頼らない画面（`view.mjs`。読み込みは JSON 欄から、保存の代わりに JSON 欄へ書き出す）を試案として実装した（2026-12-09、下の「段階 6（一部）で実装したこと」、WASM は 0 バイト）。保存・読み込み（`file.mjs`）は、オーナーの Q1・Q2・Q14 の答え（2026-12-10、下の「オーナーの答え」）に合わせて試案として実装した（下の「保存と読み込み（`file.mjs`）の試案」）。段階 3（`internal/circlefile`、Go、ホストのみ）と段階 4（CLI）を実装した（2026-12-10、下の「段階 3 で実装したこと」「段階 4 で実装したこと」）。段階 2 は未着手。下の「段階」の順に、1段ずつ別の PR にする。
  - オーナーが決めていること: Phase 3 は「空間エディタ」。範囲は円・包含・読み順、構造化データ、編集・undo、整形、ルーン入力、C++ プレビュー。終了条件は「小さな術式を描いて実行できる、回転/拡大縮小・再保存で意味が保たれる」（[roadmap.md](../roadmap.md)）。平行移動・一様拡大縮小・全体回転で同じプログラムになり、鏡映では別の意味になる。許容値（半径の ±15%、3°）は試作の値で、紙での実験を経て見直す（[spatial-grammar.md](../../specification/spatial-grammar.md)）。`.rist` の保存形式は未決定（[language-spec.md](../../specification/language-spec.md)）。
  - この ADR が提案すること: 魔法陣を保存するファイルの形と有効性の決まり、編集の操作と undo、Go と JS の責務の分け方、試験、実装の段階。
  - オーナーの答え（2026-12-10）: Q1 は提案どおり（入れ物は JSON、拡張子 `.ristc`）。Q2 は提案どおり（ファイルに `pack` を必須にし、`auto` は断る。CLI の `-pack` やページの選択がファイルと違えば誤りにする。上書きしない）。Q14 は「よい」（紙の実験の前に、形式を試案として段階 3・4 を取り込んでよい）。
  - オーナーの答え（2026-12-11）: Q7 は提案どおり（図を編集したら図が正本。「コードから描く」は undo できる明示の操作）。決定 1 はこの答えで決まった。
  - この ADR は決めないこと: 許容値の最終値、ルーン入力の決まり、ページでの C++ プレビュー。下に「オーナーに決めてほしいこと」として挙げる。
- 関連: [ADR 0003](0003-tinygo-wasm-distribution.md)（TinyGo の WASM。`encoding/json` を WASM に入れない）、[ADR 0016](0016-language-packs.md)（言語パック。Q1 パックの示し方、Q11 WASM の大きさ）、[spatial-grammar.md](../../specification/spatial-grammar.md)

## 背景

Phase 1・2 で、円を JS のオブジェクトとして WASM に渡し、線形のプログラムに下ろして実行できるようになった。ページは線形のコードから円を描く（`tree` → `layout()`）。円を手で描く・動かす・保存する手段はまだない。

### 今のコードの形（読み取った事実、HEAD 391e090）

- `diagramFromJS`（`cmd/rista-wasm/circle.go:17-47`）は最上位の `circles` しか読まない。ファイルに鍵を足しても WASM は 0 バイト。
- `spatial` はすでに `maxCircles=1000` を持つ（`internal/spatial/diagram.go:16-21`）。WASM 側（`cmd/rista-wasm/circle.go:31,49`）に同じ上限の写しがある。
- 誤りの型 `spatial.Error{ID, Circle, Msg}`（`internal/spatial/circle.go:53-57`）。`Pos.Unit = seg.ID` なので、誤りの文の先頭（`segment <id>:`・`circle <id>:`・`<segId>:line:col`）から図の要素を引ける。
- `tools/check.sh:46-50`（HEAD 391e090 の行番号。段階 1 の変更で 3 行下がる）は「ページは C++ を作らない」方針で、`dist/rista.wasm` に cppgen の補助の文字列がないことを確かめる。
- `scripts/build-wasm.sh:47` は平らなファイルの並びを `cp` する。下位ディレクトリは `mkdir` と別のコピーが要る。
- `web/layout.mjs:11` は座標を 0.01 に丸める。ID は `c1-k` の形（`layout.mjs:49,59`）。
- `web/app.mjs` は 220 行、`scripts/check-wasm.mjs` は 292 行で、300 行の目安に近い。
- 試験の例は再帰しない glob `examples/*.rist`（`cmd/rista/main_test.go:91`、`packs_test.go`）。
- `᛭` は今の字句では `Illegal`。`isBidiControl`（`strlit.go:68`）、`maxSource`（`cmd/rista/main.go:29`）がある。
- 計測: `encoding/json` を WASM に入れると +870,640 バイト。`ristaLowerCircle` の試作は +3,487 バイト。C++ 生成を主の WASM に入れると +192,522 バイト、別の WASM にすると 451,596 バイト（圧縮前）。

## 決定（提案）

### 1. 幾何が正本。導いたものは保存しない

- ファイルに持つのは円・区切り・᛭ の座標と文だけ。親子、読み順、線形のテキストは保存せず、毎回幾何から導く。
- 保存した要素の順序はそのまま残す。読み順で並べ替えないので、下ろせない下書きでも正準形が決まる。
- 一度手で編集した図は、図が正本。「コードから描く」は明示の操作で、undo できる配置のやり直しとする（Q7）。

### 2. ファイルの有効性とプログラムの有効性を分ける

- ファイルとして正しければ、下ろせない下書き（円が接する、3°未満の隙間）でも保存・読み込みできる（Q6）。
- 有効性の決まり（すべて誤りの文を固定し、試験で確かめる）:
  - `format` は `"rista-circle"`。
  - `version` は整数 0。より新しい値は「新しい Rista で書かれたファイル」として断る。
  - `pack` は必須で、知っているパックの ID。`auto` は断る（ADR 0016 Q1 を魔法陣のファイルについてだけ答える案。Q2）。
  - 数値は有限で |v| < 1e7。
  - 文は C0/C1 制御文字、双方向制御文字、U+2028/U+2029、BOM を断る（`isBidiControl` を使う）。
  - 上限: 円 1000、区切り 1000、入れ子の深さ 50。
  - ID は円が1つでも必須。
  - 知らない鍵は断る（Q4）。
- version 0 は「試験的、互換の約束なし」を意味する。version は許容値（15%、3°、見出しの次は子）の決まりも含む（Q3）。

### 3. 意味を変える丸めをしない

- 座標は作るときに 0.01 に揃える。
- 保存のときに 0.01 へ量子化して、下ろしたプログラムか誤りの種類が変わるなら、その要素を名指しして保存を断る（`Quantize`）。境界ぎわの要素が黙って 15%・3° を越えないようにする。

### 4. ファイルの入れ物（Q1。**オーナーが提案どおりと答えた**、2026-12-10）

- 決定: v0 は JSON の入れ物。読み込みはページの `JSON.parse` と今の `diagramFromJS` で、WASM は 0 バイト。Go は `encoding/json` をホストの CLI だけで使う。
- 拡張子は `.ristc`。`.rist` に `᛭rista` の印を置く案は、`*.rist` を集める道具（将来の再帰 glob、エディタ）が線形のファイルとして読むおそれがある。
- 差分が読みにくいことが問題になったら、行ごとの記録の形（選択肢 D）に移る。

### 5. WASM は 0 バイト（オーナーが大きさの目安を決めるまで）

- 段階 1〜6 は WASM を変えない。各 PR が TinyGo 版・標準 Go 版の大きさを報告する（期待する増分 0）。
- `internal/circlefile` が WASM に入らないことを `tools/check.sh` で確かめる: `GOOS=js GOARCH=wasm go list -deps ./cmd/rista-wasm | grep -q internal/circlefile && fail`。
- 実行中の検証は `runCircle(file, "")` を使う。入力を読むプログラムでは入力の誤りが出るので、ページは描画の誤りと入力の誤りを分けて出す。混同や遅さが問題になったら `ristaLowerCircle`（+3,487 バイト）を足す（段階 7a）。

### 6. Go の型と関数（`internal/circlefile`、ホストのみ）

```go
type File struct { Version int; Pack string; Diagram spatial.Diagram }
func Decode(r io.Reader) (File, error)   // encoding/json、DisallowUnknownFields、1 MiB まで
func Encode(w io.Writer, f File) error   // 正準形: 鍵の順は固定、LF、末尾の改行、
                                         // 保存した順序を保つ、数値は n/100 の最短形
func Quantize(f File, pk *lexicon.Pack) (File, error)
```

### 7. JS の編集の核（DOM なし）

- `web/geometry.mjs`（約 120 行、純粋な関数）: `TOLERANCE = 0.15`・`MIN_GAP_DEG = 3`、`relation(a, b)`（`contains`・`inside`・`apart`・`ambiguous`）、`parents(circles)`（最小の包含円）、`clockwiseDeg`、`transform`。
- `web/editor/file.mjs`: `parseCircleFile`・`serializeCircleFile`。ふつうの数値の範囲では Go のゴールデンと1バイトも違わない。実装をまたぐ約束は意味の一致で、バイトの一致は約束しない。
- `web/editor/ops.mjs`（300 行を越えたら挿入と移動に分ける）:
  - 幾何の操作: `addSegment`・`addChild`・`moveSegment`・`moveStart`・`moveCircle`（部分木ごと）・`resizeCircle`・`setText`・`setLabel`・`remove`（部分木ごと）・`rotateAll`・`scaleAll`。
  - 構造の操作: `insertHeader`（見出しと空の子を一度に）・`insertElse`・`moveStep`。
  - 新しい配置は 1.5 × 3° の余白と半径 1.08 倍を取り、0.01 に揃える。ID は変えない。新しい ID は今の `c<n>`・`c<n>-<k>` の形で、最大 + 1。
  - `rotateAll`・`scaleAll` は、導いた構造が変わるなら断る（JS 側の意味の保護）。
- `web/editor/history.mjs`: `History{commit(next, {label, coalesce}), undo, redo, canUndo, canRedo}`、上限 200。ドラッグは pointerup で1回だけ記録し、文の入力は区切りごとにまとめる。

## 段階（1段ずつ別の PR）

### 段階 1 — 試験と幾何の土台（オーナーの判断なし、WASM 0 バイト、約 300 行）

- `internal/spatial/transform_test.go`（新規）: `transform`・`transformDiagram` をここへ移し、`Label` も写す。`TestFunctionCircleInvariance`（関数の円 2つと IF/ELSE）。表: 倍率 {1e-3, 0.013, 7.5, 1e3} × 回転 0〜2π を 37° 刻み × 平行移動 ±1e5。`FormatIn` の文が同じであること。鏡映では変わるか断られること。
- `internal/spatial/testdata/relation-cases.json` と `TestRelationCases`: `d + rB·1.15 = rA·0.85 ± 1e-9`、`(rA+rB)·1.15 ± 1e-9`、隙間 2.99° と 3.01°。
- `web/geometry.mjs`。`web/circle.mjs` の `parentOf` を `geometry.parents` にし、33-34 行の古い FUNC の注釈を直す。
- `scripts/check-circle-invariance.mjs`（新規。`check-wasm.mjs` が 292 行のため）: 各例と `latin`・`younger-draft` で、`dist`・`dist-go` の両方について `tree` → `layout()` → 変換の表 → `runCircle`。出力・誤り・`linear` が直接の実行と同じ。`relation` が上の JSON と同じ答えを出す。
- `build-wasm.sh` のコピーに `geometry.mjs`、`tools/check.sh` に新しい検査を足す。
- 試験: 上のもの、`gofmt`・`go vet`・`go test -race`・両方の WASM のビルドと大きさ。

#### 段階 1 で実装したこと（2026-12-08、[作業報告](../work-logs/2026-12-08-spatial-editor.md)）

- `internal/spatial/transform_test.go`: `transform`・`transformDiagram` を移し、`ID`・`Label` も写すようにした。前の補助は `Label` を落としたので、関数の円は変換のあと「ふつうのブロック」として下り、関数の円の不変性は試されていなかった（補助を前に戻すと `TestFunctionCircleInvariance` が落ちることを確かめた）。関数の円 2つと IF/ELSE IF/ELSE・FOR を持つ図を、倍率 4 × 回転 10（0〜333°、37° 刻み）× 平行移動 2 の 80 通りで、パック 2つで確かめる。`nested()` も同じ表で確かめる。鏡映（3本の軸）は別のプログラムになるか誤りになる。
- `internal/spatial/testdata/relation-cases.json` と `relation_test.go` の `TestRelationCases`: 包含と分離の境界の ±1e-9（原点と (1e5, −1e5) の近く、斜めの向き）、᛭ と隣の文の 2.99°・3.01°、最小の包含円を親にすること、隙間の例ではどの文が近すぎるか（JS は添字、Go は誤りの segment ID）、接する円を JS は入れ子にせず Go は「touches or crosses」で断ること（`goError` の欄）。27 件。JS の検査は `clockwiseDeg` の絶対値（90°・180°・270°）も確かめる。
- `web/geometry.mjs`（91 行、DOM なし）: `TOLERANCE`・`MIN_GAP_DEG`・`relation`・`parents`・`clockwiseDeg`・`transform` と、読み順の隙間の検査 `ambiguousAt`（JSON の隙間の例を JS で確かめるために足した）。`parents` は ID ではなく円のオブジェクトを鍵にした Map を返す（JSON の欄では ID が欠けたり重なったりするため）。`transform` は倍率が正でないと断り、鏡映はしない。丸めない。
- `web/circle.mjs` の親の探し方を `geometry.parents` にし、許容値つきで Go と同じ包含にした（前は `d + r < R`）。FUNC を円周の見出しとしていた古い注釈を直した。`web/layout.mjs` の `TOLERANCE` も `geometry.mjs` から読む。
- `scripts/check-circle-invariance.mjs`（新規）: `dist`・`dist-go` で、ページの例 13・`examples/*.rist` 6・実行時に誤りになるプログラム 1 を `latin`・`younger-draft` で `tree` → `layout()` → 80 通りの変換 → `runCircle`。各版 3,200 回の実行で、出力・誤り・`linear` が変換前と同じ、変換前はコードの直接の実行と同じ出力、`linear` は整形したコードと同じ、鏡映は意味が変わる。2つの版の結果も一致する。`relation-cases.json` を `geometry.mjs` で確かめる。
- `scripts/build-wasm.sh` のコピーに `geometry.mjs`、`tools/check.sh` に `node --check` と新しい検査を足した。
- 計測: `dist/rista.wasm` 432,851 バイト（変わらない）、`dist-go/rista.wasm` は `GOFLAGS="-buildvcs=false -trimpath"` で HEAD と比べると両方 3,057,334 バイトで `cmp` も一致（0 バイト）。`build-wasm.sh` の既定のビルドはパスと VCS の刻印を埋めるので、生の値（例: 3,070,828）は置き場所と作業ツリーの状態で変わる。不変性の試験で見つかった誤りは 0。

### 段階 2 — この ADR の合意（文書のみ）

- 下の「選択肢」と、オーナーの判断を反映して書き直す。
- `language-spec.md:18`（未決定の一覧）から、この ADR を指す（`spatial-grammar.md:29` からの参照は段階 1 で済み）。

### 段階 3 — `internal/circlefile`（Go、ホストのみ。CLI・WASM は変えない）

- `file.go`（約 200 行）: 決定 2・3・6。`tools/check.sh` の依存の検査。
- 試験:
  - ゴールデン `testdata/ok/*.ristc` と `*.linear`: 読む → 下ろす → `FormatIn` が一致。
  - `Encode(Decode(x)) == x`。
  - 誤りの例ごとに、誤りの文が完全に一致。
  - `FuzzDecode`: panic しない。読めたものは往復する。
  - `FuzzRoundTrip`: `FromProgramIn` → 試験用の配置 → 変換 → `Quantize` → `Encode` → `Decode` → 下ろす で同じプログラム。
  - 境界から 0.004 の位置に作った例を `Quantize` が断る。

#### 段階 3 で実装したこと（2026-12-10、[作業報告](../work-logs/2026-12-10-circlefile-go.md)、試案）

- `internal/circlefile`: `Decode`・`Encode`・`Quantize`。決まりはページの `web/editor/file.mjs` と同じ（鍵の厳格な検査、`format`・`version` 0・`pack` 必須で `auto` は断る、文の制御文字・双方向文字、1 MiB、UTF-8）。`Encode` はページと同じバイトを書く（`JSON.stringify` の 2 字下げ、`Math.round` の丸め、-0 は 0）。`encoding/json` はホストだけで使い、`tools/check.sh` がページの WASM に `internal/circlefile` と `encoding/json` が入っていないことを確かめる。
- `spatial.Structure`（`internal/spatial/structure.go`）: 幾何が明らかな図の親と読み順を返す。下ろせない下書き（円がない、外側の円が 2 つ以上、空の円、読めない文）は受け入れ、曖昧な幾何（接する・交わる円、3° 未満の隙間、中心に近すぎる子）は断る。ページの `structure.mjs` の Go 側。主の WASM は 441,347 バイトのまま（WASM からは呼ばれない）。
- 計画からの違い: `Quantize(f File)` はパックを取らない。文を変えないので、形（親と読み順）が同じなら同じプログラムになり、下ろして比べる必要がない。ページと同じく、曖昧な図は保存も読み込みも断る（Q6 の答えで見直す）。読み手のパックとの食い違い（Q2）は段階 4 の CLI で断る。
- 試験: ゴールデン `testdata/ok/*.ristc` はページの書き手が作ったもの（`scripts/make-circlefile-golden.mjs`。例 5 本と、回転・縮小したもの、younger-draft のもの）。Go は読んで元の線形コードと同じプログラムになり、同じバイトを書く。`scripts/check-editor-file.mjs` もページで同じことを確かめる。回転・拡大縮小・平行移動して保存し開いても同じプログラム。誤りの文の完全一致、下書きの往復、丸めの境界（断るものと保存するものの両方がある）、`FuzzDecode`（開けたものは保存でき、保存し直すと同じバイト）。

### 段階 4 — CLI

- `cmd/rista/circle.go`（約 80 行）: `run`・`check`・`cpp` は拡張子で魔法陣の読み手を選ぶ。`rista fmt x.ristc` は正準形を書き、`fmt -linear` は導いた線形のテキストを出す。
- `-pack` がファイルのパックと違うとき、魔法陣のファイルに `-to` を付けたときは終了コード 2。
- `circle_test.go`。`check-cpp.sh` で魔法陣のゴールデンを1つコンパイルする。`README.md:41` を更新する。

#### 段階 4 で実装したこと（2026-12-10、[作業報告](../work-logs/2026-12-10-circlefile-cli.md)、試案）

- `cmd/rista/circle.go`: ファイル名が `.ristc` で終わると魔法陣のファイルとして読む。`run`・`check`・`cpp` は図を下ろして線形と同じ道で実行・検査・C++ 生成をする。`fmt` は正準形を書き、`fmt -linear` は図が読める線形のプログラムを出す。パックはファイルのものを使い、`-pack` がファイルと違えば終了コード 2（Q2 の答え）。`-to` を `.ristc` に付けたときと、`-linear` を `.ristc` の `fmt` 以外に付けたときも終了コード 2。開けないファイル・下ろせない図は終了コード 1。誤りの文は `FILE: ` のあとに区切りの ID（`s1:1:6: …`）か円の ID を出す。
- 試験: `cmd/rista/circle_test.go`（ゴールデン 6 件の `run`・`check`・`cpp`・`fmt`・`fmt -linear` が線形と同じ、断る場合の終了コードと文）。`scripts/check-cpp.sh` は、標準入力の要らないゴールデン 5 件の C++ をコンパイルして、`rista run` と同じ出力になることを確かめる。`README.md` の CLI の節を更新した。
- 計画からの違い: 標準入力（`-`）は線形として読む（拡張子がないため）。

### 段階 5 — DOM なしの編集の核（JS、WASM 0 バイト）

- 決定 7 の `web/editor/file.mjs`・`ops.mjs`・`history.mjs`。
- `scripts/check-editor.mjs`: すべての操作（断る場合も）。各操作とその逆、すべての undo でファイルが1バイトも違わず戻る。mulberry32 による性質試験（30 操作 × 500 列）。Go のゴールデンとのファイルの一致。
- `build-wasm.sh` で `web/editor/` を `mkdir` してディレクトリごと写す。

#### 段階 5（一部）で実装したこと（2026-12-09、[作業報告](../work-logs/2026-12-09-editor-core.md)、試案）

ファイルの入れ物（Q1）に頼らない部分だけを、ページの今の魔法陣のデータ（`{circles: [...]}`、`layout.mjs` の形）の上に作った。`file.mjs`（保存の形）は Q1・Q14 の答えまで作らない。WASM・ページの画面は変えていない（主の TinyGo の WASM は 441,347 バイトのまま）。

- `web/editor/structure.mjs`（106 行）: 幾何から導いた構造（各円の親と、各円の項目の読み順）。`internal/spatial` と同じ規則で、円が接する・交わる、区切りが円周にない、子が親の中心に近すぎる、項目どうしや ᛭ と 3° 未満、半径が正でない、᛭ が円周にない、座標が有限でないか |v| ≥ 1e7、ID の形と重なり（円と区切りは同じ名前の空間）、円 1000・区切り 1000 を越える、を `EditError` で断る（後の 6 つは独立のレビューで足した）。`sameStructure`。プログラムとして下ろせない下書き（円が無い、最上位の円が 2 つ以上、空の円、下ろしの規則に合わない文）は決定 2 に従って断らない。
- `web/editor/ops.mjs`（約 235 行）: `addSegment`・`moveSegment`・`setText`・`removeSegment`・`setLabel`・`addChild`・`addRoot`・`moveCircle`（部分木ごと、親は変えない）・`resizeCircle`（部分木ごと、プログラムは変えない）・`removeCircle`（部分木ごと）・`moveStart`・`rotateAll`・`scaleAll`（プログラムは変えない）。どれも新しい図を返し、入力は変えない。断るときは `EditError` で、図はそのまま。エディタが自分で置くもの（新しい区切り・子・最上位の円）は 1.5 × 3° の余白と半径 1.08 倍の余白を取る（決定 7）。利用者の移動・大きさの変更は規則を満たせばよい。座標は 0.01 に揃え、余白は揃えた後の点で確かめる。ID は変えず、新しい ID は `c<n>`・`<円>-<k>` の最大 + 1（円と区切りのすべての名前を避ける）。文と見出しは、ファイルの決まり（決定 2）と同じ文字を断る（C0・C1 の制御文字、U+2028・2029、双方向の制御文字、BOM）。
- 計画からの違い: `insertHeader`・`insertElse`・`moveStep`（構造の操作）は作っていない。見出しと子の組み立ては、段階 6 の画面で `addSegment` と `addChild` を続けて行う形でも書けるため、画面を作るときに要るか決める。`moveCircle` は親を変える移動を断る（別の円へ入れる操作は、今は消して描き直す）。
- `web/editor/history.mjs`（56 行）: `History{commit(next, {label, coalesce}), undo, redo, canUndo, canRedo}`、上限 200（古いものから捨てる）。同じ `coalesce` の続けての記録は 1 歩にまとめる（ドラッグ・文の入力）。
- 試験 `scripts/check-editor.mjs`（`tools/check.sh` が `dist` で動かす）: ページの例 13 本の図で、プログラムを変えない操作（回転・拡大縮小・円の大きさ・同じ文）の後に WASM の出力・誤り・`linear` が同じこと、座標が 0.01 に揃うこと、区切りを足して消すと元の図に 1 バイトも違わず戻ること、断る場合の誤りの文、円の操作（入る子・入らない子・兄弟への移動・兄弟を飲み込む大きさ・最上位の円）、履歴（まとめ・上限・新しい記録で redo が消える）。入力の図は凍結し、どの操作も入力を変えないことを確かめる。乱数（mulberry32、種 1〜500 × 30 操作、14 種の操作）で、受け入れた操作の後の図を WASM が幾何の誤りなしに読むこと、すべての undo で一歩ずつ前の図に、すべての redo で後の図に 1 バイトも違わず戻ることを確かめる（受け入れ 11,518・断り 3,482、約 26 秒）。変異: 読み順の隙間の検査、または円の接触の検査を外すと落ちる。幾何の誤りは Go の誤りの文の一覧で判定する。独立のレビューの再現 9 件を試験にした（前の `structure.mjs`・`ops.mjs` に戻すと落ちる）。

### 段階 6 — エディタの画面（終了条件を満たす）

- `web/editor/view.mjs`: `renderCircle` の上に重ねる。選ぶ、円周に沿ってドラッグ、᛭ のドラッグ、円の移動・大きさ、横の欄で文を編集。今のルーンのボタンはフォーカスのある欄に入れる。
- `web/editor.mjs`: 「コードから描く」は `tree` → `layout()` で始める。保存は Blob のダウンロード、読み込みはファイル入力。実行は `runCircle(file, stdin, {pack: file.pack})`。ファイルのパックが選択より優先し、そのことを画面で知らせる。ボタン: ⟳/⟲ 15°、×1.25、×0.8。誤りの強調は今の誤りの文の先頭を使う（0 バイト）。
- `index.html`・`style.css`。`app.mjs` を 220 行より大きくしない。
- `check-page-browser.mjs`（Playwright があるときだけ。なければ「skipped」）: 描く、実行、回転、拡大縮小、保存、読み込み直し、同じ出力で再実行。すべて undo・すべて redo。悪意ある文が文字のまま。
- PR で WASM の大きさを報告する（期待する増分 0）。

#### 段階 6（一部）で実装したこと（2026-12-09、[作業報告](../work-logs/2026-12-09-editor-screen.md)、試案）

入れ物（Q1）・パックの印（Q2）に頼らない部分だけを作った。WASM は 0 バイト（主の TinyGo の WASM は 441,347 バイトのまま）。

- `web/editor/view.mjs`: ページの「魔法陣を図のまま編集する（試案）」の欄。図の欄（`#circle-preview`）とは別の SVG に `renderCircle` で描き、`data-id` で選ぶ。コードの魔法陣（`tree` → `layout()`、そのときのパックで実行）か JSON 欄の魔法陣データ（`latin`）を読み込み、読み込みのときに `structure` で確かめる。文と ᛭ は円周に沿ったドラッグ、円は中身ごとのドラッグ。ドラッグ中は押した時点の図に操作をかけ直し、受け入れた最後の位置を見せ、離したときに 1 歩として記録する。書き換え（文・関数の署名。欄の横に ᛫ と ᚛᚜ のボタン）、文・子の円・外側の円を足す（足す位置は円のいちばん広い隙間の真ん中、`place.mjs`）、消す、円の大きさ ×1.1、全体の回転 ±15°・拡大縮小 ×1.1、undo/redo（ボタンと Ctrl+Z・Ctrl+Shift+Z・Ctrl+Y）、← → で文を 5°（続けての押下は 1 歩）、Delete。保存の代わりに「JSON 欄へ書き出す」。
- 断りの量（談話室のレビュー、2026-12-09）: `EditError.detail = {measure: "angle" | "distance", value, limit, bound: "min" | "max"}`。項目どうし・᛭ との角度、区切りと ᛭ の円周からのずれ、子の中心と親の中心の距離に付ける。値は上限から遠い側に 0.01 で丸める。円どうしの関係は 1 つの数にならないので付けない。直し方の文言は画面（`words.mjs`）が作る。
- 計画からの違い: 保存（Blob）・読み込み（ファイル入力）と、ファイルのパックの優先は、Q1・Q2・Q14 の答えまで作らない。ルーンのボタンは、コードの欄のものを共有せず、編集欄の横に ᛫ と ᚛᚜ を置いた（`examples.mjs` の `inputAt`。᛬ は 1 つの文に要らない）。拡大縮小は計画の ×1.25・×0.8 でなく ×1.1（小さい円が余白の規則で断られにくい）。
- 独立のレビューで 7 件を直した（JSON の型の誤りを `EditError` で断る、ボタンを押している間のキーを無視しドラッグ前の図が今の図のときだけ記録する、別のパックの見出しを描く、上限を許される側に丸める ほか。作業報告）。
- 試験: `scripts/check-editor-browser.mjs`（Chromium、`check-browser.sh` から両方のビルドで）、`scripts/check-editor-screen.mjs`（DOM なし）、`check-editor.mjs` の乱数の断りの detail の向き。

#### 保存と読み込み（`file.mjs`）の試案（2026-12-09、[作業報告](../work-logs/2026-12-09-editor-file.md)。Q1・Q2・Q14 の答えを 2026-12-10 に反映）

決定 2・3 の提案どおりに、ページだけで作った（Go の段階 3・4 はまだ）。`parseCircleFile`・`serializeCircleFile`（`format`・`version` 0・`pack` 必須で `auto` は断る・知らない鍵は断る・文の文字・数値・ID・上限・深さ 50・1 MiB、正準形、0.01 に丸めると読みが変わるときは保存を断る）。決定 2 より狭く、幾何が曖昧な図（接する・交わる円、3° 未満の隙間）は保存も読み込みも断る。エディタがそういう図を持たないため。Q6 の答えで見直す。丸めの断りは、読み順が変わる円か、断られた要素を名指しする。画面の「ファイルに保存（試案）」「ファイルを開く（試案）」は、ページで選んでいるパックのファイルだけを開く。違うパックのファイルは、両方のパックを名指しして断る（Q2 の答え。以前の試案はファイルのパックで上書きしていた）。試験は、ページの例 13 本を回転・拡大縮小・円の大きさを変えて保存し、開いて、WASM の出力・誤り・線形表記が同じこと、保存し直すと同じバイトになること（`scripts/check-editor-file.mjs`、ブラウザでも）。

#### 四角形のレコードを保つ（2026-12-11、[作業報告](../work-logs/2026-12-11-circlefile-rects.md)、試案）

オーナーの答え（2026-12-11、「四角形で」）で魔法陣の `STRUCT` を四角形で描くようになったので、version 0（試験的、互換の約束なし）のファイルに、省略できる最上位の鍵 `rects`（試案）を足した。`rects` は `{id, label, corners: [点 × 4、左上の角から画面で時計回り], fields: [区切りと同じ形]}` の配列で、`circles` の後に書く。四角形がなければ鍵ごと書かないので、それまでのファイルとゴールデンは同じバイトのまま（空の配列も読めるが、書くときは省く）。鍵・文・数値の検査は円と同じ厳しさ（`label` も必須）。幾何は `spatial.Structure` とページの `structure.mjs` が、下ろす処理（`tree`）と同じ規則で確かめる: 四角形はそれを囲む円として包含と分離を判定して親の読み順に入り、欄は上から読む。四角形が一番外側にある、四角形の中に円がある、角が長方形でない・反時計回り、欄のアンカーが外、欄の行が近すぎる、ID の重なり（円・四角形・区切り・欄は同じ名前の空間）は断る。見出しや欄のない四角形は下書きとして受け入れる。保存の丸め（決定 3）は角と欄のアンカーにも及び、読みが変わるなら四角形を名指しして断る。エディタの操作は四角形を落とさない: 円を動かす・回す・大きさを変える・消すと、その中の四角形も一緒に動く・消える。四角形と欄そのものの編集はまだなく、`EditError` で断る。認識（`internal/recogeval`）はまだ四角形を扱わない。

### 段階 7 — 任意。それぞれオーナーの判断のあと

- 7a. `ristaLowerCircle(diagram, {pack}) -> {linear} | {linear, error} | {error, at:{circle, id}}`。+3,487 バイト（計測）。
- 7b. アクセシブルな木の表示とキーボード操作。
- 7c. packgen の `alphabet` からのルーンのパレット（WASM 0 バイト）。翻字での入力は後。
- 7d. 遅延読み込みの別 WASM による C++ プレビュー（451,596 バイト）。`check.sh` の方針の変更が要る。
- 7e. 許容値が決まったあと、`Rules` の値と、version を上げるときの意味の一致の検査。

各 PR は AGENTS.md に従い `TODO.md` と作業報告を更新する。

## 選択肢

### ファイルの入れ物

| | A. JSON（提案） | D. 行ごとの記録 | SVG | 線形のコード + 配置の表 |
|---|---|---|---|---|
| 形 | `{format, version, pack, circles: [...]}` | 1行1要素のテキスト（`᛭` で見分ける） | 図形を SVG に書き、`data-*` に文 | `.rist` と、ID → 座標の横の表 |
| WASM | 0 バイト（`JSON.parse` + `diagramFromJS`） | JS と Go に新しいパーサ。+5〜8 KB の見積もり（未計測、`strconv.ParseInt` は今リンクされていないので増えうる） | 0 バイト（DOM で読む） | 0 バイト |
| 長所 | 既存の読み口をそのまま使う。Go はホストの `encoding/json` | 差分が読みやすい。`line:col` の誤り | ブラウザでそのまま見える | 線形のコードが正本のまま |
| 短所 | 差分が読みにくい。Go と JS で2つの実装 | 新しい文法を決めることになる | 任意の SVG を受け入れる範囲が広く、検証が難しい。安全性の検査が重い | 手で置いた配置とコードの編集がずれる。幾何が正本という原則に反する |

### 進め方

| | 最小の縦切り | 形式から | 画面の体験から | 合わせた案（提案） |
|---|---|---|---|---|
| 終了条件 | 描く・実行・回転・再保存まで。ルーン入力は後 | 形式だけでは届かない | もっとも広いが、再保存は最後の段階 | 段階 6 で届く |
| 未決定の仕様 | 拡張子・厳格さを先に選ぶ | version 0、問い多数。ただし文法・精度を固定 | 円が正本、翻字、別 WASM、読み順の正準形を決めてしまう | 判断の要るものは段階 7 と問いへ |
| WASM | 0 バイト（計測） | +5〜8 KB（見積もり） | 別 WASM と +3,487 バイト | 段階 6 まで 0 バイト |
| 既存のコードとの合い方 | `diagramFromJS` などを使う | `᛭` の見分けは妥当、`.rist` 共用は危うい | `check.sh` の方針と食い違う。読み順の正準形は下書きと両立しない | 今の ID の形・誤りの文・コピーの並びに合わせる |

## 欠点

- ファイルの読み書きが Go と JS の2つになる。バイトの一致はふつうの数値の範囲だけで、約束は意味の一致。ゴールデンで縛る。
- JSON は差分が読みにくい。
- 量子化の保護は、境界ぎわの図の保存を断る。`layout.mjs` の余白でどれくらい起きるかは確かめていない。
- `runCircle` による検証は、入力の誤りと描画の誤りを画面の側で分ける必要がある。
- version 0 は互換を約束しないので、試験的なファイルは後で読めなくなりうる。
- ルーン入力・ページの C++ プレビュー・レイアウトを保つ整形は段階 7 以降で、Phase 3 の範囲の一部を後に回す（Q8）。
- 図が正本になると、線形のコードの編集を手で置いた配置へ取り込めない。

## 見直し条件

- オーナーが下の判断をしたとき（この ADR を書き直す）。
- 紙での実験で許容値（15%、3°）や「見出しの次は子」の決まりが変わったとき（version を上げる）。
- 円・区切り以外の図形（三角形・四角形・反復の経路）を入れるとき。
- ADR 0016 の Q1（パックの示し方）・Q11（WASM の大きさ）の答えが変わったとき。
- JSON の差分がレビューの妨げになったとき（選択肢 D へ）。
- `runCircle` による検証が遅い、または誤りの区別が難しいとき（段階 7a）。

## オーナーに決めてほしいこと

1. **答え（2026-12-10）: 提案どおり**。入れ物と拡張子: JSON（WASM 0 バイトのため提案）か行ごとの記録か。拡張子は `.ristc`・`.rist.json`・`᛭rista` の印つきの `.rist` のどれか。
2. **答え（2026-12-10）: 提案どおり**（必須、`auto` は断る、食い違いは誤り）。パックの印: 魔法陣のファイルに `pack` を必須にする（ADR 0016 Q1 をこのファイルについてだけ答える）。`auto` を断るか。CLI の `-pack` やページの選択がファイルと違うとき、誤りにするか（提案）上書きするか。
3. version: 紙の実験までは 0「試験的」、その後 1 か。version は許容値などの決まりも含むか。上げるのは意味が変わらないことを確かめたあとだけか。
4. 知らない鍵と将来の図形: 厳格に断る（提案）か、`x-*` の鍵を残すか。
5. 座標: 0.01 の精度と |v| < 1e7 でよいか。量子化で意味が変わるときに保存を断ってよいか。
6. 下書き: 下ろせない下書きを保存してよいか（提案は「よい」）。曖昧な図形（接する・交わる円、3°未満の隙間）は、エディタで置いた時点で断るか。
7. 編集後の正本: 図を編集したら図が正本で、「コードから描く」は明示の undo できる配置のやり直しか。コードの編集を手の配置に取り込む必要があるか。
8. 終了条件の範囲: 段階 6 で Phase 3 を終えてよいか（ルーンのキーボード、ページの C++、レイアウトを保つ整形は後）。「整形」は正準形での再保存だけか。
9. WASM の大きさ（ADR 0016 Q11）: CI の目安を決めるか。`ristaLowerCircle`（+3,487 バイト）を認めるか。
10. C++ プレビュー: 遅延読み込みの別 WASM（`check.sh` の方針を変える）、主の WASM（+192,522 バイト、今の検査に落ちる）、CLI だけ、先に cppgen を小さくする、のどれか。
11. 区切りの文: 入力のまま保存するか NFC に正規化するか。制御文字・双方向制御文字を断るか（提案）。
12. JSON の欄: `latin` のままにするか（ADR 0016 の段階 3）、選んだパックに従うか。
13. ルーン入力（段階 7c）: 翻字の二重字、パックにない文字の歴史的な代用、᚛…᚜ の文字列の中での動き、ルーンのフォントを同梱するか。
14. **答え（2026-12-10）: よい**。判断の前の取り込み: 紙の実験が終わる前に、形式を「試案」として段階 3・4 を取り込んでよいか。
15. 試案のパックの ID: 保存するファイルに試案のパック ID を書いてよいか。名前が変わったら別名の表で扱うか。
16. ローカル保存: localStorage への自動保存と、履歴の上限 200 でよいか。

## 確かめていないこと

- 形式から始める案の +5〜8 KB の見積もり。
- 量子化の保護が `layout.mjs` の余白でどれくらい起きるか。
- ブラウザでの動き（段階 6 の画面は Chromium だけで確かめた。Firefox・Safari・タッチは未確認）。
- Private Vault は参照していない。
