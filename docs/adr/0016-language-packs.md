# ADR 0016 — 言語パック（予約語の綴りを差し替える層）

- 状態: 提案（2026-12-08。日時は作業環境から取得したもので、計測した時刻ではない）。段階 1・2・3 を実装した（下の「段階 1 で実装したこと」「段階 2 で実装したこと」「段階 3 で実装したこと」）。**オーナーの確認待ち**。下の「段階」の順に、1段ずつ別の PR にする。2026-12-11: 段階 4（綴りの採用）を、オーナーの委任で決めた（下の「段階 4 で決めたこと」、本文は [0016-stage4-spelling.md](0016-stage4-spelling.md)）。
  - オーナーが決めていること: 言語パックは alphabet・vocabulary・etymology・orthography を持ち、意味トークン、現代アイスランド語、歴史語彙、原義、時代、音価、ルーン綴り、史料状態（attested/reconstructed/coined）、出典、採用状態を記録する。予約語と識別子の衝突、複数トークンの同形、禁止文字、逆変換の曖昧性を CI で検査する（[language-packs.md](../../specification/language-packs.md)）。`breyta` は VAR の候補、`binda` は束縛の候補。**正式な綴りは決まっていない。**
  - この ADR が提案すること: パックの仕組み（データの形、型と関数、字句解析と整形の変え方）、パック間の変換、衝突の検査、試験、実装の段階、語彙の候補とその出典の状態。
  - この ADR は決めないこと: 予約語の最終的な綴り。下の語彙はすべて**候補**として扱う。
- 関連: [ADR 0003](0003-tinygo-wasm-distribution.md)（TinyGo の WASM。`encoding/json` を WASM に入れない）、[ADR 0010](0010-builtin-functions.md)（組み込み関数）、[ADR 0015](0015-collections.md)（型名 `Heap`・`Set`・`Map`）、[spatial-grammar.md](../../specification/spatial-grammar.md)（魔法陣）、[research-and-background.md](../research-and-background.md)

## 背景

仕様の下書きでは、同じプログラムをラテン文字の英語の予約語でも、ルーン文字の古ノルド語の語彙でも書けるようにする。今のコードは英語の予約語だけを前提にしている。

### 今のコードの形（読み取った事実）

- 予約語は `internal/syntax/lexer.go` の `keywords` という map で引く。`VAR` `TRUE` `FALSE` `IF` `ELSE` `FOR` `BREAK` `CONTINUE` `FUNC` `RETURN` と、型名 `Int` `Bool` `String` `Float` `Heap` `Set` `Map`。識別子は ASCII の英字だけ。
- `print`・`len` などの組み込み関数は予約語ではない。ふつうの識別子で、型検査（`internal/check/builtin.go`）が名前で見分ける。
- 予約語の綴りは、ほかにも直に書かれている: `syntax/format.go`（`"IF "`・`"VAR "`・`"TRUE"`）、`ast.typeNames`、`ast` の `BREAK`・`CONTINUE` の String、`spatial/tree.go`（円のラベル）、`spatial/lower.go` と `syntax/func.go` の誤りの文。`syntax/func.go` は `"Bool"` を文字列で比べている。
- 魔法陣の道は、区切りごとに線形のパーサ（`syntax.ParseHeader`・`ParseStmt`）を使う。`syntax` にパックを入れれば、円にも効く。
- WASM（TinyGo 版、`dist/rista.wasm`）は 411,157 バイト。小さく保つため `encoding/json` を使っていない（ADR 0003）。

## 決定（提案）

### 1. パックは字句の層だけ

- 字句の `Kind`（`KwVar`・`KwIf` …）が、すでに「意味のトークン」になっている。パックは「綴り ↔ 意味」の表で、AST・型検査・インタプリタ・C++ の生成は変えない。
- AST にパックの名前を持たせない。意味が同じプログラムは、どのパックで書いても位置を除いて同じ AST になる。
- 今の英語の予約語をパック `latin` とし、既定にする。既存の試験・例・CLI は今とまったく同じに動く。
- ルーンのパックは**試案**（draft）として出す。綴りは候補で、採用した語彙ではない（AGENTS.md「未決定仕様を勝手に確定しない」）。

### 2. データの形

- 正本は、レビューする行ごとの UTF-8 の TSV。
  - `packs/packs.tsv`: `id, script (latin|elder|younger), status (stable|draft), title_ja, title_en`
  - `packs/<id>.tsv`: `meaning, form, translit, modern_is, historical, original_meaning, period, phonetic, rune_spelling, attestation (attested|reconstructed|coined), source, adoption (adopted|candidate|rejected), note`
- TSV にした理由: 1行1項目で差分が読みやすく、依存が要らず、検査しやすい。JSON はレビューの差分が読みにくく、TOML・YAML は依存が増える。
- 生成器 `tools/packgen` は `go generate` でホストだけで動く（`encoding/json` を使ってよい）。出すものは2つ。
  1. `internal/lexicon/zz_tables.go`: `meaning → form` だけ。`adopted` の行と、`draft` のパックでは `candidate` の行。由来などの付帯情報は WASM に入れない。
  2. `<id>.json`: 付帯情報をすべて入れた辞書。ページが必要なときに読み込む。段階 3 で、リポジトリには置かず `scripts/build-wasm.sh` が `packgen -dict` で `dist/packs/` に作る形にした。
- 生成物がレビューしたデータとずれないよう、試験（`TestTablesUpToDate`）がデータから表をメモリの中で作り直し、ファイルと比べる。CI の手順を足さずに、今の `go test` で走る。

### 3. 型と関数（`internal/lexicon`、依存なし）

```go
type Meaning uint8 // MVar, MIf, MElse, MFor, MBreak, MContinue, MFunc, MReturn,
                   // MTrue, MFalse, MTypeInt … MTypeMap
type Script uint8  // Latin, Elder, Younger
type Pack struct {
    ID     string
    Script Script
    Draft  bool
    forms  [NumMeanings]string // 生成
}
func Get(id string) (*Pack, bool)
func Latin() *Pack
func All() []*Pack
func (p *Pack) Form(m Meaning) string
func (p *Pack) Lookup(word string) (Meaning, bool) // 約20項目を順に見る。map は作らない
func (p *Pack) IdentRune(r rune) bool              // 識別子に使える文字
func Translit(s string) string                     // ルーン → ラテン文字の鍵（衝突の検査用）
```

