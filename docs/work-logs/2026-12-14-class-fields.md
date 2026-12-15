# 2026-12-14 欄だけの `CLASS` と `NIL`（ADR 0024 の段階 1）

- 実測日時: 2026-12-14T07:44Z〜08:16Z ごろ（`date -u`。開始 07:44:01、終わり 08:15:40）
- ブランチ: `claude/class-fields`（origin/main の上）。ADR 0024 は `claude/classes-adr` にあり、このブランチにはないので ADR への追記はしていない

## 目的

ADR 0024（オーナーの答え「おすすめで」で採用、2026-12-14。D0024-13・D0024-16 は未決定）の段階 1「欄だけの CLASS」と、段階 1a のうち予約語を実装する。メソッド・`SELF` は段階 2。

## 変えたこと

- 言語: `CLASS 名前 { 欄 型᛬ ... }`（一番外側だけ、宣言より前から名前を使える）、`NIL`、`名前(値᛫ ...)`、`o.f`・`o.f = v`（クラスの型の式なら何でも左辺の根になる。`f().x = v` も）、同一性の `==`・`!=`、配列の要素・`Map` の値、`copy`・`fill` はオブジェクトを共有、`copy(o)` は誤り、0 値は `NIL`、`NIL` の欄の読み書きは位置つきの実行時エラー「the object is NIL」。仕様は `specification/language-spec.md` の「クラス（`CLASS`）と `NIL`」。
- 型検査の誤り: `x := NIL`（「NIL needs a type」）、`STRUCT` の欄にクラス、順序・`sort`・`Heap`・`Set`・`Map` の鍵・`print`・`write`・`toString`、`copy(o)`、宣言のないクラス。
- 字句・言語パック: `lexicon.MClass`・`MNil`。`packs/latin.tsv` に `CLASS`・`NIL`（coined、adopted）。`packs/younger.tsv` は綴りを空にした `pending` 行（D0024-13。ルーンの綴りは作らなかった。メモに未審査の候補だけ書いた）。採否の値 `pending` を `packdata` の検査に足した（最初のパックには書けない、綴りが空でなければ誤り）。新フサルクへの変換は「has no spelling there yet (no spelling yet: ADR 0024, D0024-13)」と断る（`syntax.NoSpellingYet`）。整形は綴りがないとラテン文字の綴りで書く。`go generate ./internal/lexicon` で表を作り直した。
- 型: `ast.ClassOf`（頭 15・種類 3、クラス 4,095 個まで）、`ast.Nil`、`ast.Assignable`。（レビュー対応 2 で `ast.ClassType(n)` とプログラムごとの番号に変えた）
- インタプリタ（`internal/interp/object.go`）: 命令 `opNew`・`opObjField`・`opObjSet`・`opEqObject`・`opNeObject`。オブジェクトは欄の配列で持ち、1 つを 8 + 欄の数の要素として配列の上限に数え、ペーサーを呼ぶ。
- C++（`internal/cppgen/class.go`）: クラスごとの前方宣言 `struct c_X;` と `using o_X = c_X*;`、クラスごとの `std::deque` の置き場（プログラムの終わりに解放）、`rista_obj` の NIL 検査、`rista_new_object` で作った数の累計を 16,777,216 と比べる（D0024-17）。
- 魔法陣: `CLASS` は「a magic circle cannot hold a CLASS yet」と断る。
- ステップ実行の表示: `NIL` か `名前{…}`。
- 試験: ゴールデン 7 つ（`class_list`・`class_bfs_tree`（親を指す木の BFS）・`class_cycle`（自分を指す輪）・`class_nil_read`・`class_nil_write`・`class_deep_chain`（10^6 個の鎖）・`class_budget`（上限の誤り））。`internal/compiler/classes_test.go` に否定の 53 例、整形の往復、`p := o.p᛬ o.p.x = 9᛬` で `p.x` が変わらないこと。`scripts/check-wasm.mjs` にクラスの例と NIL の誤り。誤りの文の変わった既存の試験を直した。

## 理由と選ばなかった案

