# 2026-12-14 `INTERFACE`（ADR 0024 の段階 4）

- 実測日時: 作業の開始の時刻は記録しなかった。全体の検査は 13:44:53Z〜13:58:07Z、この報告を書いたのは 13:58Z すぎ（どれも `date -u`）
- ブランチ: `claude/class-interface`（`claude/record-table` の上）。ADR 0024 は `claude/classes-adr` にあり、このブランチにはないので ADR への追記はしていない

## 目的

ADR 0024（採用）の段階 4「`INTERFACE`」を、構文・言語パック・型検査・インタプリタ・C++ 生成・魔法陣（断る）・ステップ実行・整形の全部に入れる。オーナーの決定: D0024-5（構造的に満たす。`IMPLEMENTS` は書かない）、D0024-6（戻す変換・型による分岐はない）、D0024-9（`==` は同一性）、D0024-13（新フサルクの `INTERFACE` は viðmót ᚢᛁᚦᛘᚢᛏ、ラテン文字は造語）。

## 変えたこと

- 字句・言語パック（コミット 1）: `lexicon.MInterface`、`syntax.KwInterface`。`packs/latin.tsv` に `INTERFACE`（coined、adopted）、`packs/younger.tsv` に ᚢᛁᚦᛘᚢᛏ（uiþmut、adopted）。`go generate ./internal/lexicon` で表を作り直し、ADR 0016 の段階 4 の文書に採用を書いた。
- AST（`internal/ast/iface.go`）: `InterfaceDecl`、型の番号（オブジェクトの種類 3 の番号の最下位ビットが 0 ならクラス、1 なら interface）、`SameSignature`・`Satisfies`。`MaxInterfaces` = `MaxClasses` = 4,095。
- 構文（`internal/syntax/iface.go`、`class.go`）: `INTERFACE 名前 { FUNC m(...) T᛬ ... }`。クラスと一緒に番号を振り、名前の重なり（クラス・interface・STRUCT）を 1 か所（`declareObject`）で調べる。`funcHead` を `funcDecl` から分け、本体のない形を読む。整形は本体のない `FUNC` のあとに `᛬`。
- 型検査（`internal/check/iface.go`）: interface をクラスより先に登録し、変換は `assignable(from, to)` 1 つだけが決める。変換の書かれる 14 の場所（`VAR`・代入・引数・メソッドの引数・組み込み関数の引数・`RETURN`・欄への代入・オブジェクトを作るときの欄・配列と `Map` の要素への代入・`push`・配列リテラル（入れ子も））がこれを呼び、満たさない理由（ないメソッド・形の違うメソッド・戻す変換・interface から interface）を誤りの文に足す。満たしたクラスと interface の組は `Info.Impls` に記録する。`Error` と `errorf` を `errors.go` に分けた。
- インタプリタ（`internal/interp/iface.go`）: interface の値はオブジェクトそのもの。命令 `opCallIface` は呼び出しの場所（interface と何番目のメソッドか）と受け手のクラスの番号から関数の番号を表で引き、`opCall` に続く。表はプログラムごとで、最初の interface の呼び出しで作る（大域の状態はない）。`NIL` の検査は段階 2 の `opCheckNil`。関数とメソッドに番号を振る所を `compile_decls.go` に分けた（compile.go は 325 → 305 行）。
- C++（`internal/cppgen/iface.go`）: interface ごとに抽象 `struct i_名前`（純粋仮想 `f_名前`、protected の既定のデストラクタ）と `using o_名前 = i_名前*`。変換の書かれたクラスが `struct c_名前 final : i_A, i_B` と派生し、集成体でなくなるので構築子を出す。interface のメソッドを実装するメソッドの引数は値の型も `const&` で受け（実装どうしの形をそろえる）、本体が引数に代入するときだけ入口で写す。置き場（`std::deque`）と予算の数え方は変わらない。
- ステップ実行: interface の変数は今のクラスで `Rect{…}`、フレームは `Rect.area`。
- 魔法陣: 「a magic circle cannot hold an INTERFACE yet; write the program in the linear notation (ADR 0024)」。`circle_equiv_test.go` と `scripts/check-circle-invariance.mjs` は `INTERFACE` の例を飛ばす。
- 例: `examples/atcoder/segtree_monoid.rist`（演算を `INTERFACE Monoid` で渡すセグメント木、入出力は segtree_rmq と同じ）。`TestAtCoderMax` の表、`docs/atcoder-gaps.md` の G-1 の表（19 行）、`examples/atcoder/README.md`、`cppspeed_class_test.go` に足した。上限を外すと、演算ごとの interface の呼び出しが呼び出し回数の上限（22:31）に先に届く。
- 仕様: `specification/language-spec.md` に「`INTERFACE`（段階 4）」の節。TODO の行を更新。

## 試験