- `Lookup` を順に見る形にしたのは、起動時に map を作らないため（TinyGo で効く）。
- `Meaning` から `syntax.Kind` への対応は `syntax` 側に置き、`lexicon` が `syntax` を import しないようにする。
- `internal/syntax`:
  - `NewLexer(unit, src string, p *lexicon.Pack)`。予約語は `p.Lookup`、識別子の文字は `p.IdentRune` で見る。
  - `ParseIn(src, p)`・`ParseStmtIn`・`ParseHeaderIn`・`FormatIn(prog, p)`・`FormatExprIn` を足す。今の `Parse`・`Format`・`ParseHeader`・`ParseStmt` は `Latin()` を渡す包みにして、呼ぶ側は変えない。
  - 整形は型名を `p.Form(MTypeInt)` で書く。`ast.Type.String()` はラテン文字のまま残し、診断に使う。
- `spatial.LowerDiagramIn(d, p)`・`spatial.FromProgramIn(prog, p)`（円のラベルを `p.Form` で書く）、`compiler.CompileIn(src, p)` を足す。

### 4. ルーンの識別子

- ルーンのパックでは、識別子に U+16A0〜U+16EA のうち、そのパックの字母にある文字と、ASCII の英字・数字を使える。
- U+16EB〜U+16ED（᛫ ᛬ ᛭）は今と同じく区切り記号。
- U+16EE〜U+16F0 と U+16F1 以降は、数字や結合ルーンのために空けておき、いまは誤りにする（数字の表し方は未定）。
- 1つの識別子の中で文字体系を混ぜない。
- 変換で識別子はそのまま残す（識別子の翻字は後の段階）。
- 組み込み関数（`print`・`len` など）は、どのパックでも今の名前のまま。パックの綴りにするのは後の段階で、型検査の「名前 = 組み込み」の決まりに触れるので、オーナーの確認が要る。

### 5. パック間の変換

- `Convert(src, from, to)` は `FormatIn(ParseIn(src, from), to)`。
- 次のときは変換を断る。
  - 識別子が `to` の予約語・型名と同じか、`Translit` が同じ。
  - 識別子に `to` の文字体系にないルーンがある。
- 今の `rista fmt` と同じく、変換でレイアウトは整え直される。

### 6. ファイルがどのパックかを示す方法（**オーナーの判断が要る**）

`.rist` のファイルがどのパックで書かれているかを示す方法は、仕様にない。提案は次の順。

1. 明示（CLI の `-pack`、ページの選択）が先。
2. なければ `auto`: 語のトークンごとに、それを予約語とするパックの集合をとる。すべての語と合うパックが1つならそれ。予約語がなければ `latin`。2つのパックの予約語が混ざっていれば誤り。
3. 後で、オーナーが認めれば、1行目に印（たとえば `᛭` で囲んだパックの id）。

古フサルクと新フサルクは多くの文字（ᚠ ᚢ ᚦ ᚱ ᚾ ᛁ ᛏ ᛒ ᛚ）を共有するので、文字体系ではなく予約語で見分ける。

### 7. 衝突と品質の検査（`go test ./internal/lexicon`。今の CI がそのまま走らせる）

- パックの中:
  - すべての意味に綴りがあり、綴りがすべて違う。
  - 綴りが組み込み関数・あらかじめ宣言された名前（`check.IsBuiltin` と `print`）と同じでない。
  - 綴りに空白・数字・演算子・区切りのルーン・空けておいたルーン・字母の外の文字がない。
  - 綴りがそのパックの識別子として正しい。
- 翻字: パックの中で、2つの綴りの `Translit` が同じにならない（ᚲ と ᚴ がともに k になるような場合も同じとみなす）。
- パックの間: 2つのパックで同じ綴りなら、意味も同じ（`auto` と逆変換が曖昧にならないように）。
- 付帯情報:
  - `attestation`・`adoption` は決めた値だけ。
  - `attested`・`reconstructed` の行は `source` が要る。
  - `reconstructed` の行は `historical` に `*` つきの形が要る。
  - `adopted` の行は全部の欄が要る。
  - `stable` のパックには `adopted` の行だけ。
- 生成物が最新であることの試験。

ルーンには大文字・小文字がない。今は予約語が大文字、型名が先頭だけ大文字で、見た目で区別できる。ルーンでは予約語・型名・識別子を予約語の表だけで見分けることになるので、この検査は必須になる。

### 8. CLI・WASM・ページ（段階 2・3）

- CLI（標準の `flag`）: `rista run|check|fmt|cpp [-pack ID] FILE`、`rista fmt [-pack ID] -to ID FILE`（変換）、`rista packs`。旗なしの動きは変えない。旗の誤りは終了コード 2。試験は `cmd/rista/packs_test.go`。`auto` は決定 6 の承認のあとに足す（それまでは知らないパックとして断る）。
- WASM: 後で選択肢が増えても形が変わらないよう、位置の引数ではなく選択肢のオブジェクトにする。`ristaEvaluate(src, input, {pack})`・`ristaEvaluateCircle(circle, input, {pack})`（円の JSON に `pack` を持たせてもよい）・`ristaCircleTree(src, {pack})`、新しく `ristaConvert(src, from, to)`（`{text}` か `{error}`）と `ristaPacks()`。今の呼び方はそのまま動く。
- ページ: エディタの横にパックの選択（試案には「試案」の印）。切り替えると、レイアウトが整え直されると知らせてから `ristaConvert` で変換する。円のラベルも選んだパックに従う。「辞書」の欄は `dist/packs/<id>.json`（ビルドで `packs/<id>.tsv` から作る。「段階 3 で実装したもの」を参照）から、綴り・意味・現代アイスランド語・歴史形（再建形は `*`）・原義・時代・史料状態・出典を出す。出典がリンクになるのは、列全体が https の URL のときだけ（ASCII・パーセントエンコード・パスつき。それ以外の URL はデータの検査で止める）。いまの行の出典は URL ではないので、リンクはまだない。attested・reconstructed・coined は色と文字の両方で見分ける。
- 後で: エディタと円の上のツールチップ（JS で辞書の JSON と突き合わせ、WASM は増えない）、現代語から祖語へさかのぼる学習の表示、数字のパック。

### 9. WASM の大きさ