- （レビュー対応 2 で取りやめ。下を見よ）型の表をクラスの名前で引く（ADR の「正準の綴り」ではなく）: 表はレコードと同じく全プログラムで共有し、`Type.String()` が表なしで名前を返せるため。欄はプログラムごとの `ClassDecl`・`check.Info.Classes` に持つ。違う欄の同名のクラスは同じ Type になるが、1 つのプログラムの中では名前が一意なので困らない。ADR と違う点なので段階 2 の前に見直す。
- C++ の上限はオブジェクトだけを数える: インタプリタは配列も数えるので、オブジェクトと配列を両方作るプログラムは、インタプリタだけが上限の誤りで止まり、C++ は最後まで走る（出力と終了コードが違う）。採用された D0024-17 (b) は「生成 C++ の数え方は配列の予算と共有」なので、**(b) の一部だけの実装で、決定からずれている**。生成 C++ には今まで配列の上限がなく（ADR 0008 で受け入れ済み）、配列も数えるには `push`・`fill`・`copy`・空の入れ物・`Heap`・`Set`・`Map` の鍵・文字列の分割・入力の配列など、インタプリタが数えるすべての所を C++ の補助関数に写し、位置を渡す引数を足す必要がある。クラス以外のすべてのプログラムの C++ が変わり、ADR 0008 の更新も要るので、段階 1 には混ぜず別の PR にする（次にの 1）。それまでは、配列の多いプログラムの上限の近くは差分テストの対象外。
- C++ のポインタを `using o_X = c_X*` で包んだ: `const c_X*` が「指す先が const」になり、欄を書けなくなるため。
- オブジェクトから読んだレコードは写す: レコードは値の意味（ADR 0015）なので、`p := o.p` の後の `o.p.x = 9` が `p` に見えてはいけない。

## WASM の大きさ

- `dist/rista.wasm`（TinyGo 0.45.0、go1.27.4、`-opt z`）: 485,875 → 512,775 バイト（+26,900、+5.5%）。
- `dist/rista-debug.wasm`: 521,208 → 548,306 バイト（+27,098）。
- どちらも変更前のブランチと変更後で `sh tools/check.sh` が出した値。ADR 0024 の大きさは段階ごとに測る目安で、上限ではない。

## 確かめたこと

- `gofmt -l internal cmd` 空、`go vet ./...` 通過、`go test ./...` 全部通過、`go test -tags ristadebug ./internal/interp/` 通過。
- `sh tools/check.sh`: 1 回目は `scripts/check-debug-browser.mjs` の「paused deep in the recursion: NaN」で exit 1（一時停止の時刻による揺れ。その検査だけを 2 回続けて走らせて 2 回とも通過）。2 回目は exit 0。
- `sh scripts/check-cpp.sh`: exit 0。C++ のゴールデン 99（クラスの 7 つを含む）、例 26、魔法陣 5 がすべて通過（g++ 13.3、AddressSanitizer・UBSan・LeakSanitizer）。10^6 個の鎖も漏れなく終わる。
- クラスの 7 つのゴールデンは clang++ でも同じ旗で手で確かめた（出力・標準エラー・終了コードが一致）。

## 確かめていないこと

- macOS・Windows・arm64 の CI（CI で確かめる）。race の試験は `tools/check.sh` の中の `./internal/interp/...` だけ（通過）。
- 新フサルクの綴り（D0024-13）。ルーン学者の審査。
- Firefox・Safari での表示。

## Vault

この環境には共通知識 Vault がないので参照も更新もしていない。

## レビューへの対応

