# ADR 0018 — ステップ実行のデバッガ（Phase 6）

- 状態: 提案（2026-12-08。日時は作業環境の `date -u` から取得したもので、計測した時刻ではない）。**オーナーの確認待ち**。段階 0・1 を実装した（2026-12-08、ビルドタグ `ristadebug` の内側。主の TinyGo の WASM は 432,851 → 432,821 バイト。下の「段階 1 で実装したこと」）。段階 2（WASM の入口と `rista-debug.wasm`）を実装した（2026-12-09。主の TinyGo の WASM は 441,347 バイトのまま、+0。下の「段階 2 で実装したこと」）。段階 3（ページ）を実装した（2026-12-09。主の WASM は変えていない。TinyGo の `dist/rista.wasm` はバイト単位で同じ。下の「段階 3 で実装したこと」）。段階 4 のうちステップオーバー・アウトを実装した（2026-12-09。主の WASM は TinyGo・標準 Go（`-trimpath -buildvcs=false`）ともバイト単位で同じ。下の「段階 4（一部）で実装したこと」）。段階 4 のコレクションの中身（Q6）と段階 5 は未着手。下の「段階」の順に、1段ずつ別の PR にする。
  - オーナーが決めていること: Phase 6 は「認識・デバッグ」。範囲は紙の写真・手書き認識、曖昧さの修正、ソース ID、ステップ実行、値の可視化。終了条件は「認識データセットと誤認識評価、誤った入力を黙って実行しない」（[roadmap.md](../roadmap.md)）。
  - この ADR が提案すること: ステップ実行の単位、VM を止めて再開する方法、セッションの形、値の表示、WASM の分け方、試験、実装の段階。
  - この ADR は決めないこと: WASM の大きさの予算、実行の再現性を言語の約束にするか、最初に対象にする表示（図か線形のコードか）、テキスト欄での強調、コレクションの表示順。下に「オーナーに決めてほしいこと」として挙げる。認識（写真・手書き）はこの ADR の範囲外。
- 関連: [ADR 0003](0003-tinygo-wasm-distribution.md)（TinyGo の WASM）、[ADR 0005](0005-execution-limits.md)（実行の上限）、[ADR 0011](0011-stack-machine.md)（スタックマシン）、[ADR 0014](0014-collector-pacing.md)（回収のペース）、[ADR 0016](0016-language-packs.md)（言語パック。Q11 WASM の大きさ）、[ADR 0017](0017-spatial-editor.md)（空間エディタ）

## 背景

Phase 1〜3 で、線形のコードと魔法陣の両方を同じスタックマシンのコードに下ろして実行できる。実行は最後まで走るか誤りで止まるだけで、途中の位置や変数の値を見る手段はない。

この ADR の前に、3つの試作を作って比べた（どれも取り込んでいない）。

- **minimal**: 再開できる機械。`builtin` を通して止まる。
- **trace-first**: 実行を記録し、記録を再生する。
- **spatial**: 図を先にした ID と画面。

### 今のコードの形（読み取った事実、HEAD 52259bc）

- `block` は、どの文のあとでも `depth != 0` なら panic する（`internal/interp/compile.go:126`）。
- `FuncDecl` はコードを出さない（`compile.go:195`）。
- CONTINUE は `l.start` へ跳ぶ（`compile.go:190`）。
- main の `function{}` は `entry` を持たない（`compile.go:52`）。暗黙の 0 なので、`fnAt(pc)` は最初の関数の `entry` より前の pc を main と見なす必要がある。`main.entry` を読んではいけない。
- `run` の `default` は、`op >= opConcat` を `textOp` へ、それ以外を `builtin` へ送る（`vm.go:244-254`）。
- `run` は毎回 `m.room(0, main.frame)` を呼び、最初にスタックの上限を確かめる（`vm.go:61-65`）。
- 配列の注釈は「64 バイトのうち 60」（`array.go:20`）。
- `Pacer.Start()` は回収の基準を戻すだけ（`pace_blocks.go:29`。`pace_other.go:6` では何もしない）。再開のたびに呼んでも安く、正しい。
- `TestStackBalance` は `op <= lastOp` を回し（`vm_test.go:83`）、すべての命令が使われていることを求める。命令を足した試作は 2つともこれに落ちる。
- `internal/interp` で `math/rand` を使うのは `heap_test.go` だけ。試験以外に時刻・乱数はない。
- `web/app.mjs` はちょうど 220 行。
- `data-id` を持つのは円の `<g>` だけ（`web/circle.mjs:85`）。区切りにはない。

### 計測（試作から）

- 実行ループの中に止まるための `case` を置くと、TinyGo/V8 で 15〜25% 遅い（minimal の計測）。trace-first の試作（`case opStep`）でも loop1M が 65 → 75 ms になった。
- `builtin` を通して止まる形（minimal）は、ループの速さが変わらない（計測で同等）。
- minimal を主の WASM に入れると TinyGo で +15,006 バイト、標準 Go で +43,944 バイト。
- trace-first はビルドタグの外では主の WASM が +43 バイト、別の debug 用 WASM は TinyGo で約 +22,104 バイト。
- spatial の段階 S1 は 0 バイト。
- テキスト欄で強調するための木の位置は、TinyGo で +1.6 KB、標準 Go で +7 KB。
- 再確認した試験: dbg-spatial の `TestExpCircleCodeEqualsLinear` と、dbg-minimal の `go test ./internal/interp -run Debug` は通る。

### 前提の取り違え（試作の説明にあったもの）

- ADR 0016・0017 はどちらも「提案、オーナーの確認待ち」。試作は「ADR 0017 の +0 の決まり」「ADR 0017 決定 1（幾何が正本）」を決まったこととして扱っていた。+15 KB は ADR 0016 の提案するレビューの目安（0016:127）で、認められた予算ではない。この ADR もそれらを決まりとしては扱わない。
- trace-first は集まりの ID にポインタのアドレスを使うので、記録は再現しない。「2つのビルドで記録がバイト単位で一致する」は通し番号にするまで成り立たない。
- 再開した `run` は `room` とスタックの上限の検査を飛ばし、`m.stack` を使い直す必要がある。そうしないとフレームが作り直される（minimal の試作は対処済み、説明は不足）。
- IF・FOR の結果を「再開の位置が pc+1 なら TRUE」と読む案（spatial）は、文ごとに止まると成り立たない。次に止まる pc が then の範囲に入るかで判断する。then が空のときを試験する。