- ゴールデン（C++ つき）: `iface_shapes`（3 つのクラス、配列・戻り値・`NIL`・入れ子の配列リテラル・`fill`）、`iface_places`（変換の場所ごと）、`iface_nil_call`（`NIL` の受け手、9:11、引数の副作用が先）、`iface_identity`（`==`・`!=`）。
- `internal/compiler/iface_test.go`: 変換の 14 の場所の否定（文は完全一致）と、同じ場所で満たすクラスが通ること。そのほかの誤り約 40 例（形の違い、クラスと interface の比較、戻す変換、欄、ないメソッド、出力、`copy`、順序、`Heap`・`Set`・`Map`、`STRUCT` の欄、名前の重なり、本体のあるメソッド、一番外側以外）。整形の往復とラテン文字 → 新フサルク → ラテン文字。呼び出しの上限・スタックの上限・受け手 → 引数 → `NIL` の順。4,095 個の上限。どのクラスが仮想関数表を持つか。
- `iface_debug_test.go`（`ristadebug`）: フレームの名前と interface の変数の表示。`vm_test.go` のスタックの釣り合い、`internal/syntax/testdata/pack-sources/interfaces.rist`（パック間の同値）、`spatial/class_test.go` の `TestTreeInterface`。
- 検査の途中で、`-tags ristadebug` の `TestDebugPaces`・`TestDebugMatchesRun` が「a frame returns after instruction 15, which is no call」で落ちた。試験の補助 `checkFrames` が呼び出しの命令を `opCall` だけと見ていたため（実装の `walk` は命令を見ないので影響なし）。`opCallIface` も呼び出しと見るよう直した。

## WASM の大きさ（TinyGo 0.45.0、go1.27.4、`-opt z -no-debug`）

- `dist/rista.wasm`: 535,061 → 557,026 バイト（+21,965、+4.1%）。
- `dist/rista-debug.wasm`: 571,093 → 593,136 バイト（+22,043）。
- 変更前は `git stash` した同じ木で測った値、変更後は `sh tools/check.sh` の出した値。最初の実装は約 +26 KB で、`slices` の総称関数をやめる、満たすかどうかの memo を `Info.Impls` で兼ねる、理由の文で形を書き出さない、interface の呼び出しを段階 2 のメソッドの呼び出しの道に合流させる、`declareObject`・`tooMany` をまとめる、`errorf` をインライン展開されない形にする、で減らした。増えた分のおよその内訳: check 約 8 KB（新しい誤りの文、`declareInterfaces`、`assignable`、`why`）、syntax 約 3 KB（`interfaceDecl`、`funcHead`、`declareObject`）、interp 約 2 KB、ast 約 1 KB。

## 理由と選ばなかった案

- 変換の書かれた組だけを記録する: C++ の基底と仮想関数表、インタプリタの表がプログラムの文の量で抑えられる。満たすクラス全部を組にする案は、クラス × interface の数だけ表が増える。欠点: 満たしていても一度も変換されないクラスは基底を持たない（意味は変わらない。ADR の「満たす」とは実装の上でだけ違う）。
- interface の値をオブジェクトそのものに: インタプリタの値の形を変えずに済み、`==` の同一性もそのまま。値に表への参照を持たせる案（Go の iface）は値が大きくなる。
- C++ は仮想関数: 読み手に C++ のクラスの形そのままで、速さも十分。関数の表を手で書く案は生成コードが読みにくい。
- 引数を `const&` にそろえる: 実装ごとに値渡しと参照渡しが分かれると、同じ純粋仮想関数を上書きできない。

## ファイルの長さ

- `internal/check/check.go` 345 → 339 行（前から 300 行を超えている。誤りの型を `errors.go` に分けて少し減らした）。`internal/cppgen/cppgen.go` 325 → 326 行、`internal/interp/vm.go` 304 → 307 行（命令の switch を 1 か所に置くため分けない）、`internal/interp/compile.go` 325 → 305 行（番号付けを分けた）。新しいファイルはどれも 250 行以下。

## 確かめたこと

- `gofmt -l .` 空、`go vet ./...` 通過、`go test ./...` 全部通過。
- `CGO_ENABLED=1 go test -race -tags ristadebug ./internal/...`（13:49:08〜13:51:30Z、上の試験の補助を直した後）: exit 0（16 パッケージ ok）。直す前の 1 回目（13:45:07〜13:47:40Z）は interp が上の 2 つの試験で落ちた。
- `sh scripts/check-cpp.sh`（g++ 13.3）: exit 0。C++ のゴールデン 119、例 29、魔法陣 5。
- `CXX=clang++ sh scripts/check-cpp.sh`（clang 18.1.3）: exit 0。同じ数。
- `RISTA_CPP_DIFF=200 go test -run TestCPPDifferential ./internal/compiler`（13:51:38〜13:53:12Z）: ok（93 秒）。乱数のプログラムの生成器はクラスも interface も作らないので、この試験では interface を確かめていない。
- `sh tools/check.sh`（13:53:17〜13:58:07Z）: exit 0（1 回目で通過。`check-debug-browser.mjs` の揺れは出なかった）。
- `RISTA_ATCODER_MAX=1`・`next`・`nolimits` の `TestAtCoderMax`、`RISTA_CPP_DIFF=1` の `TestCPPSpeedClasses`: 通過（segtree_monoid の生成 C++ は関数版と同じくらいの速さ。測るたびに揺れる）。

## 確かめていないこと