- 実測日時: 2026-12-14T08:20Z〜（`date -u` で 08:32:08 に記録。終わりは下の確かめたことに書く）
- `syntax.Convert` が文字列リテラルの中身（`᚛NIL᚜`）まで予約語として調べ、`CLASS`・`NIL` のないプログラムを新フサルクへ変換できなかった: 字句の種類がその語の種類（`meaningKinds`）と同じときだけ調べるよう直した。回帰試験は `TestClassFormat`。
- 生成 C++ の `rista_object_count` に `[[maybe_unused]]` がなく、オブジェクトを作らないクラスのプログラムが clang の `-Wunneeded-internal-declaration`（`-Werror`）で通らなかった: 属性を付けた。ゴールデン `class_no_object` が、直す前は `CXX=clang++ sh scripts/check-cpp.sh` で落ちることを確かめた。
- `[NIL]` が、クラスの型が決まる所（型つきの `VAR`・代入・引数・戻り値）でも「NIL needs a type」になった: 要素が全部 `NIL`（か `NIL` だけの配列リテラル）なら、置き場所の型から要素の型を決める（`check.exprAs`。`push` と外側の配列リテラルも）。試験は `TestClassNilArrayLiteral` とゴールデン `class_nil_array`。
- C++ が配列を数えない件（D0024-17 (b) からのずれ）は直していない。理由は上の「理由と選ばなかった案」。
- 確かめたこと（対応の後、08:32Z〜08:42Z）: `sh tools/check.sh` exit 0。`sh scripts/check-cpp.sh`（g++ 13.3）と `CXX=clang++ sh scripts/check-cpp.sh`（clang 18.1.3）がどちらも exit 0（C++ のゴールデン 101、例 26、魔法陣 5）。
- WASM: `dist/rista.wasm` 512,775 → 515,670 バイト（+2,895、主に `exprAs`）。`dist/rista-debug.wasm` 551,201 バイト。段階 1 全体では 485,875 → 515,670（+29,795）。
- 対応の終わり: 2026-12-14T08:42Z（`date -u`）。

## レビューへの対応 2（クラスの表をプログラムごとに）

- 実測日時: 開始の時刻は記録しなかった。最初の `date -u` は全体の検査を始めた 2026-12-14T09:27:55Z（コードの変更はその前に済んでいた）。終わりは下に書く。
- 指摘（チャット #3880〜#3888、レビュアー合意）: `ast.ClassOf` がクラスの名前をプロセス全体の表（`records.classNames`）に足し、解放しなかった。上限は 4,095 個なので、長く動くプロセス（打つたびに N、No、Nod、Node と途中の名前が増えるページや、試験の実行）では、別のコンパイルでいつか新しいクラスを宣言できなくなる。
- 再現試験を先に書いた: `internal/compiler/classtable_test.go` の `TestClassTablePerProgram`（名前の違うクラスを 1 つずつ宣言して走らせる 5,000 回の別々のコンパイル）。直す前は 4,096 回目（`compilation 4095`）で「too many different CLASS names have been compiled; reload to start again」で落ちた。直した後は通る（約 0.07 秒）。

### 設計