- 綴りのデータは約 20 の意味 × 3 パック × 約 12 バイト（ルーンは UTF-8 で 3 バイト、1語 3〜5 文字）で約 1 KB。
- コード（`lexicon` の関数、パックを見る字句解析と整形、`Detect`・`Convert`、JS への2関数）を合わせ、+4〜10 KB（411,157 バイトに対して 1〜2.5%）と見積もった。新しい import と map はない。付帯情報は WASM に入れない。
- +15 KB を超えたら見直す目安にする。
- 段階 1 の測定（TinyGo 0.45.0）: 411,157 → 419,268 バイト（+8,111）。最初の版は +10,269 で、整形と円のラベルの関数の中のクロージャ（約 2.2 KB）を直接の呼び出しにした。ルーンの語を読む字句解析の道が約 3.6 KB。標準 Go 版は 3,031,938 → 3,048,885 バイト（+16,947、`tools/check.sh` の測定）。
- **段階 1 の +8,111 は小さく見えていた。** JS からルーンのパックを選ぶ道がなかったので、TinyGo がルーンのパックの道（ルーンの語の字句解析、整形の綴りの引き当て）を使われないコードとして消していた。段階 2 でその道が届くようになり、本当の大きさが出た。
- 段階 2 の測定（TinyGo 0.45.0）: 419,268 → 432,851 バイト（+13,583）。411,157 からの合計は **+21,764 で、+15 KB の目安を超えた**。実装の担当の内訳の見積もり: 段階 1 のルーンの道が届くようになった分 約 5.5 KB、`ristaPacks` 約 1〜1.7 KB、`ristaConvert` 約 6〜8 KB（そのうち衝突の検査 `clash`・`ValidIdent` 約 3 KB、`Translit` 約 2.2 KB）。標準 Go 版は 3,070,828 バイト。
- 超過をどうするかはオーナーの判断（下の 11）。案: (a) 認めて目安を上げる、(b) `ristaConvert` を WASM から外し、ページの変換は別の方法にする、(c) 変換時の衝突の検査を軽くする。決まるまで、この段階は超過を明記したまま出す。

## 語彙の候補（すべて提案。採用ではない）

この節は調査（2026-12-08）の結果を写したもの。調査で確かめられなかったものは「未確認」と書く。この ADR で新しい出典は足していない。

### 調べた方法と、調べられなかったもの

- 主な辞書: Zoëga, *A Concise Dictionary of Old Icelandic*（1910）。オンラインの翻刻（https://norse.ulver.com/dct/zoega/ の文字ごとのページ）を取得し、見出し語を探した。下の「Zoëga ✔」はその本文で読んだもの。オンライン版には頁番号がないので URL で示す。Wiktionary が印刷版の頁を挙げているのは rísta（p.341）と sannr（p.350）だけ。
- 補助: 英語版 Wiktionary（古ノルド語の項、ゲルマン祖語の再建形、現代アイスランド語の計算機の意味）、アイスランド語版 Wiktionary の「breyta」（数学・計算機科学の「変数」）。
- 調べられなかったもの: Cleasby–Vigfusson（応答なし）、Íðorðabankinn（ボット対策で読めなかった）、ONP（問い合わせていない。下の ONP の番号は確かめていない）。

### ルーン綴りの決まり（レビューできるよう書いておく）

新フサルク（長枝）の音価は Wikipedia「Younger Futhark」による。

| ルーン | 音価 | ルーン | 音価 |
|---|---|---|---|
| ᚠ | f | ᛁ | i, e |
| ᚢ | u, v, w, y, ø, o | ᛅ | a, æ, e |
| ᚦ | þ, ð | ᛋ | s |
| ᚬ | ą, o, æ | ᛏ | t, d |
| ᚱ | r | ᛒ | b, p |
| ᚴ | k, g, ŋ | ᛘ | m |
| ᚼ | h | ᛚ | l |
| ᚾ | n | ᛦ | ʀ |

- 出典のある決まり: 母音の長短は書かない（Wikipedia: 1つの音に同じルーンを2つ続けて刻まなかった）。重子音は1つで書く（Wikipedia「Old Norse orthography」に、新フサルクで長い子音を表す記号はない）。
- **Rista の選択（出典のある規則ではない）**:
  - e は ᛁ で書く。
  - o・ó・u・ú・y は ᚢ、ǫ は ᚬ。
  - ei は ᛅᛁ、ey は ᛅᚢ、jó・jú は ᛁᚢ（Wiktionary の brjóta のルーン形 ᛒᚱᛁᚢᛏᛅ「briūta」に合わせた）。
  - ゲルマン祖語の \*-z から来た語末の -r は ᛦ、ほかの r は ᚱ。
  - 閉鎖音の前の鼻音は**書く**。ルーン文ではよく省かれるが、新フサルクでのことを学術的な出典で確かめられなかった。
- 下の新フサルクの綴りは、この決まりで Rista が書き起こしたもので、碑文に残る綴りではない（brjóta の ᛒᚱᛁᚢᛏᛅ だけは Wiktionary にあるルーン形）。

古フサルクは Wikipedia「Elder Futhark」の標準の翻字（ᚨa ᛒb ᛞd ᛖe ᚠf ᚷg ᚺh ᛁi ᛃj ᚲk ᛚl ᛗm ᚾn ᛜŋ ᛟo ᛈp ᚱr ᛊs ᛏt ᚢu ᚹw ᛉz ᚦþ）による。ゲルマン祖語の鼻母音 ą を ᚨ で書くのは Rista の選択。

- 下の語のうち、古フサルクで実際に刻まれているのは見つからなかった。原ノルド語で確かめられたのは、Järsberg 石の *waritu*「私は書く」（「ek erilaz runoz waritu」）だけ。Reistad 石の *wraita* は解釈が分かれている。
- ほかの古フサルクの綴りは、Wiktionary のゲルマン祖語の**再建形**をそのまま翻字したもので、原ノルド語の碑文ではない。採る前にルーン学者のレビューが要る。

### 候補の表

史料状態: **ON-att** = 古ノルド語・古アイスランド語で確かめた（Zoëga に用例あり）、**ModIs** = 現代アイスランド語、**coined** = Rista の新しい使い方。予約語として使うこと自体は、どの語でも Rista の割り当て。

