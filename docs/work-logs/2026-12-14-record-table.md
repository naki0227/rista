# 2026-12-14 STRUCT と鍵つき Map の表をプログラムごとに

- 実測日時（`date -u`）: 検査の途中 2026-12-14T12:16:20Z、全体の検査の後 12:27:21Z。作業の開始時刻は取っていない
- ブランチ: `claude/record-table`（`claude/class-methods` の上）

## 目的

TODO の「型の共有表がプロセスの中で尽きる（STRUCT・鍵つき Map）」を直す。`STRUCT` の定義の表（`ast.RecordOf`、大域の `records`、最大 8,191 = `ast.MaxRecords`）と、レコードを鍵にする `Map[R]V` の組の表（`keyedMapOf`）はプロセス全体で共有し、解放しなかった。打つたびに途中の定義が増えるので、長く開いたページや多くのコンパイルをする試験で「too many different STRUCTs have been compiled; reload to start again」になった。`CLASS` は [クラスの作業報告](2026-12-14-class-fields.md) のレビュー対応 2 でプログラムごとの表にしたので、同じ形にそろえる。

## 変えたこと

- `internal/ast`: 新しい `ast.Table`（`Classes`・レコードの一覧・組の一覧）。`Program.Classes` は `Program.Table` に置き換えた（クラスの名前は `Table.Classes`）。`(*Table).RecordOf`・`(*Table).MapOf`、`Type.Record(tb)`・`MapKey(tb)`・`MapVal(tb)`・`Name(tb)`。表なしの `String()` はレコードを `record#n` と書く。`MapOf(k, v)`（表なし）はレコードの鍵を受けない。`Record.Offset` は作るときに計算して持つ（入れ子のレコードを表で引かずに済む）。同じ定義を同じ番号にする鍵の map はやめた（1 つのプログラムの中では名前が一意）。`record_lock.go`・`record_lock_wasm.go` は削除。
- `internal/syntax`: 構文解析器が 1 つの `ast.Table` を持ち、`STRUCT` を順に 1, 2, … と数え、`Map[R]V` の組を足す。誤りの文は「too many STRUCTs in one program (at most 8191)」（`STRUCT` の名前の位置）と「too many different Map types keyed by a STRUCT in one program (at most 8191)」（`Map` の型の位置）。整形（`typeText`）と `FormatStmtClasses` → `FormatStmtTable` は表を受け取る。
- `internal/check`: `Info.ClassNames` を `Info.Table`（nil にしない）に置き換え、`Info.Record(t)` を足した。`declareStructs` は表に宣言と同じ名前のレコードがあることも確かめる。
- `internal/interp`: `program.table`。`zeroRecord`・`field.get`・`classLayout`・`newCollection` が表を受け取る。レコードの順序（`compareRecord`）は葉の並びを引数で受け取り、集合・対応表の木は鍵の葉の並びを `tree.leaves` に持つ（`newSet`・`build`）。ヒープ・`sort`・`<` は機械の表で引く。ステップ実行の `debugInfo.table`・`shower.tb`。
- `internal/cppgen`: `cppType`・`mapArgs`・`usesMap`・`floatIn` が `g.info.Table` を使う。
- `internal/spatial`: 魔法陣の木は `prog.Table` を各文に渡す。
- `cmd/*` は変更なし（`compiler` の結果と `check.Info` を通して表が届く）。
- 文書: ADR 0015 の段階 2・3 の「型の表し方」を更新（当初の形と改めた理由を残した）。TODO の行を完了に。

## 理由と選ばなかった案

- 表を `Program` と `check.Info` で運ぶ（クラスと同じ）: 「今のプログラム」を指す可変の大域変数を使わないので、並行のコンパイルでロックが要らず、表は結果と一緒に捨てられる。
- クラスの名前も同じ `ast.Table` に入れた: 名前を書く所（`Name`）に渡す物を 1 つにするため。`Name(classes []string)` と別の表の 2 つを渡す形は採らなかった。
- 集合・対応表の木に葉の並びを持たせた: `array.cmp` は機械を持たないので、`add`・`find`・`remove` などの再帰に表の引数を足すより変更が小さい。木を作るのは `newSet` と `build` の 2 か所だけ。
- 上限 8,191 は変えない: `Heap[R]`・`Set[R]`・`Map[R]V` の型が 1<<23 未満に収まる条件なので、プログラムの中の数として残る。

## 試験（先に書き、直す前に失敗することを確かめた）

`internal/compiler/recordtable_test.go`:

- `TestRecordTablePerProgram`: 別々のプログラムで違う `STRUCT` を 9,191 回。直す前は `compilation 8191` で「too many different STRUCTs have been compiled; reload to start again」。
- `TestKeyedMapTablePerProgram`: レコードは 100 + 90 個の定義の使い回し（共有の表でも一度ずつ）で、違う組 `Map[Ki]Vj` を 9,000 回。直す前は組の表で `compilation 8191` で失敗（`1:62`。古いコードは型の次の `᛬` の位置を指していた。2026-12-14 のレビュー対応で `Map` の語の位置に直した）。
- `TestRecordSameNameTwoPrograms`: 同じ名前 `P` で欄の違う 2 つのプログラムを交互に実行、どちらも最初の `STRUCT` が番号 1、C++ と `TypeName` もそれぞれの表。直す前は番号が違って失敗。
- `TestRecordTableOneProgram`・`TestKeyedMapTableOneProgram`: 1 つのプログラムに 8,191 個は通り、8,192 個目は上の誤りの文（レコードは位置まで完全一致）。
- `TestRecordTableConcurrent`: 8 つの goroutine で 200 回ずつコンパイル・実行・C++ 生成（`-race`）。
- `recordtable_debug_test.go`（`ristadebug`）の `TestRecordDebugNames`: 別のプログラムが同じ名前・違う欄の `P` を作った後、ステップ実行が `P P{x: 1}` と `Map[P]Int (size 1) {P{x: 1}: 2}` を出す。表を渡さないようにすると失敗する（nil の表で落ちる）ことを確かめた。
- `internal/spatial/class_test.go` の `TestTreeRecordNames`: 魔法陣の木が `p P`・`FUNC f(q Q) Int`・`VAR m Map[P][]Q` と書き、`record#` を含まず、下ろすと STRUCT の誤り。表を渡さないと失敗することを確かめた。
- `internal/ast/keyed_test.go`: 表を使う形に直し、`TestRecordTable`（2 つの表で同じ番号が別のレコード、表なしは `record#1`、1 つの表に 8,191 個ずつ）を足した。