- クラスの番号をプログラムのものにした: 構文解析器（`syntax.findClasses`）がプログラムの一番外側の `CLASS` を順に 1, 2, … と数え、名前を `ast.Program.Classes`（`Classes[n-1]` がクラス n の名前）に入れる。型は `ast.ClassType(n)`（ビットの形は前と同じ。頭 15・種類 3・bit 0 が 0）。型検査は `check.Info.ClassNames` にその表を写し、`Info.Class(t)`（宣言）と `Info.TypeName(t)`（名前つきの型の文）で引く。共有の表もロックもなくなったので、並列の試験（`go test -race`）でも競合しようがなく、「今のプログラム」を指す可変の大域変数も使わない。上限 4,095（`ast.MaxClasses`）は 1 つのプログラムの中の数になり、超えると宣言の位置で「too many CLASSes in one program (at most 4095)」（`TestClassTableOneProgram` で 4,095 個は通り 4,096 個目で誤り）。
- 型だけでは名前がわからない: `ast.Type.Name(classes)` がプログラムの表で名前を書き、表のない `Type.String()` は `class#n` と書く。名前が要る所はすべて表を渡した — 型検査の誤り（`c.str(t)`。表なしの関数だった `unary`・`arith`・`compareObjects`・`noOutput` は `checker` のメソッドにした）、構文解析の誤り（`STRUCT` がクラスを持つ）、整形（`syntax.FormatIn` は `prog.Classes` を使う。文 1 つの `FormatStmtIn` には表がないので `class#n` になるが、それを使う魔法陣はまだ `CLASS` を持てない）、ステップ実行の変数の型と `名前{…}`（`interp.debugInfo.classes`、`showIn`）、C++（`cppType` などを `gen` のメソッドにし、`g.info.Class(t).Name` で `o_名前` を書く。生成 C++ の文字列は変わらない）、インタプリタの欄の配置（`Info.Class(t)`）。WASM の入口（`cmd/rista-wasm`）はこれらを通るだけで、型の名前を自分では書かない。
- 鍵つき Map の組の表（`records.maps`）はプログラム間で共有のまま: 組 (R, V) の V がクラスなら番号だけを持ち、名前は組から読まない（`keyedPair` は `MapVal` の型を返すだけ）。番号の重なる 2 つのプログラムが同じ組を使っても、それぞれ自分の表で読む。`TestClassKeyedMapPair`（`Map[K]X` と `Map[K]Y` が同じ組になる 2 つのプログラムを交互に走らせる）で確かめた。同じ名前で欄の違うクラスの 2 つのプログラムは `TestClassSameNameTwoPrograms`、ステップ実行が自分の表で名前を出すことは `TestClassDebugNames`（`ristadebug`。表を使わない `String()` に戻すと `class#1` になって落ちることも確かめた）、型の側は `internal/ast/object_test.go`。
- 選ばなかった案: (1) 大域の表を残し、古い項目を追い出す（LRU）— 生きている古いコンパイル結果（ページのステップ実行の途中など）の型が別の名前を指すようになる。(2) 参照数やファイナライザで解放 — TinyGo の `runtime.SetFinalizer` は当てにならず、解放の呼び忘れも防げない。(3) `String()` が目印の文字列を書き、誤りの文を後で書き換える — 漏れた所で目印が利用者に見える。(4) C++ の型名を番号（`o_1`）にして `cppType` を変えない — 差分は小さいが、ページの C++ の見本が読みにくくなる。型検査と C++ 生成の行の書き換えは多い（約 60 か所）が、どれも機械的で意味は変えない。
- 範囲外（別の PR）: `STRUCT` の定義の表（`ast.RecordOf`、名前と全欄で引く、最大 8,191 = `ast.MaxRecords`）と、レコードを鍵にする `Map[R]V` の組の表（同じく 8,191）も、プロセス全体で共有して解放しないので、打つたびに途中の定義が増えるページでは同じように尽きうる（「too many different STRUCTs have been compiled; reload to start again」）。ここでは直さず、TODO.md に項目を足した。

### 確かめたこと

- `go test ./internal/compiler -run TestClassTablePerProgram`: 直す前は失敗（上の通り）、直した後は通過。
- `sh tools/check.sh`: 1 回目（09:27:55〜09:35:39Z）は exit 1。下の race の試験を同時に走らせていた間に、`scripts/check-debug-browser.mjs` が `dist-go` で `page.waitForFunction: Timeout 30000ms exceeded`（その前の `dist` は通過。前のレビュー対応でも出た、一時停止の待ちの揺れ）。他を走らせずに 2 回目（09:35:49〜09:40:13Z）は exit 0。
- `CGO_ENABLED=1 go test -race -tags ristadebug ./internal/ast/... ./internal/check/... ./internal/syntax/... ./internal/interp/... ./internal/cppgen/... ./internal/compiler/...`（09:28:33〜09:30:34Z）: exit 0（`internal/check` には試験ファイルがない。型検査は `internal/compiler` の試験で通る）。
- `sh scripts/check-cpp.sh`（g++ 13.3）と `CXX=clang++ sh scripts/check-cpp.sh`（clang 18.1.3）（09:40:18〜09:44:51Z）: どちらも exit 0（C++ のゴールデン 101、例 26、魔法陣 5）。生成 C++ の文字列は変えていない。
- 確かめていないこと: macOS・Windows・arm64 の CI。

### WASM の大きさ