## 決定（提案）

### 1. ステップの単位は文

- 文の先頭ごとに 1 回止まる。Block・FuncDecl・For そのものは止まる位置にしない。
- FOR は毎回の繰り返しで `l.start` に止まる（CONTINUE もここへ来る）。
- ステップオーバー・アウトは段階 4 で、フレームの深さから作る（Q2）。段階 4（一部）で実装した（下）。

### 2. 止めるのは `builtin` を通して。実行ループは変えない

- 新しい命令 `opStmt` を `opConcat` より下に置き、`builtin` へ送る。`run` の switch に case を足さない。
- `opStmt` は残りの歩数を減らし、負になったら `m.pc` を保存して止めの印（内部の誤り）を返す。印は外に漏らさない。
- 再開は `m.pc`・`m.base`・`m.sp` から。`base` は深さ 0 から計算し直す。再開では `room` とスタックの上限の検査を飛ばす。
- 再開のたびに `pacer.Start()` を呼ぶ。
- `opStmt` を出すのはデバッグでコンパイルしたときだけ。ふつうの実行のコードは変わらない。

### 3. セッションは1つ。ハンドルを持たない

- ページが持つセッションは同時に1つ。`setBreakpoints(handle, …)` のようなハンドルは使わない。
- 止まり点はページの状態だけに、要素 ID を鍵にして持つ（Q7）。

### 4. 戻るステップは「最初から k−1 歩」

- 記録の形式を作らない。戻るときは、作り直したセッションで `Steps()−1` 歩進める。
- これは実行の再現性に頼る。時刻・乱数・アドレスで変わる出力を言語に入れないことが前提になる（Q3）。
- 遅すぎるときだけ、記録による巻き戻しを段階 5 で考える。集まりの ID は通し番号にする（アドレスは使わない）。

### 5. ビルドタグと別の WASM

- コアは `ristadebug` タグの内側に置く。タグの外では `const debugBuild = false` で、コンパイラが枝を消す。
- ページは `dist/rista-debug.wasm` を必要になったときに読み込む。主の WASM の増分は +64 バイト以下を作業報告で確かめる（CI は大きさを出すだけ。予算は Q1・Q8 でオーナーが決める）。デバッグの WASM のメモリは、ページが捨てられる。
- 主の WASM に入れるか、標準 Go の版にも同じ動きで入れるかはオーナーが決める（Q1）。

### 6. 値は静的型で表示し、長さを抑える

- `show(v, t, width)`: Int・Bool・Float・String は今の `scalar` を通す（String は `text.Decode`。`s.get()` は使わない）。
- 配列は再帰し、幅を越えたら「…」で切る。
- String の中の改行・`\`・`᚜` はリテラルと同じく `\n`・`\\`・`\᚜` と書く。リテラルに書けない制御文字（C0・DEL・C1）、行と段落の区切り（U+2028・2029）、双方向の制御文字は、`chr` で実行時には作れる。そのままでは画面の文が並べ替わったり折れたりし、`᚜` も区切りと見分けられないので、`\u{202E}` の形で見せる（Rista のエスケープではない）。エスケープは切るときも分けない（段階 1 のレビュー、2026-12-08）。
- Heap・Set・Map は段階 1 では「(size n)」だけ。順に並べるのは段階 4（Q6）。
- 変数は宣言の次の命令から、ブロックの終わりまで見せる。同じスロットを使う兄弟のブロックで古い名前を出さない。

### 7. 図を先に

- 止まる位置は `ast.Pos` で、魔法陣の実行では `Unit` が区切りの ID になる。線形のコードと図は同じコードに下りるので、魔法陣の版は追加の作業なしに動く。
- 図での強調には区切りにも `data-id` を足す。どちらを最初の対象にするかは ADR 0017 決定 1 の扱いに従う（Q4）。

## 段階（1段ずつ別の PR）

### 段階 0 — 文書と試験のみ（WASM 0 バイト）

- この ADR（提案）。
- spatial のコード一致の試験を `zz_` から `internal/interp/circle_equiv_test.go` に移す（ホストのみ）。

### 段階 1 — Go のコア（タグの内側。主の WASM は +64 バイト以下）

新しいファイル:

- `internal/interp/debug_on.go`（`//go:build ristadebug`、`const debugBuild = true`）と `debug_off.go`（`//go:build !ristadebug`、`false`）。
- `internal/interp/debug_tables.go`（約 120 行）:
  - `type debugInfo struct{ stmts []stmtStart; vars []debugVar; open []int }`。
  - `stmtStart{pc int32; pos ast.Pos}`、`debugVar{fn, slot, from, to int32; name string; typ ast.Type}`。
  - `open` は開いている添字のスタック。試作の O(n²) の `end` を置き換える。
  - `fnAt(pc)`: `funcs[i].entry` の二分探索。最初の entry より前は main。
- `internal/interp/debug.go`（約 150 行）: 下の `Session`。
- `internal/interp/debug_show.go`（約 100 行）: 決定 6。
- `internal/interp/debug_test.go`（`//go:build ristadebug`）。

今のファイルの変更:

- `code.go`: `opStmt` を `opConcat` より下に足し、スタックの増減の表には増減なしで載せる。
- `compile.go`: `dbg *debugInfo` を足す。`stmt`（Block・FuncDecl・For を除く）と `loop`（`l.start`）で `if debugBuild && c.dbg != nil` のときだけ `opStmt a=here` を出す。`declare` に型を渡し、`from` = 格納 +1（引数は関数の入口）を記録する。`block` と関数の後始末で共有する `endScope(mark)` が `to` を決める。
- `vm.go`: `run` は `m.pc`・`m.base`・`m.sp` から始める。再開（`m.stack != nil`）では `room` と上限の検査を飛ばす。`opHalt` が `m.done` を立てる。switch に case は足さない。
- `interp.go`: 機械に `pc`・`base`・`steps`・`done`。
- `builtin.go`: `case opStmt: if m.steps--; m.steps < 0 { m.steps, m.pc = 0, int(in.a); return pauseMsg }`。
- `vm_test.go`: `TestStackBalance` で、`!debugBuild` のとき `opStmt` を除外する。タグの内側ではデバッグでコンパイルした釣り合いのプログラムを1つ通す。
- `tools/check.sh`: `go vet -tags ristadebug ./...`、`go test -tags ristadebug ./internal/interp/...` と `-race`、TinyGo の主の WASM の大きさ（計画では基準から +64 バイト以下の検査。レビューで報告だけにした。下の「段階 1 で実装したこと」）。
- 作業報告 `docs/work-logs/<日付>-debug-core.md`（両方のビルドの大きさ、node の時間 `dbg-time.mjs` の 7 回の最良）と `TODO.md`。

API:

```go
func Debug(prog *ast.Program, info *check.Info, input string, l Limits) (*Session, error) // 最初の文の前で止まる。上限の誤りは Run と同じ
func (s *Session) Step(n int)                 // pacer.Start() を呼び、文の先頭を n 個、または停止・誤りまで進める
func (s *Session) Done() bool
func (s *Session) Err() error                 // Run と同じ *RuntimeError。止めの印は漏れない
func (s *Session) Output() string             // ここまでの出力すべて
func (s *Session) Steps() int                 // 進めた文の数。最初からやり直す戻りに使う
func (s *Session) Pos() ast.Pos               // 今の文の先頭。魔法陣では Unit = 区切りの ID
func (s *Session) Frames(width, most int) []Frame // 内側の most 個と最上位。深い再帰でも重くしない
func (s *Session) Depth() int                 // 進行中の呼び出しの数
type Frame struct{ Func string; Pos ast.Pos; Vars []Var } // 呼び出し元の Pos は pos[callerPC-1]
type Var struct{ Name, Type, Value string }
```

`internal/compiler` には薄い `(c *Compiled) Debug(input string)` を足す。

試験（タグ `ristadebug`）:

- `TestDebugMatchesRun`: `examples/*.rist` と VM の試験のプログラムすべてで、1 歩・7 歩・10,000 歩ずつ進めて、出力と誤りの文が `Run` と同じ。ループの途中の添字の誤り、入力なしの readInt を含む。
- `TestDebugTraceGolden`: (pos, 関数, 変数) の並び。CONTINUE・BREAK のある FOR、IF / ELSE IF / ELSE、スロットを使い回す兄弟のブロック（古い名前が出ない）、自分の VAR の歩ではまだ見えない変数、関数の入口での引数、再帰（fib のすべてのフレームの `n`）。
- `TestDebugLimitsMidStep`: 繰り返し・呼び出し・スタック・出力・要素の上限が、どの歩数でも同じ位置・同じ文で起きる。
- `TestDebugStackInvariant`: どの停止でも `sp - locals(fnAt(pc)) == base`。フレームをたどると main に届く。
- `TestDebugRestartDeterminism`: `Step(k)` を一度に呼ぶのと 1 歩を k 回、新しいセッションで k 歩が同じ。戻るステップの土台。
- `TestDebugCircleEqualsLinear`: 線形のコードと `FromProgram` → 配置 → 下ろし で、pc の並びと値が同じ。違うのは `Unit` だけで、どの `Unit` も図にある。
- `TestShow`: すべての型、-0、幅で切る長い String、空と入れ子の配列、Heap・Set・Map の大きさ。
- 退行なし: タグなしの `go test ./...`、cppgen、主の TinyGo の WASM が +64 バイト以下（作業報告で比べる。CI では報告だけ）、ふつうの実行の node の時間が同等（作業報告に記録）。

### 段階 1 で実装したこと（2026-12-08）

作業報告は [2026-12-08-debug-core.md](../work-logs/2026-12-08-debug-core.md)。上の計画との違いと、その理由:

- **再開の形**: 計画は「再開では `room` と上限の検査を飛ばす」だった。`run` の最初の数行の形を変えると、タグなしのビルドのベンチマークが 3〜10% 遅くなった（Go 1.27.4、5 つの形を試した。最良の値で Loop 456 → 490〜524 µs など）。そこで `run` の最初は元のまま残し、`m.paused` のときだけ `room` が今のスタックを返し、その後で `pc`・`base`・`sp` を戻す。上限の検査は再開のたびにもう一度通る（最初に通ったので必ず通る）。
- **`base` は保存する**: 深さ 0 から計算し直さず、止まった命令の `base` をそのまま `m.base` に入れる。`TestDebugStackInvariant` で `sp − locals(fnAt(pc)) == base` を確かめる。
- **`opStmt` の `a`** は止まる位置の表 `stmts` の添字（計画は pc）。`Pos()` が表を引くだけになる。`opStmt` 自身の `pos` は、次の命令の位置に書き換える。そうしないと、最上位の枠がスタックの上限を超えたときの誤り（`pos[0]` で報告する）が `Run` と違う位置になる（`TestDebugLimitsMidStep` の「top level frame」）。
- **`opStmt` は `builtin` の `default` で扱う**（`case` を足さない）。`debugBuild` が false のビルドでは枝ごと消える。機械に `done` の欄は作らなかった（`run` の戻り値で分かる。`Session` には `done` がある）。
- **`Debug` の戻り値**: セッションは必ず返す。誤りは、最初の文の前で実行が終わったとき（最上位の枠が上限を超えたとき）だけで、`Err()` と同じ。
- **足した試験**: 計画の 7 つに加えて、`TestDebugPaces`（ペーサーを呼ぶ回数が `Run` と同じ）、`TestCircleCodeEqualsLinear`（段階 0、タグなし）、`internal/compiler` の `TestDebugMatchesRunGenerated`（乱数のプログラム 1,000 本のうち型の通る 491 本、1・3・10,000 歩ずつ）。
- **大きさは報告だけ**: `tools/check.sh` は `dist/rista.wasm` の大きさを TinyGo・Go の版と一緒に出すだけで、落とさない。最初は 432,851 + 64 バイト以下を検査にしたが、レビューで外した: 予算はこの ADR が決めないこと（Q1・Q8）で、CI の検査が事実上それを決めてしまう。CI の Go は `1.27.x` でパッチ版が動き、その差や先にマージされたほかの PR で、コードを変えない PR まで落ちる。オーナーが予算を決めたら、マージ基点のビルドとの差を同じ仕事で比べる形を考える。
- **段階 1 のレビューで足したこと**（2026-12-08）: `Step` は終わった後と 0 以下では何もしない（`TestDebugStepAfterDone`）。`Frames(width, most)` は内側の most 個と最上位だけを作り、`Depth()` が全体の数を返す（再帰の深さ 200,000 で 200,001 枠を作っていた。`TestDebugFramesDepth`）。String の表示のエスケープ（決定 6、`TestShow`）。レビューの乱数の試験を `TestDebugScopes` として取り込んだ（どの停止でも、呼び出し元も含めて、各枠の変数の名前がその行で見える名前とちょうど同じ。既定 100 本、`RISTA_DEBUG_SCOPES`）。TinyGo の WASM でペーサーを確かめる `TestDebugPausesDoNotPace`（止めている間に `runtime.GC()` を 2 回ずつ呼んでもヒープが増えない。`Step` から `pacer.Start()` を除くと 16 MB から 264 MB に増えて落ちる）を、ファイルを読まない試験と一緒に `tools/check.sh` で `tinygo test -tags ristadebug` で動かす。`GOOS=js` の `go vet -tags ristadebug` と、タグありの試験の `-timeout 5m`（止まらなくなる変異が 10 分待たずに落ちる）も足した。
- **`Frames` の `v.fn == fn`** は、関数のコードの範囲が重ならないので無くても同じ動き（レビューの変異が生き残る）。範囲が重ならないことを前提にしないための守りとして残した。