| 意味 | 見出し語 | 意味（出典の訳） | 出典 | 状態 | 現代アイスランド語 | 新フサルク | 古フサルク |
|---|---|---|---|---|---|---|---|
| VAR | **breyta** 動 | 「変える、変わる」 | Zoëga ✔ b.html。Wiktionary（アイスランド語、名詞「変数」）、is.wiktionary（計算機科学: 値を入れるもの） | 動詞は ON-att、名詞「変数」は ModIs | breyta 女「変数」 | ᛒᚱᛅᚢᛏᛅ | 未確認（Wiktionary に祖語形なし） |
| VAR 別案・束縛 | **binda** 動 | 「結ぶ、縛る」 | Zoëga ✔ b.html。Wiktionary ON < \*bindaną | ON-att | binda | ᛒᛁᚾᛏᛅ | \*bindaną → ᛒᛁᚾᛞᚨᚾᚨ（再建） |
| IF | **ef** 接（古形 *if*） | 「もし、…の場合; …かどうか」 | Zoëga ✔ e.html。Wiktionary ON < \*jabai | ON-att | ef | ᛁᚠ | \*jabai → ᛃᚨᛒᚨᛁ（再建） |
| ELSE | **ella** 副・接（*ellar*・*elligar* とも） | 「そうでなければ、さもなくば」 | Zoëga ✔ e.html。Wiktionary ON（ONP 17733 を挙げる。ONP は開いていない） | ON-att | ella / annars | ᛁᛚᛅ（衝突あり、下を見よ） | Wiktionary は \*aljaz → ᚨᛚᛃᚨᛉ（再建。派生は要確認） |
| ELSE 別案 | **annars** 副 | 「そうでなければ」（annarr の属格） | Zoëga ✔ a.html | ON-att | annars | ᛅᚾᛅᚱᛋ | — |
| FOR（while） | **meðan** 副・接 | 「その間; …する限り、…の間」 | Zoëga ✔ m.html。Wiktionary ON（Sigrdrífumál 4「meðan lifum」）< \*medanō | ON-att | meðan | ᛘᛁᚦᛅᚾ | \*medanō → ᛗᛖᛞᚨᚾᛟ（再建） |
| FOR 別案 | **lykkja** 女 | 「輪、綱の巻き」 | Zoëga ✔ l.html。Wiktionary（アイスランド語、プログラムの「ループ」） | ON-att、プログラムの意味は ModIs。名詞なので構文の名前向き | lykkja | ᛚᚢᚴᛁᛅ | — |
| BREAK | **hætta** 動 | 「やめる、止む」 | Zoëga ✔ h.html。Wiktionary（アイスランド語「やめる」） | ON-att | hætta | ᚼᛅᛏᛅ（衝突あり） | —（再建形は確かめていない） |
| BREAK 別案 | **brjóta** 動 | 「壊す」 | Zoëga ✔ b.html。Wiktionary ON（ルーン形 ᛒᚱᛁᚢᛏᛅ）< \*breutaną | ON-att。物を壊す意味 | brjóta | ᛒᚱᛁᚢᛏᛅ | \*breutaną → ᛒᚱᛖᚢᛏᚨᚾᚨ（再建） |
| BREAK 別案 | **slíta** 動 | 「（糸・綱を）切る」 | Zoëga ✔ s.html | ON-att | slíta | ᛋᛚᛁᛏᛅ | — |
| CONTINUE | **halda (áfram)** 動 | 「持つ、保つ」 | Zoëga ✔ h.html。Wiktionary ON < \*haldaną | *halda* は ON-att。「続ける」の意味の *halda áfram* は ModIs で**未確認** | halda áfram（未確認） | ᚼᛅᛚᛏᛅ | \*haldaną → ᚺᚨᛚᛞᚨᚾᚨ（再建） |
| CONTINUE 別案 | **fram** 副 | 「前へ; まっすぐ」 | Zoëga ✔ f.html | ON-att、予約語の使い方は coined | fram | ᚠᚱᛅᛘ | — |
| FUNC | **fall** 中 | ON「落ちること; 戦死」。ModIs「（プログラムの）関数」 | Zoëga ✔ f.html。Wiktionary（アイスランド語、計算機「関数」、同義 *fallstefja*） | 関数の意味は ModIs。ON の意味は関数と関係ない | fall | ᚠᛅᛚ（衝突あり） | — |
| FUNC 別案 | **verk** 中 | 「仕事、行い; 作品」 | Zoëga ✔ v.html。Wiktionary ON < \*werką | ON-att、予約語の使い方は coined | verk | ᚢᛁᚱᚴ | \*werką → ᚹᛖᚱᚲᚨ（再建） |
| RETURN | **skila** 動 | 「説き明かす…; s. e-u aptr 物を返す」 | Zoëga ✔ s.html。Wiktionary ON・アイスランド語 | *aptr* と合わせて ON-att。単独で「返す」は ModIs | skila | ᛋᚴᛁᛚᛅ | —（Wiktionary に祖語形なし） |
| RETURN 別案 | **aptr / aftr** 副 | 「戻って; 再び」 | Zoëga ✔ a.html。Wiktionary ON < \*aftrą | ON-att | aftur | ᛅᚠᛏᚱ | \*aftrą → ᚨᚠᛏᚱᚨ（再建） |
| TRUE | **satt**（*sannr / saðr* の中性） | 「本当の」 | Zoëga ✔ s.html。Wiktionary ON「sannr」< \*sanþaz | ON-att | satt | ᛋᛅᛏ（衝突あり） | \*sanþaz → ᛊᚨᚾᚦᚨᛉ（再建。男性形で中性形ではない） |
| FALSE | **ósatt**（*ósannr* の中性） | 「本当でない」 | 取得した Zoëga の ó のページになかった（そのページが欠けている可能性あり） | **未確認** | ósatt（未確認） | ᚢᛋᛅᛏ | — |
| FALSE 別案 | **rangt**（*rangr* の中性） | 「ゆがんだ; 誤った」（Zoëga は *rétt* と対にする） | Zoëga ✔ r.html。Wiktionary ON「rangr」< \*wrangaz | ON-att。「偽」より「間違い」 | rangt / rangur | ᚱᛅᚾᚴᛏ | \*wrangaz → ᚹᚱᚨᚾᚷᚨᛉ（再建、男性形） |
| Int | **tala** 女 | 「話; 数; （文法の）数」 | Zoëga ✔ t.html。*heill*「まるごとの」は Zoëga ✔ h.html | *tala*・*heill* は ON-att。*heiltala*「整数」は ModIs で**未確認**（辞書で確かめていない） | heiltala（未確認） | ᛏᛅᛚᛅ、heiltala → ᚼᛅᛁᛚᛏᛅᛚᛅ | \*talō → ᛏᚨᛚᛟ（再建） |
| Bool | — | — | 確かめた候補なし。sannr・satt からの造語は TRUE と衝突する | 未定 | 未確認 | — | — |
| String | **strengr** 男 | 「ひも、綱; 弓弦」 | Zoëga ✔ s.html。Wiktionary ON < \*strangiz。Wiktionary（アイスランド語 *strengur*、計算機） | ON-att、計算機の意味は ModIs | strengur | ᛋᛏᚱᛁᚾᚴᛦ | \*strangiz → ᛊᛏᚱᚨᚾᚷᛁᛉ（再建） |
| Float | **fljóta** 動 / **fleyta** 動 | 「浮かぶ」/「浮かべる」 | Zoëga ✔ f.html（両方） | 動詞は ON-att。*fleytitala*「浮動小数点数」は ModIs で**未確認** | fleytitala（未確認） | ᚠᛚᛁᚢᛏᛅ / ᚠᛚᛅᚢᛏᛅ | \*fleutaną → ᚠᛚᛖᚢᛏᚨᚾᚨ（再建） |
| Heap・Set・Map | — | — | 調べていない | 未定 | — | — | — |
| print（組み込み。後の段階） | **ríta / rita** 動 | ríta「(1) 引っかく、切る (2) 書く」、rita「書く（= ríta）」 | Zoëga ✔ r.html（両方） | ON-att | rita | ᚱᛁᛏᛅ（2語とも同じ綴り） | **原ノルド語で確かめた**: *waritu*（Järsberg 石）→ ᚹᚨᚱᛁᛏᚢ |
| print 別案 | **rísta** 動 | 「切る、刻む（r. rúnar）」 | Zoëga ✔ r.html。Wiktionary ON（Zoëga p.341） | ON-att | rista | ᚱᛁᛋᛏᛅ（衝突あり） | — |

