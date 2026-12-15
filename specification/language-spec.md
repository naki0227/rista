# Rista 言語仕様 v0.1 Draft

## 合意した方向
名称 Rista、拡張子 .rist。古フサルクを標準とし新フサルクも対応する。語彙も時代に応じて変える。Go風の簡潔な構文、静的型付け、オブジェクト指向、C++出力。魔法陣の幾何学による記述、円の層によるネスト、円周上の反復。手書き・写真・専用エディタ、実行位置の視覚化を目指す。結合ルーンは上級者向け。数詞の歴史的な単語化には教育的価値があるが長さの問題もあり最終記法は未決定。

## 草案（未採用）
- 標準型候補: Int, Bool, String, Float, Rune, UInt, Void, Option[T], [N]T, []T, Map[K]V, Set[T]。
- 予約語の内部名: VAR CONST FUNC RETURN IF ELSE FOR RANGE BREAK CONTINUE SWITCH CASE DEFAULT CLASS NEW INIT SELF SUPER EXTENDS INTERFACE IMPLEMENTS PUBLIC PRIVATE PROTECTED STATIC OVERRIDE IMPORT EXPORT MODULE TRUE FALSE。正式なルーン語は未定。
- 代入 =、型推論宣言 :=、比較 == != < > <= >=、論理 && || !、四則 + - * / %、更新 ++ --、複合代入 += -= *= /= %=。手書きでの記号衝突を確認する。矢印による代入は保留。
- ᛫ を項目区切り、᛬ を文区切り、᛭ を円周の開始点とする案。通常の括弧 () {} [] は線形形式での候補。
- 数値の暫定検証はアラビア数字で行う案。歴史数詞・ローマ数字・ルーン16進の採否は別途判断。False/0/Noneは区別する。
- クラス、インスタンス、カプセル化、インターフェース、継承、多態性を最終的な対象とする。Goそのものと互換にはしない。

## 最小の縦切り（提案）
型付き整数、変数、加算、print、関数、簡単な反復、同じASTに下がる小さな魔法陣を対象とする。成功条件: 同じ意味が同じ型検査・出力結果となり、C++をコンパイル・実行できること。次に配列・クラスを追加し、手書き認識を段階的に検証する。

## 未確定
メモリ管理、コピー/参照、整数境界、文字列、例外/Result、ジェネリクス、並行性、モジュール、識別子規則、数詞、図形規則、実装スタック、ライセンス、.ristの具体的な保存形式。Go・C++20は候補。

## クラス（`CLASS`）と `NIL`（段階 1: 欄だけ）

[ADR 0024](../docs/adr/0024-classes.md)（採用 2026-12-14）の段階 1 を実装した。メソッドと `SELF` は段階 2（下の節）、`INTERFACE` は段階 4（下の節）。

```
CLASS Node {
    val Int᛬
    next Node᛬
}
VAR head Node᛬
head = Node(1᛫ head)᛬
p := head᛬
p.val = 2᛬
print(head.val)᛬
print(p == head && head.next == NIL)
```