計測（2026-12-08、TinyGo 0.45.0、Go 1.27.4、Node 24.23.0）:

| | 前（HEAD 52259bc） | 後 |
|---|---|---|
| `dist/rista.wasm`（TinyGo、タグなし） | 432,851 | 432,821（−30） |
| 標準 Go の WASM（`-trimpath -buildvcs=false`、タグなし） | 3,057,334 | 3,057,459（+125） |
| TinyGo、タグ `ristadebug`（入口はまだ無いので `Session` は入らない） | — | 437,245 |
| `go test -bench`（7 回の最良、µs/op）Loop・Calls・Fib | 456・636・356 | 449・657・349 |
| node `dbg-time.mjs`（7 回の最良を 3 回、その最良、ms）loop・calls・fib・arr | 66・94・40・132 | 65・92・40・130 |

タグなしのビルドの出力は、例・乱数のプログラム 3,000 本・上限に当たるプログラム 7 本の計 3,013 本で、前の CLI と標準出力・標準誤差・終了コードがバイト単位で一致した。

### 段階 2 — WASM の入口

- `cmd/rista-wasm/debug.go`（タグ `ristadebug`）: `ristaDebugStart`・`ristaDebugStartCircle`・`ristaDebugStep`・`ristaDebugStop`。タグの外の stub。
- `scripts/build-wasm.sh` が TinyGo と標準 Go の両方で `dist/rista-debug.wasm` を出す。
- CI で主の WASM の増分を確かめ、node の検査で2つのビルドの歩みを（鍵を並べて）比べる。

### 段階 2 で実装したこと（2026-12-09）

作業報告は [2026-12-09-debug-wasm.md](../work-logs/2026-12-09-debug-wasm.md)。

- **入口**: `cmd/rista-wasm/debug.go`（`js && wasm && ristadebug`）が4つの関数を登録する。`main.go` は `registerDebug()` を呼ぶだけで、タグの外の `debug_off.go` は何も登録しない空の関数。主の TinyGo の WASM はバイト単位で同じになった（`cmp` で確認）。
  - `ristaDebugStart(source[, input[, options]])`・`ristaDebugStartCircle(circle[, input[, options]])`: 引数は `ristaEvaluate`・`ristaEvaluateCircle` と同じ（`options` は `{pack}`）。`input` は文字列か、省略・`undefined`・`null`（入力なし）。それ以外（数など）は `{error}`。最初の文の前で止まる。魔法陣では `linear`（線形の文）も返す。
  - `ristaDebugStep([n])`: 文を最大 n 個進める。n は 1〜1,000,000 の整数（省くと 1）。それ以外（0・負・小数・NaN・Infinity・文字列・null・物）は `{error}`。実行そのものは ADR 0005 の上限で止まる。
  - `ristaDebugStop()`: セッションを捨てる。`{stopped}` は捨てるものがあったか。
  - 結果は `{steps, output, done, error?, pos?, depth?, frames?, linear?}`。`pos` は `{unit, line, col}`（魔法陣では `unit` が区切りの ID、線形では ""）。`frames` は `Session.Frames(80, 16)`（内側の 16 個と最上位。値は 80 文字まで）で、`{func, pos, vars: [{name, type, value}]}`。`depth` は呼び出しの数。止まっている間だけ `pos`・`depth`・`frames` があり、終わると無い。
- **セッションは1つ**（決定 3）: 開始のたびに前のセッションを捨てる。開始に失敗したとき（構文・型の誤り、引数の誤り）もセッションは残らない。セッションが無いときの `ristaDebugStep` は `{error}`。どの誤った呼び出しも panic しない（TinyGo では panic でインスタンスが止まる）。
- **ビルド**: `scripts/build-wasm.sh` が `dist/rista-debug.wasm`（TinyGo、主と同じフラグ + `-tags ristadebug`）と `dist-go/rista-debug.wasm`（標準 Go、`-tags ristadebug`）も作る。`dist` を公開すると、まだ使われない `rista-debug.wasm` も一緒に上がる。
- **検査**: `scripts/check-debug-wasm.mjs` を `tools/check.sh` で動かす。ビルドごとに別のプロセスで、主の WASM が `ristaDebug*` を登録しないこと、デバッグの WASM が 9 本のプログラム（ページの例 5 本、ループの途中の添字の誤り、入力なしの readInt、魔法陣 2 つ）を 1 歩ずつと 7 歩ずつ進めて `ristaEvaluate` と同じ出力・誤りで終わること、誤った呼び出しへの答えを確かめる。親が 2 つのビルドのすべての状態を、物の鍵を並べて比べる（Go の map には順が無い）。大きさと時間は出すだけで検査しない（段階 1 と同じ理由）。
- **計画との違い**: 計画の「CI で主の WASM の増分を確かめる」は、段階 1 のレビューの判断（予算はオーナーが決める。Q1・Q8）に合わせて、大きさを出すだけにした。増分 +0 は作業報告で確かめた。