### 衝突

Rista の中の衝突（CI で検査する）と、古ノルド語の別の語と同じ綴りになること（読みやすさの問題。CI では検査しない）を分けて書く。

1. ELSE *ella* ᛁᛚᛅ は *illa*「悪く」（Zoëga ✔ i.html）と同じ綴り。*annars* ならこの問題はない。
2. BREAK *hætta* ᚼᛅᛏᛅ は *hata*「憎む」（Zoëga ✔ h.html）と同じ綴り。
3. TRUE *satt* ᛋᛅᛏ は *sitja* の過去 *sat*（Zoëga ✔ s.html）と同じ綴り。とても短く、識別子とぶつかりやすい。
4. FUNC *fall* ᚠᛅᛚ は *fela* の過去 *fal*「隠した」（Zoëga ✔ f.html）と同じ綴り。
5. *binda* を鼻音なしで書くと ᛒᛁᛏᛅ になり、*bita* / *bíta*「噛む」と同じになる。鼻音を書く理由の1つ。
6. *rita* と *ríta* は同じ綴りだが、意味も同じなので害はない。
7. print の別案 *rísta* ᚱᛁᛋᛏᛅ は言語の名前「Rista」そのもの。組み込みの名前にすると、プロジェクト・モジュール・識別子の名前とぶつかる。
8. Int の *tala* は動詞「話す」でもあり、ᛏ は t・d の両方なので ᛏᛅᛚᛅ は *dala* とも読める。「数」の意味で変数の名前に選ばれやすい。
9. ルーンには大文字・小文字がない（決定 7 の終わりを見よ）。
10. 予約語どうし: 上の新フサルクの綴りどうしは同じにならない。ただし *satt* ᛋᛅᛏ と *ósatt* ᚢᛋᛅᛏ は先頭の ᚢ だけの差で、手書きの認識で読み違えやすい。*rangt* ᚱᛅᚾᚴᛏ にはこの問題はない（対になる *rétt* ᚱᛁᛏ は調査の表に出典の欄がなく、この ADR では未確認として扱う）。
11. 段階 1 の試案で *breyta* ᛒᚱᛅᚢᛏᛅ と *brjóta* ᛒᚱᛁᚢᛏᛅ を両方使うと、3文字目だけの差になる。そのため試案の BREAK は *slíta* にした（下）。

## 段階（1段ずつ別の PR）

### 段階 1 — 仕組み、`latin`、新フサルクの試案（オーナーの綴りの判断なしで実装できる）

- この ADR、`internal/lexicon`、`packs/`、`tools/packgen`、パックを受け取る `syntax`・`spatial`・`compiler` の `…In` 関数。既存の関数は `Latin()` を渡す包みにし、**動きは変えない**。
- `latin` パック（`stable`）: 今の予約語と型名。
- `younger-draft` パック（`draft`、ページと `rista packs` では「試案」と出す）: 全行 `adoption=candidate`。綴りは仕組みと試験のための仮のもので、採用の提案ではない。オーナーの判断（段階 4）で入れ替える。
  - 訳すのは予約語の 10 個だけ。型名（`Int` など）はラテン文字のまま（型名を訳すかは未定、オーナーの判断 3）。
  - 仮の綴り（上の表から、Rista の中で衝突しないもの、確かめた語を優先して選んだ）:

    | 意味 | 仮の綴り | 元の語 | 状態 |
    |---|---|---|---|
    | VAR | ᛒᚱᛅᚢᛏᛅ | breyta | 動詞 ON-att、「変数」は ModIs |
    | IF | ᛁᚠ | ef | ON-att |
    | ELSE | ᛅᚾᛅᚱᛋ | annars | ON-att |
    | FOR | ᛘᛁᚦᛅᚾ | meðan | ON-att |
    | BREAK | ᛋᛚᛁᛏᛅ | slíta | ON-att |
    | CONTINUE | ᚠᚱᛅᛘ | fram | ON-att、予約語の使い方は coined |
    | FUNC | ᚢᛁᚱᚴ | verk | ON-att、予約語の使い方は coined |
    | RETURN | ᛋᚴᛁᛚᛅ | skila | ON-att（*aptr* と合わせて）、単独は ModIs |
    | TRUE | ᛋᛅᛏ | satt | ON-att（*sat* と同じ綴り） |
    | FALSE | ᚱᛅᚾᚴᛏ | rangt | ON-att（「偽」より「間違い」） |

  - 翻字の鍵（brauta, if, anars, miþan, slita, fram, uirk, skila, sat, rankt）はすべて違う。
- 呼び出しはパックを明示する形だけ（Go の API と試験）。`auto`・CLI・WASM・ページは入れない。
- 試験（今の CI の `go test` で走る）:
  - 決定 7 の衝突と品質の検査すべて。生成物が最新であることの検査（`TestTablesUpToDate`）。
  - 単体: `Lookup`・`Form` の往復、`IdentRune` の境界（U+169F、U+16A0、U+16EA、U+16EB、U+16F0）、字母の外のルーン、文字体系を混ぜた識別子。
  - 意味の同値性: `examples/*.rist` と `internal/compiler/testdata` の全プログラムを各パックに変換し、(a) 位置を除いた AST（`ast.EqualIgnoringPos` を足すか、`Format(…, latin)` の出力で比べる）、(b) 実行の出力、(c) 生成した C++ の文字列が、`latin` と同じになること。
  - パックごとの parse-format-parse が不動点になること。
  - 変換の往復 `latin → younger-draft → latin` で文字列が同じになること。
  - 円: 試案のラベルの魔法陣を下ろした AST が、`latin` の魔法陣と同じになること。
  - 金の試験: `internal/syntax/testdata/packs/<pack>/*.rist`。
  - 否定: 明示したパックで別のパックの予約語、変換先の予約語と同じ識別子、空けておいたルーン、ないパックの id。
  - WASM の大きさを測って書く（この段階では JS の API は変えないが、`lexicon` と `…In` の分が入る）。