## 確かめたこと（すべて実行した）

- `gofmt -l .`: 出力なし
- `go vet ./...`・`go vet -tags ristadebug ./...`・`GOOS=js GOARCH=wasm go vet ./cmd/rista-wasm`: 成功
- `go test ./...`: すべて ok
- `go test -tags ristadebug ./internal/compiler ./internal/interp`: ok
- `CGO_ENABLED=1 go test -race ./internal/...`: すべて ok（exit 0）
- `sh scripts/check-cpp.sh`（g++ 13.3.0）と `CXX=clang++ sh scripts/check-cpp.sh`（clang 18.1.3）: ゴールデン 114・例 28・魔法陣 5、すべて ok
- `sh tools/check.sh`: exit 0（ブラウザの検査を含む。既知の `check-debug-browser.mjs` の不安定さも今回は出なかった）

## WASM の大きさ（TinyGo 0.45.0、go1.27.4、`-opt z`）

- `dist/rista.wasm`: 535,550 → 534,929 バイト（-621）
- `dist/rista-debug.wasm`: 571,799 → 570,961 バイト（-838）

鍵の文字列を作る処理と鍵の map、ロックがなくなった分で減った。

## 確かめていないこと

- 実際のブラウザで長時間打ち続けたときのメモリの推移（試験はプロセス内の 9,000 回のコンパイルまで）
- macOS・Windows・arm64 の CI（この環境では動かしていない）

## Vault

この環境には共通知識 Vault がないので参照も更新もしていない。再利用できる判断（型の表をコンパイル結果に持たせ、大域の可変の表を避ける）は、Vault のある環境で反映を検討する。

## 次に

1. 最初に `git log --oneline claude/class-methods..claude/record-table` で差分を確かめ、PR を作る（Why・影響・検証は本報告から）
2. 最初のコマンド: `go test ./internal/compiler -run 'TestRecordTable|TestKeyedMapTable|TestRecordSameName'`

## レビュー対応（2026-12-14、開始 12:39:39Z、記録 2026-12-14T12:50:14Z。どちらも `date -u`）

2 件のレビュー（正しさ、API と統合）を受けて、指摘ごとに自分で再現してから直した。

1. **鍵が STRUCT の `Map` の型が上限を越えたときの位置が 1 語先**（`internal/syntax/func.go` の `mapType`）: 本当。値の型を読んだ後の `p.tok.Pos` を使っていたので、型の次の語（`᛬` や `᛫`）を指していた。`TestKeyedMapTableOneProgram` を、文の全体（位置を含む）を比べ、引数の並び（`FUNC f(x Map[K1]V90᛫ y Int)`）の場合も足す形に先に変え、直す前は `1:189477`・`1:189476`（期待は `1:189467`・`1:189466`）で失敗するのを確かめた。`Map` の語の位置を先に覚えて使うように直した。位置はこのブランチより前から同じだった。
2. **作業報告の「`Map` の型の位置」**: 本当。上の 1 を直したので、段階の説明（ADR 0015 と本報告の `internal/syntax` の項）は今のコードと合う。直す前のコードの再現（`1:62`）は型の次の `᛬` だったので、その行を書き直した。
3. **`claude/circle-struct` と合わせると、魔法陣の STRUCT が壊れるか落ちる**: このブランチの不具合ではない（このブランチでは魔法陣の区画は STRUCT を持てず、`Program.Table` が nil でも型検査が空の表を使う）。ただし `(*Table).RecordOf` は、表にないレコードの型を持つ欄で nil を読んで落ちていた。`internal/ast/keyed_test.go` の `TestRecordOfForeignField` を先に書き、別の表のレコードを欄にすると panic するのを確かめてから、`Invalid` を返すように直した（表には何も足さない）。構文解析器はこのブランチでは同じ表のレコードしか渡さないので、この道は通らない。`claude/circle-struct` を合わせるときは、区画をまたいで 1 つの `*ast.Table` を `ParseStmtWith`・`ParseHeaderWith` に渡し、`LowerDiagramIn` が `Program.Table` にそれを入れる必要がある（PR の残課題に書く）。

### 検査（すべて実行）

- `gofmt -l .`: 空
- `go vet ./...`・`go vet -tags ristadebug ./...`: ok
- `go test ./...`: すべて ok
- `CGO_ENABLED=1 go test -race ./internal/...`: すべて ok（exit 0）
- `sh scripts/check-cpp.sh`（g++ 13.3.0）: ゴールデン 114・例 28・魔法陣 5、ok
- `sh tools/check.sh`: exit 0

### 次に

1. PR を作り、残課題に上の 3（`claude/circle-struct` と合わせるときの表の共有）を書く。
2. 最初のコマンド: `go test ./internal/ast ./internal/compiler -run 'RecordOfForeign|KeyedMapTableOneProgram'`