- `dist/rista.wasm`（TinyGo 0.45.0、go1.27.4、`-opt z`）: 515,670 → 517,214 バイト（+1,544）。
- `dist/rista-debug.wasm`: 551,201 → 552,962 バイト（+1,761）。
- 変更前は同じ作業木で変更を `git stash` して `sh scripts/build-wasm.sh` で作り直して測った値（前の対応の記録と同じ）、変更後は `sh tools/check.sh` の出した値。増えたのは型の文に表を渡す分と `Info.Class` など。

- 対応の終わり: 2026-12-14T09:45Z（`date -u`）。

## レビューへの対応 3（魔法陣のクラス名、上限を超えたクラスの誤り）

- 始め: 2026-12-14T09:50Z ごろ（`date -u` の最初の実測は 09:53:49Z）。終わり: 2026-12-14T10:04Z（`date -u`）。
- 指摘 1（important、直した）: 魔法陣の木（`spatial.FromProgramIn`。WASM の `ristaCircleTree` と `recogeval` が使う）は文を 1 つずつ `syntax.FormatStmtIn` で書くので、前の対応の後はクラスの型が `class#1` になり、木の文を読み直すと「undefined type class」で落ちて、ADR 0024 の「a magic circle cannot hold a CLASS yet」に届かなかった。前の対応の記録で「それを使う魔法陣はまだ `CLASS` を持てない」から差し支えないと書いたのは誤りだった（持てないことを伝える誤りに届くには、まず名前で読める必要がある）。再現試験 `internal/spatial/class_test.go` の `TestTreeClassNames` を先に書き、`next class#1`・`FUNC f(n class#1) Int` と「undefined type class」で落ちることを確かめた。直し方: `syntax.FormatStmtClasses(s, pk, cls)` を足し（`FormatStmtIn` は表なしでそれを呼ぶ）、`spatial.fromStmts`/`fromStmt` に `prog.Classes` を渡した。式には型が現れないので `FormatExprIn` は変えない。`FormatStmtIn` を使う所はほかにない（grep）。直した後は名前で書かれ、誤りは ADR 0024 のものになる。
- 指摘 2（nit、直した）: 1 つのプログラムで 4,096 個目以降のクラスを `CLASS` より前に使うと「undefined type Z」になっていた。`findClasses` が上限を超えた名前を `parser.over` に残し、`namedType` がそれを見て「too many CLASSes in one program (at most 4095)」を返す。再現試験 `TestClassTableUsedBeforeOverLimit`（`internal/compiler/classtable_test.go`）を先に書き、落ちることを確かめてから直した。
- 指摘 3（nit、変えない）: `Info.Class`/`TypeName` は番号を受け取ったプログラムのものとして読む。設計どおりで、型がプログラムをまたぐ道は（鍵つき Map の組の表も番号だけを持つので）ない、とレビュアーも確かめている。記録のみ。

### 確かめたこと

- `go test ./internal/spatial -run TestTreeClassNames` と `go test ./internal/compiler -run TestClassTableUsedBeforeOverLimit`: 直す前はどちらも失敗、直した後は通過。
- `sh tools/check.sh`（09:53:49Z〜）: exit 0。
- `sh scripts/check-cpp.sh`（g++）と `CXX=clang++ sh scripts/check-cpp.sh`: どちらも exit 0（例 26、魔法陣 5）。
- 確かめていないこと: macOS・Windows・arm64 の CI。

### WASM の大きさ

- `dist/rista.wasm`: 517,214 → 518,143 バイト（+929）。`dist/rista-debug.wasm`: 552,962 → 553,891 バイト（+929）。どちらも前の対応の記録の値と、今回の `sh tools/check.sh` の出した値の差。

## 次に

1. 生成 C++ も配列を同じ予算で数える（D0024-17 (b) の残り。ADR 0008 の「生成 C++ には上限がない」を書き換える別の PR）。最初に `internal/interp/array.go` の `alloc`・`count` を呼ぶ所をすべて洗い出し、`internal/cppgen/array.go` の補助関数と突き合わせる。
2. 段階 2（メソッドと `SELF`）。最初に ADR 0024 の段階 2 の節と `internal/check/class.go`・`internal/interp/object.go`・`internal/cppgen/class.go` を読む。`go test ./internal/compiler -run Class` から始める。