- macOS・Windows・arm64 の CI（CI で確かめる）。Firefox・Safari での表示。
- ルーン学者の審査（ᚢᛁᚦᛘᚢᛏ）。
- ADR 0024 本体への追記（別ブランチにあるため）。
- 乱数の差分試験での interface（生成器が未対応）。
- ステップ実行で欄の中身を見せること（まだ `Rect{…}` だけ）。

## Vault

この環境には共通知識 Vault がないので参照も更新もしていない。

## 次に

- 魔法陣のクラスと interface（段階 5）、段階 3 の `STRUCT` のメソッド（任意）、乱数の差分試験の生成器にクラスと interface を足す。
- 最初のファイル: `internal/check/iface.go`、コマンド: `go test ./internal/compiler -run 'TestInterface|TestGolden'`。

## レビュー対応（2026-12-14 14:11〜14:30Z、`date -u`）

2 つのレビュー（型検査の健全性、インタプリタと生成 C++ の一致）の指摘を確かめた。健全性の穴は報告されず、こちらでも見つからなかった。どの不具合も先に落ちる試験を書いてから直した（`internal/compiler/iface_review_test.go`。直す前は 4 つの試験がすべて落ちた）。

- **欄のないクラスを、メソッドのない interface にだけ変えると、clang で生成 C++ が通らない（本当の不具合、中）。** 仮想関数がないので `struct c_A final : i_E {}` は集成体のままで、`T{}` が基底 `i_E` を外から初期化する。基底のデストラクタは protected なので clang は断る（GCC は通す）。直し方: 基底を持つクラスには、欄がなくても `c_A() {}` を必ず出す（`internal/cppgen/iface.go` の `constructor`）。試験 `TestInterfaceEmptyNoFields`、ゴールデン `iface_empty`（g++ と clang++ の両方で `-Werror` 付きで通り、出力も同じ）。レビューの t1・t7 も両方のコンパイラで通り、インタプリタと同じ出力になった。
- **置き場所が型を決めない配列リテラルで、変換が要素の順で変わる（本当の不具合、小）。** `[x᛫ Sq(2)]`（`x` は `Shape`）は `[]Shape` として通り、`[Sq(2)᛫ x]` は断られていた。仕様は「置き場所が型を決める所だけで変換する」なので、置き場所のヒントが interface でないときは要素を `ast.Assignable` で比べるようにした（`internal/check/array.go`）。どちらの順でも「array element N is ..., but the first element is ...」になる。`VAR a []Shape = [...]` では 3 通りとも通る。試験 `TestInterfaceLiteralNoPlace`。仕様に一文を足した。
- **`get` の既定値の配列リテラルに置き場所の型が届かない（本当の不具合、小）。** 仕様は `get` の既定値を変換の場所に挙げているのに、`builtinCall` が `c.expr` で調べていた。`Map` の値の型を置き場所として `exprAs` で調べるようにした（`internal/check/builtin.go`）。`[Sq(1)]` が `[]Shape`、`Map[Int][]Sq` の既定値 `[NIL᛫ NIL]` も通る（後者は段階 1 からあった穴）。試験 `TestInterfaceGetDefaultLiteral`。
- **INTERFACE のメソッドの引数名を、使われている名前と比べていない（本当の不具合、小）。** 本体がないので害はないが、関数・クラスのメソッドの規則と違っていた。関数の登録の後に通る文の検査で、`funcBody` と同じく関数名・組み込み関数名・`STRUCT`・`CLASS`・`INTERFACE` の名前を断るようにした（`internal/check/iface.go` の `ifaceParams`）。試験 `TestInterfaceParamNames`。
- **メソッドの中の `o == SELF`（`o` は interface）が断られる（不具合ではない）。** D0024-9 は「`==` は同一性」と答え済みで、ADR 0024 は多重継承でポインタがずれるため「クラスと interface をまたいだ比較は MVP では禁じる」としている。仕様どおり。回避は `VAR me I = SELF᛬`。

確かめたこと（14:12〜14:30Z）:

- `gofmt -l .` 空、`go vet ./...` 通過、`go test ./...` exit 0。
- `CGO_ENABLED=1 go test -race ./internal/...`（14:12:03〜14:14:19Z）: exit 0。
- `sh scripts/check-cpp.sh`（14:19:39〜14:22:22Z、g++ 13.3）: exit 0。ゴールデン 120、例 29、魔法陣 5。
- `CXX=clang++ sh scripts/check-cpp.sh`（〜14:24:48Z、clang 18.1.3）: exit 0。同じ数。
- `sh tools/check.sh`（14:24:48〜14:29:57Z）: exit 0、1 回目で通過（揺れは出なかった）。`dist/rista.wasm` 557,649 バイト（前の 557,026 から +623）。

確かめていないこと: macOS（Apple clang）・Windows・arm64 の CI、乱数の差分試験での interface。`internal/check/check.go` は 339 → 341 行（前から 300 行超え）。

Vault: この環境にないので参照も更新もしていない。

次に: `go test ./internal/compiler -run 'TestInterface|TestGolden'`、最初のファイルは `internal/check/iface.go`。
