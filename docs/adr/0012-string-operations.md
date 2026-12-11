# ADR 0012 — 文字列の添字・比較・関数

- 状態: 提案（2026-12-07、実装済み）。**オーナーの確認待ち**。
  - オーナーが決めていること（[ADR 0006](0006-strings.md)）: String は Unicode の文字（コードポイント）の並びで、値は変更できない。
  - この ADR の提案: 添字の形、`len` の単位を変えないこと、順序の比較、関数の名前と形、インタプリタと C++ での表し方、上限の数え方。
- 関連: [ADR 0005](0005-execution-limits.md)（実行の上限）、[ADR 0006](0006-strings.md)（String）、[ADR 0008](0008-arrays.md)（配列）、[ADR 0009](0009-float.md)（Float）、[ADR 0010](0010-builtin-functions.md)（組み込み関数）、[ADR 0013](0013-string-values.md)（値が String を指す形）、[specification/phase2.md](../../specification/phase2.md)、[作業報告](../work-logs/2026-12-07-strings-index.md)

## 背景

オーナーの依頼は「AtCoder の問題を解けるようにする」。文字列の問題では、次のことをふつうに使う。

- i 番目の文字を見る、文字どうしを比べる（`'a' <= c && c <= 'z'`）
- 部分文字列、逆順、文字ごとの並べ替え
- 文字と番号の変換（`c - '0'`、`'a' + k`）
- 数と文字列の変換、小数の桁数を決めた出力

ADR 0006 の String にあるのは、リテラル・`print`・`==`・`!=`・`+`・`len` だけだった。ADR 0006 は見直し条件に「部分文字列や添字を入れるとき。`len` の単位を、添字の単位と揃えて見直す」と書いている。

## 決定（提案）

### 1. 添字 `s[i]` は、長さ 1 の String

- `s[i]` は i 番目（0 始まり）の文字を、長さ 1 の String で返す。
- 範囲外は実行時エラー `index 5 is out of range for a string of length 3`（`[` の位置）。配列と同じ形。
- 文字だけの型（Char）は作らない。
  - 型が1つ減り、`s[i] == ᚛a᚜`・`s[i] + s[j]`・`print(s[i])` がそのまま書ける。
  - 文字の番号が要るときは `ord`・`chr` を使う。
- **String は変更できない**（ADR 0006）。`s[i] = ᚛x᚜` はコンパイルエラー: `cannot assign to a character of a String: a String does not change (make a new one with + or join)`。
  - 書き換えたいときは `chars(s)` で配列にして書き換え、`join` で戻す。

### 2. `len` と添字の単位は、文字（コードポイント）

ADR 0006 の提案のまま変えない。`len(᚛ᚠᚢᚦ᚜)` は 3、`᚛ᚠᚢᚦ᚜[1]` は `ᚢ`。`len`・添字・`slice`・`ord` がすべて同じ単位になる。

### 3. 順序の比較 `<` `>` `<=` `>=`

- 先頭から1文字ずつ、文字の番号（コードポイント）で比べる。途中まで同じなら短いほうが小さい（`᚛ab᚜ < ᚛abc᚜`）。
- `sort` の String の並び順と同じ（これまでの「UTF-8 のバイト順」と結果は変わらない。UTF-8 のバイト順はコードポイント順と一致する）。
- 言語・地域ごとの並び順（照合）は扱わない。

### 4. 関数

| 関数 | 意味 | 失敗（実行時エラー） |
|---|---|---|
| `slice(s᛫ from᛫ to)` | `from` 番目から `to` 番目の手前までの部分。`0 <= from <= to <= len(s)` | `slice: the range 2 to 9 is out of range for a string of length 3` |
| `chars(s)` | 1文字ずつの `[]String` | — |
| `join(a᛫ sep)` | `[]String` の要素を、`sep` をはさんでつなぐ | — |
| `ord(s)` | 長さ 1 の String の文字の番号（Int） | `ord: the string has 2 characters, not one` |
| `chr(n)` | 番号 `n` の文字（長さ 1 の String）。`n` は 0〜1114111 で、55296〜57343（サロゲート）を除く | `chr: -1 is not a Unicode code point (0 to 1114111, except 55296 to 57343)` |
| `toString(x)` | Int・Float・Bool を、`print` と同じ表記の String にする | — |
| `toFixed(x᛫ digits)` | Float を、小数点以下ちょうど `digits` 桁（0〜100）の String にする | `toFixed: the number of digits 101 is outside 0 to 100` |
| `toInt(s)` | String を Int として読む。`readInt` の語と同じ規則（符号1つまでと10進の数字） | `toInt: the string is not an integer (an optional sign and decimal digits)`、`toInt: the integer is outside the Int range` |
| `toFloat(s)` | String を Float として読む。`readFloat` の語と同じ規則 | `toFloat: the string is not a number (an optional sign, digits, an optional fraction and exponent)`、`toFloat: the number is outside the Float range` |
| `reverse(a)` | 配列（要素の型は何でもよい）をその場で逆順にする。値を持たない | — |