計測（2026-12-09、TinyGo 0.45.0、Go 1.27.4、Node 24.23.0）:

| | 前（`claude/ci-platforms` の 1939e74） | 後 |
|---|---|---|
| `dist/rista.wasm`（TinyGo、タグなし） | 441,347 | 441,347（+0、バイト単位で同じ） |
| 標準 Go の WASM（`-trimpath -buildvcs=false`、タグなし） | 3,081,359 | 3,081,359（+0） |
| `dist/rista-debug.wasm`（TinyGo） | — | 468,627（主の +27,280） |
| `dist-go/rista-debug.wasm`（標準 Go、既定のビルド） | — | 3,165,867（主の 3,095,080 の +70,787） |

node での `ristaDebugStep` 1 回の時間（足し算のループ、7 回の最良、ms）は作業報告に書いた。TinyGo では 1 歩が約 0.45 ms、10,000 歩が約 0.96 ms。1 歩の時間のほとんどは呼び出しそのものの費用で、何もしない `ristaDebugStop` でも約 0.18 ms かかる（標準 Go は 0.013 ms）。

### 段階 3 — ページ（主の WASM 0 バイト）

- `web/debug/session.mjs`: 遅延読み込み。「続ける」は 1 フレームに 10k 歩ずつ。
- `web/debug/view.mjs`: 欄と、`data-id` による強調。
- `web/debug/locate.mjs` と `parseAt`。`circle.mjs` の区切りに `data-id`。
- `app.mjs` は 220 行の上限なので、つなぐだけ。
- Playwright があるときブラウザの検査。

### 段階 3 で実装したこと（2026-12-09）

作業報告は [2026-12-09-debug-page.md](../work-logs/2026-12-09-debug-page.md)。Go のコードは変えていない。

- **`web/debug/session.mjs`**: ページに1つのセッション（決定 3）。`rista-debug.wasm` は最初の「デバッグ開始」で取得・コンパイルし、それまでは読み込まない（ブラウザの検査で、開始の前に要求が無く、何度開始しても取得は 1 回だけなのを確かめる）。読むのはページと同じ版（`dist` は TinyGo、`dist-go` は標準 Go）の `rista-debug.wasm`。`app.mjs` が自分の位置から URL を渡す。
  - **セッションごとに新しいインスタンス**（試案）: 開始のたびにコンパイル済みのモジュールから新しいインスタンスを作り、実行が終わったとき・「止める」・次の開始で捨てる。WASM の線形メモリは増えるだけなので（ADR 0021）、重い実行の後のメモリをセッションの終わりで返すため。止める前に `ristaDebugStop` も呼ぶ。捨てたインスタンスのメモリが解放されることをブラウザの検査で確かめる（`WeakRef` と `gc()`）。
  - **globalThis の扱い**: デバッグの WASM は主と同じ `ristaEvaluate` などの関数も登録する。`go.run` の直前に globalThis の関数を退避し、直後にデバッグの関数を外して元に戻す（その間に await は無い）。主の `web/wasm.mjs` は自分の `go.run` の直後にしか globalThis を読まないので、混ざらない。デバッグのインスタンスに届くのはセッションの持つ物だけになり、捨てれば解放できる。
  - **「続ける」**は `requestAnimationFrame` ごとに `ristaDebugStep(10000)` を1回呼び、終わるか、一時停止・止める・次の開始まで続ける。続けている間、ボタンは「一時停止」になる（試案）。ループは「続ける」ごとに自分の番号を持ち、一時停止・止める・次の「続ける」で番号が進むと次のフレームで終わる。共有のフラグで守ると、1 フレームの中で一時停止と続けるを押したとき古いループが残り、1 フレームに 20,000 歩以上進んだ（段階 3 のレビューで見つけた）。
- **`web/debug/view.mjs`**: 「ステップ実行」の欄。ボタン（デバッグ開始・1歩・続ける・止める）、位置、歩数、呼び出しと変数（内側が先、最上位が最後。`depth` が枠より多いときは「… 呼び出し n 個を省略」）、ここまでの出力、誤り。プログラムから来る文字はすべて `textContent` で入れる。
  - **対象の選択**（Q4 の試案）: 「コード」（既定）と「魔法陣」を選べる。Q4 は決めず、段階 2 で両方の入口があるので両方を出した。既定をコードにしたのは、利用者が編集するのがテキスト欄で、図はそこから描いたものだから。魔法陣を対象にすると、その時点のコードで図を描き直し、その図（`layout` の結果）を `ristaDebugStartCircle` に渡す。描けないときは開始しない。
  - **コードの位置は文字だけ**（Q5 を決めない）: 「行 3・列 5 「i = i + 1」」の形で、行と列と、その行の文字を出す。テキスト欄の範囲の強調や `ast.Pos` の終わりの位置は足していない（段階 5a・5b）。計画にあった `parseAt`（位置からテキスト欄の場所を求める）は、テキスト欄で強調しないので作っていない。
  - **変更で止める**（試案）: セッションの間にコード・標準入力・言語パック・例が変わると、位置が画面と合わなくなるので、セッションを止めて「コードか入力が変わったので止めました」と出す。「魔法陣データ（JSON）」の実行が図を JSON の魔法陣で描き直したときも、魔法陣のセッションは止める（「魔法陣データを表示したので止めました」。区切りの ID が別のプログラムの図を指すため）。コードのセッションは図を使わないので続ける。`attachDebugger` は描き直しを知らせる `redrawn()` を返し、`app.mjs` の JSON のフォームが描く前に呼ぶ。