- `CLASS 名前 { 欄 型᛬ ... }` は一番外側にだけ書く。名前は宣言より前から使え（自分や互いを指す欄を書ける）、欄のない `CLASS E {}` も書ける。欄の型は Int・Bool・String・Float・レコード・クラス・配列・`Heap`・`Set`・`Map`。
- `名前(値᛫ ...)` は欄の順に全部の値を並べて新しいオブジェクトを作る。`VAR x 名前` と、オブジェクトの欄・配列の要素の 0 値は `NIL`。
- 参照: 代入・引数・戻り値・配列の要素・`Map` の値はオブジェクトを共有する。`o.x = v` は同じオブジェクトを指すすべての名前から見える。`f().x = v`・`a[i].x = v`・`o.p.x = v`（`p` がレコードなら `o` の欄のレコードだけを変える）も書ける。オブジェクトから読んだレコードは写しで、`p := o.p᛬ o.p.x = 9᛬` のあとも `p.x` は変わらない。
- `copy` は配列・`Map` を写してもオブジェクトは共有したまま。`fill(n᛫ o)` は同じ 1 つのオブジェクトで埋める。`copy(o)` は型エラー。
- `NIL` は型を持たない。クラスの型が決まる所（`VAR`・代入・引数・戻り値・`==`）にだけ書ける。`x := NIL` は型エラー「NIL needs a type」。配列リテラルの要素の型は `NIL`（と `NIL` だけの配列リテラル）でない最初の要素の型で、要素が全部そうなら置き場所の型（`VAR a []C = [NIL]`・代入・引数・戻り値・`push`・外側の配列リテラル）から決まる。`x := [NIL]` は同じ型エラー。
- `==`・`!=` は同じクラスどうしか `NIL` との比較で、同じオブジェクトかどうか（同一性）を比べる。
- 書けないもの（型エラー）: `print`・`write`・`toString`（欄を出すよう案内する）、`<` などの順序、`sort`、`Heap[C]`・`Set[C]`・`Map[C]V`、`STRUCT` の欄にクラス（レコードは値だけを持つ）。クラスの名前は変数・引数・関数・レコードの名前に使えない。魔法陣では中心に `CLASS 名前` を書いた円で描く（[spatial-grammar.md](spatial-grammar.md)）。
- `NIL` の欄を読む・書くと、その位置で実行時エラー「the object is NIL」（インタプリタと生成 C++ で同じ文と位置）。
- 上限: インタプリタは 1 つのオブジェクトを 8 + 欄の数の要素として配列と同じ上限（1 回の実行で 16,777,216 要素）に数える。生成 C++ もオブジェクトと配列・Heap・Set・Map を1つのカウンタでインタプリタと同じ所・同じ数で数え、同じ上限・同じ位置・同じ誤りの文で止まる（D0024-17 (b)、[ADR 0008 の追記](../docs/adr/0008-arrays.md)）。
- 予約語: ラテン文字のパックでは `CLASS`・`NIL`（採用）。新フサルクのパックでは `CLASS` が `ᚴᚢᚾ`（kyn「種類、種」）、`NIL` が `ᛁᚴᛁ`（ekki「何もない」）（採用 2026-12-14、D0024-13。出典と衝突の検査は [ADR 0016 段階 4 の追記](../docs/adr/0016-stage4-spelling.md)）。言語パックの採否の値 `pending` は綴りを空にした行で、最初のパック（ラテン文字）には書けない。`pending` の語を含むプログラムをそのパックへ変換すると「has no spelling there yet」と断る（今は `pending` の行はない）。
- 実装: インタプリタではオブジェクトを欄の配列で持つ（型の表は名前で引く。ADR の正準の綴りではなく名前を鍵にした）。C++ ではクラスごとの `struct c_名前`・`using o_名前 = c_名前*`、クラスごとの `std::deque` の置き場に作り、プログラムの終わりにまとめて解放する。深い鎖（10^6 個）も再帰なしで解放する。
- ステップ実行では `NIL` か `名前{…}` と表示する（欄の中身はまだ見せない）。

## メソッドと `SELF`（段階 2）

ADR 0024 の段階 2（決定 2・4・6・8・9・11・12）を実装した。

```
CLASS UF {
    par []Int᛬
    FUNC find(x Int) Int {
        IF SELF.par[x] < 0 { RETURN x }᛬
        r := SELF.find(SELF.par[x])᛬
        SELF.par[x] = r᛬
        RETURN r᛬
    }
    FUNC unite(a Int᛫ b Int) {
        a = SELF.find(a)᛬
        b = SELF.find(b)᛬
        IF a != b { SELF.par[b] = a }
    }
}
u := UF(fill(5᛫ -1))᛬
u.unite(0᛫ 1)᛬
print(u.find(1) == u.find(0))
```