- `toInt`・`toFloat` は、これまでの `toInt(Float)`・`toFloat(Int)` に、String を受ける形を足した。引数の型で決まる。
- `toFixed` の丸めは、C の `printf("%.2f")` と同じ（2進で持っている値を、いちばん近い10進に丸める。ちょうど中間なら偶数側）。`toFixed(2.5᛫ 0)` は `2`、`toFixed(3.5᛫ 0)` は `4`。0 は符号なし（`toFixed(-0.0᛫ 1)` は `0.0`）。丸めて 0 になる負の数は符号が残る（`toFixed(-0.001᛫ 2)` は `-0.00`。C・C++ と同じ）。
- `reverse` は String を受けない。エラーの文に書き方を示す: `argument 1 of reverse must be an array, got String; reverse chars(s) and join the result`。
- 名前はすべて予約名（変数・関数・引数の名前にできない）。
- 入れなかったもの: 検索（`find`）、分割（`split`）、大文字・小文字の変換、前後の空白の除去。どれも添字と `FOR` で書ける。要るとわかったら足す。

### 5. インタプリタでの表し方: 1文字を3バイトで持つ

Go の文字列（UTF-8）のままだと、`len(s)` と `s[i]` が文字列の長さに比例する時間になる。`FOR i < len(s) { … s[i] … }` が長さの2乗になる。

- String を「1文字（コードポイント）＝3バイト」の Go の文字列で持つ（コードポイントは 21 ビット。上の桁から並べる）。`internal/text` にまとめた。
- `len`・`s[i]` は定数時間。バイト列の比較がそのままコードポイント順の比較になる。
- UTF-8 との変換は、外との境目だけで行う: リテラル（型検査のときに1回）、標準入力、`print`・`write`。
- 値は String の中身を直接持たず、String ごとの小さな箱を指す。箱は、ほかの String の中身の途中を指さない（[ADR 0013](0013-string-values.md) の決まり。TinyGo の GC は、1つのデータへの参照が多いほど遅くなる）。
- `s[i]`・`chr(n)`・`chars` と、1文字の `slice` は、実行ごとの「文字の表」から返す。
  - 文字（コードポイント）1つにつき箱を1つ、初めて使うときに作る。同じ文字は2回目から何も確保しない。
  - 中身は、256 文字分ずつの小さな表（768 バイト）に置く。元の String を指さないので、1文字が長い String を生かし続けることがない。
  - 表の中身を指す箱は、1つの表につき多くて 256 個。GC がそれぞれにかける手間は 768 バイトで頭打ちになる。
- `slice` は、部分を写して新しい String を作る（時間は部分の長さに比例する）。次の3つは何も作らない。
  - String 全体（`slice(s᛫ 0᛫ len(s))`）: 元の String そのもの。
  - 空の部分: 空の String。
  - 1文字: 文字の表から返す（`s[i]` と同じ）。
- `join` の要素が1つのときと、`+` の片方が空のときは、元の String そのものを返す（同じ中身を指す箱を2つ作らない）。
- ほかの案:
  - UTF-8 のまま持ち、添字のたびに先頭から数える。短い文字列なら十分だが、長さの2乗になる。
  - UTF-8 と、文字の位置の索引を別に持つ。メモリが増え、連結のたびに索引も作る。
  - 1文字4バイト（UTF-32）。考え方は同じで、メモリが 3 分の 4 倍。
  - ASCII だけのときは1バイト、という切り替え。速いが、型の中に2つの表し方ができ、すべての操作に場合分けが要る。ルーン文字を扱う言語なので、ASCII だけを特別に速くする理由が弱い。
  - `slice` が元の String のメモリを共有する（このブランチの最初の実装）。何も作らず定数時間だが、長い String の部分を配列にためると、GC が極端に遅くなる（1 MB の String の部分 20 万個を配列に持ち、短い配列を 16,000 個作るプログラムが、TinyGo 版で 30 秒。写す形では 0.24 秒。[作業報告](../work-logs/2026-12-07-strings-index.md)）。ADR 0013 でこの形をなくしたので、やめた。

### 6. C++ での表し方: `std::u32string`