- 隠れたラテン文字の前提（誤りの文、`ast.typeNames`、`syntax/func.go` の `"Bool"` の比較、`ast` の `BREAK`・`CONTINUE`）を洗い出し、整形と円のラベルに出るものをパック経由にする。誤りの文はラテン文字のまま。

### 段階 2 — CLI と WASM の API

- `-pack`、`-to`、`rista packs`、`ristaConvert`、`ristaPacks`、選択肢のオブジェクト。
- `auto` の判定と、混ざったときの誤りは、オーナーが決定 6 を認めてから入れる。認めるまでは明示だけ。
- `scripts/check-wasm.mjs` で、各パックのプログラムを1つずつ評価し、TinyGo 版と標準 Go 版の結果が同じことを確かめる。

### 段階 3 — ページ

- パックの選択、変換、円のラベル、辞書の欄（決定 8）。
- 実行環境にルーンのフォントがない場合があるので、部分集合のフォントを同梱するか、代わりのフォントを指定する。

### 段階 4 — 綴りの採用（オーナーの判断のあと）

- オーナーが選んだ綴りで `younger` パックを作り、採った行を `adopted` にする。試案のパックは消すか残すかを決める。
- 古フサルクのパック（`elder`）は、ルーン学者のレビューのあとに入れる（*waritu* 以外はすべて再建形の翻字なので）。

### 後の段階（Phase 5）

- 組み込み関数のパックの綴り、識別子の翻字、ツールチップと学習の教材、ファイルの印、数字と結合ルーン、パックの綴りで書いた診断、時代の区別（原ノルド語と古ノルド語）。

各段で、gofmt・vet・test・race・TinyGo の WASM・`tools/check.sh`・`scripts/check-cpp.sh`（g++ と clang）・インタプリタと C++ の差分試験を通し、WASM の大きさの増分を測って書く。

## 選択肢

| | A. 字句の層だけ（提案） | B. AST にパックを持たせる | C. 前処理で文字列を置き換える |
|---|---|---|---|
| 形 | 綴り ↔ `Kind` の表。パーサ以降は変えない | ノードにパックを記録し、整形でそれを使う | 字句解析の前に、ルーンの語を英語の予約語に置き換える |
| 長所 | 意味の同値性が構造から保たれる。変更が `syntax`・`spatial` に閉じる | 元のパックで書き戻せる | 実装がいちばん小さい |
| 短所 | 変換でレイアウトが整え直される | 同じ意味の AST がパックで違ってしまう。型検査以降にも影響 | 文字列やコメントの中まで置き換えうる。誤りの位置がずれる。識別子との衝突を見分けにくい |

データの形の比較（TSV・JSON・TOML/YAML・Go のコードに直に書く）は決定 2 に書いた。Go のコードに直に書く案は、付帯情報（出典・状態）をレビューしにくく、ページの辞書と二重になるので採らなかった。

## 段階 1 で実装したこと（2026-12-08）

- `internal/lexicon`（依存なし。map も起動時の処理もない）、`packs/*.tsv`、`tools/packgen`（`go generate`。検査と表の生成は `internal/lexicon/packdata`、ホストだけ）。
- `syntax` の `NewLexerIn`・`ParseIn`・`ParseStmtIn`・`ParseHeaderIn`・`FormatIn`・`FormatStmtIn`・`FormatExprIn`・`Convert`、`spatial` の `LowerDiagramIn`・`FromProgramIn`、`compiler` の `CompileIn`。今の関数は `latin` を渡す包みで、出力・誤りの文・位置・円のラベルは変わらない（85 個のプログラムと 19 個の誤ったプログラムで、前後の CLI の出力が1バイトも違わないことをレビューで確かめた）。
- 決めたこと（この ADR の範囲の細部。オーナーの判断で変えうる）:
  - TSV の `-` は「当てはまらない」。`#` で始まる行は注釈。
  - 翻字の鍵は、各ルーンの最初の音価（ᚬ は ą、ᛦ は ʀ）。ASCII は大文字・小文字を区別する（`if` は ᛁᚠ とぶつかるが、`IF2` はぶつからない）。
  - 古フサルクの字母は上に挙げた 23 文字（ᛇ は入れていない）。ルーンの識別子に数字と `_` を使える。
  - 同じパックへの `Convert` は整え直すだけで、識別子を断らない。字句解析は、ルーンのパックで予約語と同じ翻字の ASCII の識別子（`sat` と ᛋᛅᛏ）を受けるので、ほかのパックへの変換だけで断る。受ける字句解析のほうを断る形にするかは、オーナーの判断 5 にあわせて決める。
  - 試案の行の `attestation=attested` は語形について。予約語の意味（VAR の「変数」、RETURN の単独の「返す」）が現代語であることは `note` に書いた。`period=ON` は、表の ON-att から導いた。
- まだのもの: 誤りの文はラテン文字のまま（`expected IF or {` など）。同じプログラムでも予約語の長さが違うので、誤りの列はパックで違う。ルーンの識別子を持つ生成 C++ は g++・clang で手で確かめただけで、ゴールデンはない。

## 段階 2 で実装したこと（2026-12-08）

- CLI: `cmd/rista/args.go`（`parseArgs`、使い方、`rista packs`）。`run`・`check`・`cpp` は `CompileIn`、`fmt` は `syntax.Convert` を通す（`-to` がないときは同じパックへの変換で、整え直すだけ）。旗は命令と FILE の間に置く。`-` で始まる最初の引数は旗として読み、`rista run -- -x.rist` でそのファイルを開く。旗の誤り・知らないパック・`-to` を `fmt` 以外に付けたときは終了コード 2。
- WASM: `ristaEvaluate(src, input?, {pack})`・`ristaEvaluateCircle(circle, input?, {pack})`・`ristaCircleTree(src, {pack})`・`ristaConvert(src, from, to)`・`ristaPacks()`。選択肢がない・`undefined`・`null`・`pack` がない・`pack: null` は `latin`。入力の位置にオブジェクトを渡すと `{error: "input must be a string; options go third"}`（黙って `latin` で動かさない）。`web/wasm.mjs` の `run`・`tree`・`runCircle`・`convert`・`packs`。
- 試験: `cmd/rista/packs_test.go`、`scripts/check-wasm-packs.mjs`（各パックで変換・実行・逆変換、円の木→レイアウト→下ろしの往復、選択肢の誤り、TinyGo 版と標準 Go 版の一致）。レビューで、旗なしの CLI が前と1バイトも違わないこと（791 通り）を確かめた。
- まだのもの: `auto`（決定 6）。選択肢の `pack` を読むときに JS の getter が投げた例外は、`{error}` でなく例外として呼び出し側に出る（`diagramFromJS` と同じ、前からの形）。