- **`web/debug/locate.mjs`**: `pos.unit` から図の要素を探し（`segments`）、今の文に `current` の印を付ける（`highlight`）。位置の文（`where`）、行の文字（`lineText`）、区切りの文字（`segmentText`）。WASM に頼らないので node で試験する（`scripts/check-page.mjs`）。
- **`web/circle.mjs`**: 区切りの点（`anchor`）と文字（`text`）に区切りの ID を `data-id` で付けた。円の `<g>` も `data-id` を持つので、`segments` は点と文字だけを見て、ID はセレクタに入れずに文字列で比べる（JSON の魔法陣の ID が何でも壊れない）。今の区切りが小さい円の中にあるとき、図を自動で拡大はしない（利用者は円をクリックして拡大できる）。
- **`app.mjs`** はつなぐだけ（import 1 行と、`attachDebugger` の呼び出しとその説明の 3 行）。220 行の目安（ADR 0017）を超えていた（226 行）ので、文字の挿入（`inputAt`、`examples.mjs` へ）と魔法陣 JSON の読み取り（`parseCircle`、`circle.mjs` へ）を外に出し、212 行にした。動きは同じ。
- **ブラウザの検査** `scripts/check-debug-browser.mjs`: `scripts/check-browser.sh` が `check-page-browser.mjs` と同じく `dist`・`dist-go` で動かす（Playwright が無ければ「skipped」、`RISTA_REQUIRE_BROWSER=1` なら失敗。CI の「Browser E2E」）。開始前に取得しないこと、コード（例「関数と再帰」）で最初の文の前に止まり、1 歩ずつ位置・歩数・枠（`fact` の再帰が 2 段以上、最上位が最後、変数 `n Int`）が出ること、「続ける」で終わって出力が「実行」と同じこと、魔法陣（例「条件と繰り返し」）で印が区切りから区切りへ動き、位置の ID と印の ID が同じで、出力が「魔法陣から実行」と同じこと、魔法陣のセッションは「魔法陣データを実行」で止まって印が消え、コードのセッションは止まらないこと、長いループの「続ける」が一時停止・再開・止めるで止まり、止めた後に歩数が増えないこと、一時停止と続けるを同じタスクで押しても 1 フレームの歩数が 10,000 以下のこと、5 つのセッションのインスタンスのメモリが解放され主のインスタンスは残ること、コード・標準入力・言語パック・例のそれぞれを変えると止まること、構文の誤りが「診断 — 」で出ること、その後もページの実行が同じ答えを出すこと、ページ・コンソールの誤りが無いこと。サーバーは `scripts/serve-dist.mjs` に分けて2つの検査で共有した。
- **変異で確かめた**: 区切りの `data-id` を外すと印の検査で、デバッグの関数を globalThis に残すとメモリの解放の検査で落ちる。`watch` から標準入力・言語パック・例のどれを外しても、その変更の検査で落ちる。ループの番号を共有のフラグに戻すと 1 フレームの歩数の検査で、`redrawn()` を呼ばないと JSON の検査で落ちる（どちらも直す前に落ちるのを見た）。

### 段階 4 — コレクションとステップオーバー・アウト

- Set・Map を順に歩く。Heap は格納順（並べるのはオーナーが望むときだけ）。ページ送り。
- ステップオーバー・アウトをフレームの深さから。段階 4（一部）で実装した（上）。

### 段階 4（一部）で実装したこと（2026-12-09）

作業報告は [2026-12-09-debug-stepover.md](../work-logs/2026-12-09-debug-stepover.md)。ステップオーバー・アウトだけで、コレクションの中身の表示（Q6）と止まり点（Q7）は作っていない。主の WASM・ふつうの実行のコードは変えていない。

- **意味**: 深さは `Depth()`（進行中の呼び出しの数）。ステップオーバーは、少なくとも 1 文を進め、深さが今以下の文の前で止まるまで（または終わり・誤りまで）進める。ステップアウトは、深さが今より小さい文の前で止まるまで進める。最上位でのステップアウトは終わりまで進める。止まる位置は「1 歩ずつ進めたときの止まる位置のうち、深さが条件に合う最初のもの」とまったく同じ（`TestDebugStepOverFilters` が `examples/*.rist`・`examples/atcoder/*.rist`・ほかの試験のプログラムすべてで、オーバーとアウトの両方を確かめる）。FOR の条件の中の呼び出しは、FOR の見出しで止まった後の 1 歩として飛ばす。呼び出しの中で実行時の誤りが起きれば、そこで終わる（`Run` と同じ誤り）。
  - **比べるのは深さだけで、どの呼び出しかは比べない**: `g(1) + g(2)` の `g(1)` の中でステップオーバーすると、`g(1)` が戻った後に呼び出し元が `g(2)` を呼ぶので、`g(2)` の中（同じ深さ）で止まる。ステップアウトも、呼び出し元に残りの文が無ければ呼び出し元では止まらず、その先で止まる。そこで呼び出し元の呼び出し元が別の呼び出しをすれば、その中（呼び出し元と同じ深さ）で止まる（fib(2) が呼んだ fib(1) からのアウトが、fib(3) の呼んだ fib(1) で止まる）。どちらも `TestDebugStepOverGolden` で固定した。多くのデバッガ（gdb の `next` など）は呼び出しの同一性で比べ、同じ深さの別の呼び出しの中では止まらない。そうするには、深さが同じで `base` も同じ新しい呼び出しを今の呼び出しと見分ける必要があり、機械に呼び出しの通し番号などを持たせる（実行ループを変える。決定 2）ことになるので、この段階ではしなかった。ボタンの説明（`title`）と Go のコメントはこの意味で書いた（レビューで、「呼び出した関数の中では止まりません」「戻った先の文まで」という説明が動きと合わないと指摘されて直した）。同一性で比べるかはオーナーの問い 2 に足した。