- メソッドは `CLASS` の本体に、欄のあとに `FUNC 名前(引数) 型 { ... }` で書く（欄をメソッドのあとに書くと構文エラー）。メソッドのあとの `᛬` は書いても書かなくてもよい。整形は欄、メソッドの順に書いたとおりに出す。
- 名前はクラスごとに一意で、そのクラスの欄と同じ名前は使えない。いつも `x.m(...)`・`SELF.m(...)` と修飾して呼ぶので、組み込み関数（`push`・`find`・`len` など）や一番外側の関数と同じ名前でもよい。
- `x.m(引数)` は式にも文にもなる（値を使わない呼び出しは文にできる。値のないメソッドを式に使うと型エラー「N.m(...) has no value」）。受け手はクラスの型の任意の式（`a[i].m()`・`f().m()`・`o.next.m()`・`x.m().n()`）。メソッド呼び出しの結果には代入できない。
- `SELF` は受け手で、メソッドの本体の中だけで使える（外では型エラー）。代入できない（`SELF = x`・`SELF := x` は構文エラー）。引数・変数の名前にもならない（予約語）。呼ぶ側で `NIL` を検査するので、メソッドの中で `SELF` は `NIL` にならない。
- メソッドの本体は関数と同じく、自分の引数・`SELF`・一番外側の関数だけを見る。欄は `SELF.f` でだけ読み書きし（暗黙の欄のスコープはない）、修飾しない呼び出し `g()` は一番外側の関数を指す（同じ名前のメソッドがあると、`SELF.g(...)` と書くよう案内する）。一番外側の変数は見えない。
- 最上位の `CONST`（G-11）をメソッドから見えるようにすること（D0024-16、採用）は、`CONST` がまだ言語にないので実装していない。`CONST` を入れるときに、関数と同じくメソッドの中から見えるようにする。
- 評価順（D0024-14）: 受け手、引数を左から右、受け手の `NIL` の検査、呼び出しの順。`NIL` の受け手は、呼び出しの `.` の位置で実行時エラー「the object is NIL」（引数の副作用はその前に起きる）。インタプリタと生成 C++ で同じ文・同じ位置。
- メソッドの呼び出しは関数の呼び出しと同じく呼び出しの上限（1,000,000 回）とスタックの上限に数える（生成 C++ にはどちらの上限もない。ADR 0005）。
- 型エラー: 宣言していないメソッド（「N has no method m」、欄の名前なら欄として読むよう案内）、`NIL` や配列などクラスでない値への呼び出し、引数の数・型の誤り（「N.m takes 1 argument(s), got 0」「argument 1 of N.m must be Int, got Bool」）、同じ名前のメソッド、欄と同じ名前のメソッド。`RETURN` の誤りの文はメソッドを `N.m` と書く。
- 予約語 `SELF`: ラテン文字のパックでは `SELF`、新フサルクのパックでは `ᛋᛁᛅᛚᚠᛦ`（sjálfr「自身」、翻字 sialfʀ。Öl 39 の sialfR と同じ綴り）（採用 2026-12-14、D0024-13。出典と衝突の検査は [ADR 0016 段階 4 の追記](../docs/adr/0016-stage4-spelling.md)）。
- 実装: インタプリタではメソッドを普通の関数として `SELF` を引数 0 に置き、呼ぶ側は受け手と引数を積んで `opCheckNil`（受け手が `SELF` なら省く）のあと同じ `opCall` を通る。生成 C++ ではクラスの構造体のメンバ関数 `f_名前`（`SELF` は `this`）で、受け手を引数より先に一時変数へ取り出し、引数は要素をその場で参照せずに写す（`ref.go` の `hasCall` はメソッド呼び出しを呼び出しとして数える）。メソッドの中から一番外側の関数は `::f_名前` と呼ぶ（同じ名前のメンバ関数に隠されないため）。
- ステップ実行ではメソッドのフレームを `Node.sum` と書き、最初の変数に `SELF` を見せる。
- 魔法陣: メソッドはクラスの円の中の円で、中心に `FUNC 名前(仮引数) [型]` を書く（段階 5。[spatial-grammar.md](spatial-grammar.md)）。

## `INTERFACE`（段階 4）

ADR 0024 の段階 4（決定 5・6・9・13）を実装した。

```
INTERFACE Shape {
    FUNC area() Int᛬
    FUNC name() String
}
CLASS Sq {
    s Int᛬
    FUNC area() Int { RETURN SELF.s * SELF.s }
    FUNC name() String { RETURN ᚛sq᚜ }
}
VAR shapes []Shape᛬
push(shapes᛫ Sq(2))᛬
print(shapes[0].name() + ᚛ ᚜ + toString(shapes[0].area()))
```