## 段階 3 で実装したこと（2026-12-08）

- ページ: `web/packs.mjs`（DOM なしの処理: 切り替え `switchPack`、例の変換 `exampleIn`、辞書の綴り・出典の規則）、`web/dictionary.mjs`（「辞書」の欄）、`app.mjs`・`index.html`・`style.css`。パックの選択はエディタの上。試案は選択肢に「（試案）」、横に「試案」の印。切り替える前から「変換でレイアウトが整え直される」と書いておき（この注意は消さない）、変換のあとは別の行で知らせる。同じパックを選び直しても何もしない。断られたら文字と前のパックをそのまま残し、理由を出す。空のエディタは変換せずに切り替える。実行・円の木・円からの実行に `{pack}` を渡す。円の IF・ELSE・FOR の印は辞書の綴りで見分ける。例は `latin` で書いたまま、ほかのパックでは変換して入れる。`latin` のときの動きは前と同じ。JSON の魔法陣データの欄は `latin` のまま（見本が `latin` のため）。
- 辞書: `tools/packgen -dict DIR` が `packs/<id>.tsv` の全列と `source_url`（出典の列全体がリンクにできる https の URL のときだけ、それ以外は空）を `<id>.json` に書く。リンクにできる URL の規則は `packdata.SourceURL` だけで決める: ASCII（非 ASCII はパーセントエンコード）、小文字のホスト、ユーザー・ポートなし、パスつき（少なくとも `/`）、`.`・`..` の区切りなし、ブラウザが書き換えない形。`http://`・`https://` で始まるのに規則に合わない出典は、データの検査で理由つきで止める。ページの `sourceLink` も同じ形を確かめ、両方を `internal/lexicon/packdata/testdata/source-urls.tsv` の同じ例で試す。WASM（432,851 バイト）は変わらない。`zz_tables.go` も変わらない。値はすべて `textContent` で入れ、リンクは https だけ。attested・reconstructed・coined は色と文字（✓ 史料あり・* 再建形・+ 新造）と枠の線で分ける。今のデータの出典は「Zoëga ✔ b.html」のような文なので、リンクになる行はまだない。
- フォントは同梱せず、`--runic`（Noto Sans Runic、Segoe UI Historic など）を指定した。
- 試験: `scripts/check-page.mjs`（`packs.mjs` を Node で）、`scripts/check-dictionary.mjs`（JSON の行数・列・鍵、`source_url` が Go の書いたとおりページでリンクになること、辞書の綴りと WASM の変換の一致）、`check-wasm-packs.mjs` に各例を各パックで実行・往復。`scripts/check-page-browser.mjs`（Playwright があるときだけ。組み立てた `dist` をブラウザで開き、辞書の悪意ある行が文字のままであること、試案での実行・円、断られた切り替え、円の見出し、例の変換を確かめる）。

## 段階 4 で決めたこと（2026-12-11）

オーナーは 2026-12-11 に、ルーンの綴りの決まりと各語の綴りを開発側に任せた（「綴りとか決まりの話は、すごい、調べて決めてほしい」）。開発側が調べて決め、根拠・出典・残る疑問を [0016-stage4-spelling.md](0016-stage4-spelling.md) に書いた。要点:

- **パック**: `younger-draft`（試案）を、採用した綴りだけのパック `younger`（status stable）に置き換えた。`packs/younger.tsv` の行はすべて adopted で、出典の URL を持つ。`younger-draft` は公開していないので、互換のための別名は残さない。
- **綴りの決まり（問い 7）**: 母音の長さと重子音は書かない。e は ᛁ、ei は ᛅᛁ、au・ey は ᛅᚢ、jó・jú は ᛁᚢ。ゲルマン祖語 \*-z 由来の語末の r は ᛦ（t・d・ð・þ・s・l・n の後は ᚱ）。ここまではルーン碑文のデータベース（SRD）の多数派。閉鎖音の前の鼻音を書く、ǫ を ᚬ で書く、点つきルーンを使わない、は読みを一つに決めるための Rista の規則化。
- **長枝か短枝か（問い 5）**: 正規形は長枝。短枝の入力を長枝に正規化するのは別の PR（未実装）。
- **型名（問い 3）**: ルーンのパックでは訳す（`latin` はそのまま）。
- **語の選び方（問い 9）**: 碑文にある語 ＞ 古ノルド語にある語 ＞ 現代アイスランド語の計算機の用語 ＞ 造語。同じ順位では、ほかの予約語と1ルーンの差になるものを避ける。古ノルド語のふつうの語と同じ綴りになることは、避けられないので記録だけにする。
- **各語（問い 8）**:

| 意味 | 語 | 綴り | 意味 | 語 | 綴り |
|---|---|---|---|---|---|
| VAR | breyta | ᛒᚱᛅᚢᛏᛅ | Int | heiltala | ᚼᛅᛁᛚᛏᛅᛚᛅ |
| TRUE | satt | ᛋᛅᛏ | Bool | rökgildi | ᚱᚬᚴᛁᛚᛏᛁ |
| FALSE | ósatt | ᚢᛋᛅᛏ | String | strengr | ᛋᛏᚱᛁᚾᚴᛦ |
| IF | ef | ᛁᚠ | Float | fleytitala | ᚠᛚᛅᚢᛏᛁᛏᛅᛚᛅ |
| ELSE | annars | ᛅᚾᛅᚱᛋ | Heap | hrúga | ᚼᚱᚢᚴᛅ |
| FOR | meðan | ᛘᛁᚦᛅᚾ | Set | mengi | ᛘᛁᚾᚴᛁ |
| BREAK | slíta | ᛋᛚᛁᛏᛅ | Map | vörpun | ᚢᚬᚱᛒᚢᚾ |
| CONTINUE | fram | ᚠᚱᛅᛘ | | | |
| FUNC | verk | ᚢᛁᚱᚴ | | | |
| RETURN | skila | ᛋᚴᛁᛚᛅ | | | |
| STRUCT | smíð | ᛋᛘᛁᚦ | | | |
| CLASS | kyn | ᚴᚢᚾ | | | |
| NIL | ekki | ᛁᚴᛁ | | | |