- **Go の API**（`internal/interp/debug_over.go`、タグ `ristadebug`）: `StepOver(max) bool`・`StepOut(max) bool`・`StepTo(depth, max) bool`。`StepOver` は `StepTo(Depth(), max)`、`StepOut` は `StepTo(Depth()-1, max)`。どれも最大 `max` 文までで、着かなかったら `false` を返す（そのときは、より深い呼び出しの中で止まっている）。終わった後は何もせず `true`、`max` が 1 未満なら何もせず `false`。ペーサーは呼び出しごとに 1 回 `Start()` する（`Step` と同じ）。
- **深さの追い方**（実行ループは変えない。決定 2）: 1 文ずつ `run(1)` で進め、止まるたびに深さを比べる。`Depth()` はフレームを全部たどるので、深い再帰では文ごとに呼ぶと遅い（深さ × 文数）。そこで、呼び出しの最初に各フレームの `base` の列を 1 回だけ作り、1 文ごとに今の `base` と、その下にある呼び出し元の `base` から列を直す（`follow`）。2 つの停止の間に、戻りはいくつでも起こるが、新しく入る呼び出しは高々 1 つ（文のある関数のコードは `opStmt` から始まり、文の無い関数はすぐ戻る）なので、今のフレームは「列にあってまだ続いているフレーム」か「その1つが呼んだ新しい呼び出し」のどちらか。戻ったフレームと同じ `base` に別の呼び出し元から新しい呼び出しが来る場合は、呼び出し元の `base` で見分ける（`TestDebugFollowDeep` がこの場合を作り、確かめないと落ちることを変異で見た）。予想に合わないときは全部たどり直す。試験では、すべての停止で列の深さが `Depth()` と同じことを確かめる。
- **WASM**（`cmd/rista-wasm/debug_over.go`）: `ristaDebugStepOver([n])`・`ristaDebugStepOut([n])`。`n` の検査は `ristaDebugStep` と同じ（1〜1,000,000 の整数、ほかは `{error}`、セッションが無ければ `{error}`）。省いたときは 10,000（試案。ページの「続ける」の 1 フレームと同じ。`ristaDebugStep` は 1）。結果は `ristaDebugStep` と同じ形に `reached` を足す（`n` 文で着かなかったら `false`）。
  - **途中のステップオーバー・アウトを続ける**（試案）: `reached` が `false` のとき、目標の深さを WASM の側に覚えておき、次の同じ種類の呼び出しはその深さへ続ける。「1歩」・もう一方の種類・開始・止めるで忘れる。ページは 1 フレームに 10,000 文ずつ分けて進めるので、分けた呼び出しが同じ目標へ向かう必要がある。Go のコアは状態を持たず、続けるのは `StepTo` で同じ深さを渡すだけ。引数で深さを渡す形は、入口の引数を `ristaDebugStep` とそろえるため選ばなかった。
- **ページ**（`web/debug/session.mjs`・`view.mjs`、`index.html`）: 「ステップオーバー」「ステップアウト」のボタン。「続ける」と同じく `requestAnimationFrame` ごとに 10,000 文を 1 回呼び、ループごとの番号で古いループを終わらせる。着くか、終わるか、一時停止・止める・次の開始で終わる。進めている間は「続ける」が「一時停止」になり、どの進め方も止める（試案。ボタンを 1 つにした）。オーバー・アウトのボタンは止まっているときだけ押せる。途中で一時停止したときは「ステップの途中で止まっています（n 歩）。同じボタンで続きを進めます」と出す。
- **検査**: `scripts/check-debug-wasm.mjs` が、両方のビルドで、ページの例 5 本と 2 本（ループの途中の添字の誤り、入力なしの readInt）のすべての停止からオーバー・アウトし、1 歩ずつの停止を深さで絞ったものと同じことと、1 文ずつに分けて続けても同じ所に着くことを確かめ、2 つのビルドの状態を比べる。引数の誤り、最上位のアウト、終わった後、途中から続けることと「1歩」・もう一方で忘れることも確かめる。`scripts/check-debug-browser.mjs`（`dist`・`dist-go`）は、深さ 30,000 の再帰で 1 フレーム 10,000 文以下、一時停止と同じボタンでの続き、再帰の 1 段からのアウト、最上位のアウトで終わること、オーバーの途中の「止める」を確かめる。

計測（2026-12-09、TinyGo 0.45.0、Go 1.27.4、Node 24.23.0）:

| | 前（`claude/stack-note` の 8599596） | 後 |
|---|---|---|
| `dist/rista.wasm`（TinyGo） | 441,347 | 441,347（`cmp` で同じ） |
| 標準 Go の WASM（`-trimpath -buildvcs=false`） | 3,081,359 | 3,081,359（`cmp` で同じ） |
| `dist/rista-debug.wasm`（TinyGo） | 468,883 | 473,920（+5,037） |
| `dist-go/rista-debug.wasm`（標準 Go、既定のビルド） | 3,166,475 | 3,176,978（+10,503） |

node での 1 回の呼び出し（7 回の最良、ms、TinyGo・標準 Go）: ループの `ristaDebugStep(10000)` 0.98・0.79、関数の中のループの `ristaDebugStepOver(10000)` 2.65・1.53、深さ 100,000 の再帰の中で `ristaDebugStep(10000)` 8.87・5.11、`ristaDebugStepOut(10000)` 13.56・8.79。再帰の中では、どの呼び出しも結果の `depth`・`frames` を作るためにフレームを全部たどる（段階 2 からの費用）。オーバー・アウトは 1 文ごとに機械に入り直すので、`Step` の 2〜3 倍かかる。

### 段階 5 — 任意。それぞれオーナーの判断のあと

- 5a. テキスト欄で強調するための木の位置（TinyGo +1.6 KB、計測）。
- 5b. `ast.Pos` に終わりの位置。
- 5c. 最初からやり直す戻りが遅すぎるときの、記録による巻き戻し。
- 5d. 認識の結果を確かめる関門（Phase 6 の認識側）。

各 PR は AGENTS.md に従い `TODO.md` と作業報告を更新する。

## 選択肢