- 型は `std::u32string`（1文字が `char32_t` 1個）。`s[i]`・`len`・`slice`・比較がインタプリタと同じ単位・同じ順序・同じ計算量になる。
- リテラルは `U"…"`。ASCII 以外は `\U000016A0` の形で書く（ソースの文字コードに左右されない）。
- UTF-8 との変換は、入力（`rista_utf32`）と出力（`rista_utf8`）の補助関数で行う。
- `s = s + x` の形の代入は `s += x` と書く。`s = s + ᚛x᚜` を n 回くり返す処理が、C++ で n の2乗にならないようにするため。
- これまでの `std::string`（UTF-8）から変えた。生成 C++ の見た目は変わるが、出力は変わらない。

### 7. 上限の数え方（実行環境の上限。言語の意味ではない）

ADR 0005・ADR 0006 の上限を、新しい操作に合わせて直す。

- **文字列の上限**は「作った String の文字数の合計」にする（これまでは `+` が作ったバイト数の合計）。値は 16,777,216 文字のまま。
  - String を1つ作るたびに、文字数とは別に 4 と数える（1文字の String でも、メモリは 16 バイト以上使うため）。
  - 数える操作: `+`、`join`、`toString`、`toFixed`、`slice`。`join` は要素1つにつき1も数える（空の String を大量につなぐ処理がただにならないように）。
  - `slice` のうち、何も作らない3つ（String 全体、空の部分、1文字）は数えない。
  - 数えない操作: `s[i]`、`chr`（文字の表から返す）。標準入力から読んだ String（入力の大きさで決まる）。
  - `slice` を数えるので、長い部分を何度も取る処理は上限に達する。たとえば、長さ n の String の「i 文字目から最後まで」を全部の i について取ると、合計は約 n × n ÷ 2 文字で、n が約 5,790 を超えると上限に達する。添字で比べる書き方（`s[i]`）は数えない。
  - 診断は `string limit exceeded (more than 16777216 characters of strings made in one run)` に変わる。
- **長い String を読むだけの操作**は、呼び出し回数の上限に数える。何も作らないので、ほかの上限では時間を抑えられないため。
  - 比較（`==` `!=` `<` `>` `<=` `>=`）: 読みうる 2,048 バイト（約 683 文字）ごとに1回。長さが違う String の `==`・`!=` は、中身を読まないので数えない。
  - `toInt`・`toFloat`: 128 バイト（約 43 文字）ごとに1回。数字を1つ読む時間は、1バイト比べる時間の約 16 倍だった。
  - `reverse`: 要素 16 個ごとに1回（`sort` と同じ）。
  - 短い String の比較（683 文字未満）と変換（43 文字未満）は数えない。ふつうのプログラムには影響しない。
  - 診断は `call limit exceeded (more than 1000000 function calls; sorting or reversing a long array and comparing long strings count as calls)` に変わる。
- `chars` は配列の上限に数える（文字数＋8）。
- **出力**: 残りの出力の上限より文字数が多い String は、UTF-8 に直さずにエラーにする（1文字は1バイト以上なので、必ず上限を超える）。

## 欠点

- **`s[i]` が Char ではなく String。** 1文字を扱うたびに `ord`・`chr` を書くことになる（`ord(s[i]) - ord(᚛0᚜)`）。C++ の `c - '0'` より長い。
- **メモリ**: ASCII だけの String でも1文字3バイト使う。
- **生成 C++ が `std::u32string` になる。** C++ の資料の多くは `std::string` で書かれているので、生成されたコードを読んで学ぶときに違いがある。AtCoder の入出力は UTF-8（ほとんど ASCII）なので、提出には影響しない。
- **`slice` は部分を写す。** 時間が部分の長さに比例し、文字列の上限に数える。長い部分を何度も取るプログラムは、C++ では動いても、インタプリタでは上限で止まることがある（上の例）。C++ の `substr` も写すので、計算量は同じ。
- **文字の表はメモリを使う。** WASM 版で、表1つ（256 文字分）が約 1.8 KB、使った文字1つが 16 バイト。ふつうの文章なら表は1つか2つ。すべてのコードポイントを使う実行では約 26 MB になる。
- 書記素（見た目の1文字。結合文字や絵文字の連結）は扱わない。`len` と添字はコードポイントの単位。
- 上限の診断の文言が2つ変わる。

## 見直し条件

- 文字の計算（`ord`・`chr`）が多くて読みにくい、とわかったとき。Char 型か、文字リテラルを検討する。
- 検索・分割などの関数が要るとわかったとき。
- GC を変えたとき（`slice` が写すこと、文字の表）。1つのデータへの参照が多くても遅くならない GC なら、`slice` は共有に戻せる。
- `slice` が上限に数えられて困る例が出たとき。
- クラス・メソッド（Phase 4）を入れるとき。`s.len()` のような形にするかを決める。