- **STRUCT（2026-12-11 追加）**: ADR 0015 のレコードで予約語が 18 個になった。smíð「技の作品、構造物」を同じ手順で選んだ（[0016-stage4-spelling.md](0016-stage4-spelling.md) の追記）。FOR ᛘᛁᚦᛅᚾ と ᛘᛁᚦ を共有する。
- **CLASS・NIL・SELF・INTERFACE（2026-12-14 追加）**: オーナーが綴りの委任を ADR 0024 の新しい予約語にも広げた（D0024-13）。同じ手順で、CLASS は kyn「種類、種」ᚴᚢᚾ、NIL は ekki「何もない」ᛁᚴᛁ（碑文 Sö 174 iki）を採り、`packs/younger.tsv` を adopted にした。まだ予約語でない SELF は sjálfr ᛋᛁᛅᛚᚠᛦ（碑文 Öl 39 sialfR）、INTERFACE は viðmót ᚢᛁᚦᛘᚢᛏ（現代アイスランド語の計算機の「インターフェース」）に決め、使う段階（ADR 0024 の段階 2・4）まで表には入れないことにした。SELF は段階 2、INTERFACE は段階 4（どちらも 2026-12-14）で予約語になり、`packs/younger.tsv` に adopted の行を足した。NIL ᛁᚴᛁ は IF ᛁᚠ・Set ᛘᛁᚾᚴᛁ と編集距離 2（[0016-stage4-spelling.md](0016-stage4-spelling.md) の追記 2026-12-14）。

- **残る危険**: TRUE ᛋᛅᛏ と FALSE ᚢᛋᛅᛏ は1ルーンの差で、TRUE が FALSE の末尾と一致する。字句解析は最長一致なので線形の文では曖昧にならないが、手書きの認識では取り違えうる。ADR 0020 の確認（人がすべての要素を確かめるまで実行しない、オーナーの答え 2026-12-11）で止める。認識の試験で取り違えが出たら、FALSE を *rangt* ᚱᛅᚾᚴᛏ に替える。
- **まだのこと**: ルーン学者のレビュー、短枝の正規化、古フサルクのパック（問い 10）、FUNC を公式の訳語 *fall* にするか（根拠の強さは verk と大差ない）。

## 欠点

- 変換でレイアウトが整え直される（今の `fmt` と同じ）。
- ルーンには大文字・小文字がなく、予約語と識別子を見た目で区別できない。予約語の表と衝突の検査に頼る。
- 古フサルクと新フサルクは文字を多く共有するので、文字体系ではパックを見分けられない。
- 語彙に学術的な誤りが入りうる。調査は主に Zoëga のオンライン翻刻と Wiktionary によるもので、Cleasby–Vigfusson・ONP・Íðorðabankinn は見ていない。新フサルクの鼻音・重子音の扱い、e を ᛁ で書くことは Rista の選択で、出典がない。
- 予約語の綴りが、古ノルド語の別の語と同じになる（*satt* / *sat* など）。読む人が取り違えうる。
- WASM がわずかに大きくなる。
- WASM の API に省略できる引数が増える。今の呼び方が動くことを試験で確かめる必要がある。
- 試案のパックを出すと、試案の綴りが広まって既成事実のようになるおそれがある。「試案」の印と `candidate` の状態で区別する。

## 見直し条件

- オーナーが下の判断をしたとき（この ADR を書き直す）。
- WASM の増分が +15 KB を超えたとき。
- 組み込み関数や型名をパックで訳すとき（型検査の名前の扱いに触れる）。
- 数字の表し方が決まったとき（識別子に使えるルーンの範囲が変わる）。
- ルーン学者のレビューや、調べられなかった辞書（Cleasby–Vigfusson・ONP・Íðorðabankinn）で、候補の状態や綴りが変わったとき。
- 識別子の翻字や、ファイルの印を入れるとき。

## オーナーに決めてほしいこと

1. パックの決め方: 明示と `auto` の判定（提案）か、ファイルの中の印か。印ならその書き方。
2. （**答えなし・不要** 2026-12-11: 段階 4 で試案を採用したパックに置き換えた）試案のパック（段階 1 の `younger-draft`）を、各語の承認の前に出してよいか。
3. （**答え** 2026-12-11、オーナーの委任で開発側が決めた: 型名は訳す。組み込み関数はまだ訳さない）組み込み関数と型名（`Int` など、`Heap`・`Set`・`Map` も）をパックごとに訳すか、今の名前のままにするか。
4. ルーンの識別子をパックの字母に限るか。ルーンのパックの中で ASCII の識別子を使ってよいか。
5. （**答え** 2026-12-11、委任: 長枝。短枝は長枝に正規化する）衝突の検査に使う翻字の決まり。新フサルクの長枝か短枝か。
6. 2つのパックで同じ綴りを、意味が同じときだけ許すか（提案）。
7. （**答え** 2026-12-11、委任: 「段階 4 で決めたこと」）ルーン綴りの決まり: e を ᛁ で書く、鼻音を書く、語末の \*-z 由来の r を ᛦ で書く、ei・ey・jó の書き方。
8. （**答え** 2026-12-11、委任: 「段階 4 で決めたこと」の表）各予約語の綴り。とくに次。
   - VAR: *breyta*（「変数」は現代語の意味）か *binda*（束縛）か。
   - ELSE: *ella*（*illa* と同じ綴り）か *annars* か。
   - BREAK: *hætta*（*hata* と同じ綴り）か *brjóta* か *slíta* か。
   - CONTINUE: *halda (áfram)*（「続ける」の意味は未確認）か *fram* か。
   - FUNC: 現代語の計算機の用語 *fall*（古ノルド語の意味は違う、*fal* と同じ綴り）か *verk* か。
   - TRUE・FALSE の対: *satt*・*ósatt*（*ósatt* は未確認）か、*rétt*・*rangt*（*rétt* は未確認）か、別の組か。
   - Bool・Int・Float・String の型名（*heiltala*・*fleytitala* は未確認、Bool は候補なし）。
9. （**答え** 2026-12-11、委任: 碑文 ＞ 古ノルド語 ＞ 現代語の計算機用語 ＞ 造語）古ノルド語で確かめた語を優先するか、現代アイスランド語の計算機の用語を優先するか（*fall* と *verk* のような場合の方針）。
10. 古フサルクのパックを入れるか。入れるなら、再建形の翻字であることをどう示すか。
11. WASM の大きさの目安（+15 KB）。段階 2 で合計 +21,764 バイトになり超えた。認めるか、`ristaConvert` を WASM から外すか、衝突の検査を軽くするか。