- `INTERFACE 名前 { FUNC m(引数) 型᛬ ... }` は一番外側にだけ書き、メソッドの形（名前・引数の型・結果の型）だけを並べる。本体を書くと構文エラー「a method of an INTERFACE has no body: write only FUNC m(...) and give the body in a CLASS」。メソッドの名前は interface ごとに一意で、メソッドのない `INTERFACE E {}` も書ける。整形は本体のない `FUNC` のあとに `᛬` を書く。
- 名前: `CLASS`・`INTERFACE`・`STRUCT`・変数・引数・関数の名前はどれも重ならない。本体のない `INTERFACE` のメソッドの引数も同じ規則で検査する。`CLASS` と `INTERFACE` は本体より先に全部を登録するので、宣言より前から型として使える（`INTERFACE` のメソッドの引数に `CLASS`、`CLASS` の欄に `INTERFACE` など）。
- 満たす（D0024-5、構造的。`IMPLEMENTS` は書かない）: `CLASS` が interface のどのメソッドも同じ名前・同じ引数の型の列・同じ結果の型で持つとき、そのクラスのオブジェクトは interface の値に変わる。型は正確に一致しなければならない（共変・反変はない。`Float` を返すメソッドは `Int` を返すメソッドの代わりにならない）。クラスはほかのメソッドを持ってよい。
- 変換は型検査の 1 つの関数（`check.assignable`）だけが決め、次のどの場所でも同じ規則と同じ理由の文で断る: `VAR` の初期値、代入、関数とメソッドの引数、組み込み関数の引数（`get` の既定値など）、`RETURN`、欄への代入、オブジェクトを作るときの欄、配列・`Map` の要素への代入、`push`、配列リテラルの要素（入れ子も）。満たさないときは「(Bad does not satisfy Shape: it has no method name)」「(... it has a method area of other parameter or result types)」を誤りの文の後ろに足す。
- 変換するのは値だけで、配列の型は変わらない: `[]Sq` は `[]Shape` ではない。`fill(3᛫ Sq(1))` は `[]Sq` で、`[]Shape` がほしいときは `VAR a []Shape` に `push` するか、置き場所の型が `[]Shape` の配列リテラルに書く。置き場所が型を決めない配列リテラル（`print(len([x᛫ Sq(1)]))` など）では変換しない: 要素の型は最初の要素の型で、ほかの要素はちょうどその型（か `NIL`）でなければならず、`x` が `Shape` なら `[x᛫ Sq(1)]` も `[Sq(1)᛫ x]` も「array element 2 is ..., but the first element is ...」の型エラー（要素の順で結果が変わらない）。`get` の既定値の配列リテラルは `Map` の値の型を置き場所とする（`get(m᛫ k᛫ [Sq(1)])` は `m` が `Map[Int][]Shape` なら `[]Shape`）。
- 戻す変換はない（D0024-6）: interface の値をクラスへ変える（「an INTERFACE value never converts back to a CLASS: there is no downcast, ADR 0024」）、型で分岐する、ほかの interface へ変える（「only an object of a CLASS converts to an INTERFACE」）ことはできない。
- 0 値は `NIL`。`==`・`!=`（D0024-9）は同じ interface どうし・同じクラスどうし・`NIL` との比較で、同じオブジェクトかどうかを比べる。クラスと interface の比較は型エラー「operator == cannot compare a CLASS with an INTERFACE (Shape and Sq): ...」。
- `x.m(...)` は、`x` が今指しているオブジェクトのクラスのメソッドを呼ぶ。評価順は段階 2 と同じく受け手、引数を左から右、`NIL` の検査、呼び出し。`NIL` は `.` の位置で実行時エラー「the object is NIL」（インタプリタと生成 C++ で同じ文・同じ位置）。呼び出しの上限・スタックの上限にも同じく数える。
- 書けないもの（型エラー）: interface の値の欄（「Shape is an INTERFACE and has no fields; ...」）、`Shape(...)` でオブジェクトを作る、`print`・`write`・`toString`、`copy`、順序と `sort`、`Heap`・`Set`・`Map` の鍵、`STRUCT` の欄（「an INTERFACE is a reference」）。
- 上限: 1 つのプログラムに `CLASS` は 4,095 個まで、`INTERFACE` も 4,095 個まで（型の番号に 12 ビットを使う。超えると「too many INTERFACEs in one program (at most 4095)」）。オブジェクトの数え方（配列の上限）は変わらない。
- 予約語 `INTERFACE`: ラテン文字のパックでは `INTERFACE`（造語。採用）、新フサルクのパックでは `ᚢᛁᚦᛘᚢᛏ`（viðmót「接する所、向き合う所」、翻字 uiþmut）（採用 2026-12-14、D0024-13。出典と衝突の検査は [ADR 0016 段階 4 の追記](../docs/adr/0016-stage4-spelling.md)）。
- 実装: 型検査は、プログラムの中で実際に変換が書かれた（クラス, interface）の組だけを記録する（`Info.Impls`）。インタプリタは interface の値をオブジェクトそのものとして持ち、`opCallIface` がプログラムごとの表（クラスの番号と呼び出しの場所から関数の番号を引く。最初の interface の呼び出しで作る。大域の状態はない）で呼ぶ関数を決めて `opCall` に続く。生成 C++ は interface ごとに純粋仮想関数 `f_名前` と protected の既定のデストラクタを持つ抽象 `struct i_名前`、`using o_名前 = i_名前*` を出し、変換の書かれたクラスだけが `struct c_名前 final : i_A, i_B` と派生する（変換の書かれないクラスは仮想関数表を持たない）。interface のメソッドを実装するメソッドの引数は、ほかの実装と形をそろえるため値の型を `const&` で受け、本体が引数に代入するときだけ入口で写す。置き場（クラスごとの `std::deque`）と予算の数え方は変わらない。
- ステップ実行では interface の変数を今指しているオブジェクトのクラスで `Rect{…}` と表示し、呼ばれたメソッドのフレームを `Rect.area` と書く。
- 魔法陣: 中心に `INTERFACE 名前` を書いた円で、円周の区切りごとにメソッドの署名を1つ書く。子の円は誤り（段階 5。[spatial-grammar.md](spatial-grammar.md)）。