| | minimal（再開できる機械） | trace-first（記録して再生） | spatial（図を先に） | 合わせた案（提案） |
|---|---|---|---|---|
| 学ぶ人への有用さ | 前へ進むだけ。Heap・Set・Map は大きさだけ。線形のみ（6） | 巻き戻し、オーバー・アウト（8） | 空間の言語にもっとも合う（9） | minimal のコア + spatial の図 + 最初からの戻り |
| WASM / TinyGo | 主に入れると +15,006 バイト（5） | タグの外 +43 バイト（9） | S1 は 0 バイト（9） | 主は +64 バイト以下、別の WASM |
| 上限と決定性 | 保つ（9） | 決定性が新しい約束。アドレスで再現しない（7） | 8 | 再現性を問いとして明示（Q3） |
| 試験のしやすさ | 8 | 8 | 9 | 段階 1 の試験 |
| 少しずつ取り込めるか | 8 | 形式・JS の復号・2つ目の WASM・窓が一度に来る（5） | 8 | 段階 0〜5 |
| 今のコードとの合い方 | ループは同等の速さ（9） | `run` の中の `case opStep` で 15〜25% 遅い（5） | コアの API を決めていない（7） | `builtin` を通す |
| 未決定の仕様の尊重 | 7 | 6 | ADR 0017 を決まりとして扱う（5） | 提案を決まりとして扱わない |
| 合計 /70 | 52 | 48 | 55 | — |

止める場所の選択肢:

| | `run` の switch に case | `builtin` を通す（提案） | 命令ごとに戻る |
|---|---|---|---|
| ループの速さ | 15〜25% 遅い（計測） | 同等（計測） | 大きく遅い（未計測） |
| 欠点 | ふつうの実行も遅くなる | 止めの印を誤りの形で返すのは珍しい | 命令を足すたびに直す |

## 欠点

- 止めを内部の誤り（`pauseMsg`）で返すのは珍しい形で、外に漏れないことを試験で縛る必要がある。
- 戻るステップは最初からやり直すので、長い実行では遅い。実行の再現性という新しい約束に頼る。
- デバッグの WASM は別に読み込むので、初めて使うときに待ちと通信が増える。標準 Go の版にも入れると2つのビルドを保つ手間が増える。
- 段階 1 では Heap・Set・Map は大きさしか見えない。
- 文ごとに止まるので、式の途中は見えない。テキスト欄の範囲の強調は段階 5 まで無い。
- `TestStackBalance` に、タグによる例外が入る。

## 見直し条件

- オーナーが下の判断をしたとき（この ADR を書き直す）。
- ADR 0016 Q11・ADR 0017 決定 1・決定 5 の扱いが決まったとき。
- 時刻・乱数・アドレスで変わる動きを言語に入れるとき（戻るステップを作り直す）。
- 最初からやり直す戻りが、学習用の大きさのプログラムで遅いと分かったとき（段階 5c）。
- `builtin` を通す形がループの速さに響くと分かったとき、または TinyGo の更新で case の費用が変わったとき。
- 認識（写真・手書き）が ID の形を変えるとき。

## オーナーに決めてほしいこと

1. WASM の予算: デバッガを遅延読み込みの別 `rista-debug.wasm` にする（提案）か、主の WASM に入れるか。計測: trace-first は別の WASM で TinyGo 約 +22,104 バイト・主に +43 バイト。minimal を主に入れると TinyGo +15,006 バイト（標準 Go +43,944 バイト）。標準 Go のビルドにも同じ動きで入れるか。
2. ステップの単位: 文で、FOR は毎回の繰り返しで見出しに止まる（提案）でよいか。ステップオーバー・アウトは段階 4 でよいか。オーバー・アウトは深さだけで比べ、同じ深さの別の呼び出しの中で止まることがある（段階 4（一部）の「意味」）。これでよいか、それとも実行ループに手を入れて呼び出しの同一性で比べるか。
3. 再現性: 実行の再現性（時刻・乱数・アドレスで変わる動きを持たない）を言語の約束にしてよいか。最初からの戻りと後の記録はこれに頼る。
4. 最初の対象: 図の実行（区切りの ID、spatial の提案）か、線形のコードか、段階 2 から両方か。ADR 0017 決定 1（幾何が正本）を認めるかによる。
5. テキスト欄の強調: 木の位置のための TinyGo +1.6 KB・標準 Go +7 KB を認めるか。範囲を強調するため `ast.Pos` に終わりの位置を足すか。
6. コレクション: Heap は格納順か並べた順か。Set・Map の1ページの大きさ。配列に同一性のための int32 の通し番号を足してよいか（配列は今 64 バイトのうち 60 を使う）。
7. 止まり点と通過回数: 止まり点をページの状態だけに要素 ID を鍵にして持つか。デバッグでは通過回数を許すか。
8. 提案の受け入れ: ADR 0016 の +15 KB の目安と ADR 0017 決定 5（+0 バイト）を拘束力のある決まりにするか。試作はどれも提案を決まりとして扱っていた。

## 確かめていないこと

- ブラウザでの動きは、段階 3 の検査で Chromium だけを確かめた（Firefox・Safari、画面の読み上げ、スマートフォンの幅は確かめていない）。
- 最初からやり直す戻りが、大きいプログラムでどれくらい遅いか。
- 段階 1 のコアの大きさと速さ、段階 2 のデバッグ用の WASM の大きさと node での 1 歩・10,000 歩の速さは測った。ブラウザでの速さは段階 3 の作業報告に一度だけ測った値がある（1 台、Chromium のヘッドレス）。デバッグ用の TinyGo の WASM のスタックの使い方は測っていない（`ristastack` との組み合わせのビルドが無い。解析は主と同じで、実行は再帰しない）。
- TinyGo のビルドでのデバッグの試験は、ファイルを読まないものだけを動かす（`tools/check.sh`）。例を読む試験は WASM にファイルが無いので動かない。
- ステップオーバー・アウトを魔法陣で動かす検査は無い（Go の試験と node の検査は線形のコードだけ。魔法陣は同じ命令に下りる: `TestDebugCircleEqualsLinear`）。遅い端末で、オーバー・アウトの 10,000 文が 1 フレームに収まるかも測っていない。
- 命令ごとに戻る案の速さ。
- 認識（写真・手書き）との ID の対応。
- Private Vault は参照していない。
