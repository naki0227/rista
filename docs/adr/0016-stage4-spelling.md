# ADR 0016 段階 4 — 新フサルク（長枝）の綴りの決定

- 状態: 決定（2026-12-11）。オーナーが綴りの決まりと各語の綴りを開発側に任せた（「綴りとか決まりの話は、すごい、調べて決めてほしい」）。答えた問いは ADR 0016 の 3・5・7・8・9。
- 実装: `packs/younger.tsv`（`packs/younger-draft.tsv` を置き換えた）。
- ルーン学者のレビューはまだ受けていない。見直し条件は ADR 0016 の「見直し条件」と、下の「確かめられなかったこと」。
- 本文は 3 つの調査と 2 人のレビューの結果で、出典の URL と引用は調査とレビューで実際に読んだものだけ。割合の数字は機械的な集計で、再集計していない。
- 300 行を超える理由: 出典の引用・碑文の例・レビューの記録を、要約せずにそのまま残すため。

この節は 2026-12-11 の調査をまとめたものです。元は3つの報告（綴りの決まり、語彙、現代アイスランド語と碑文）で、それを2人のレビュアーが確かめ、その結果で直しました。出典は、報告かレビュアーが実際に読んだものだけです。レビュアーが確かめられなかった引用は削るか、**未確認** と書きました。

**SRD の帰属**: 碑文の例は Samnordisk runtextdatabas（http://www.nordiska.uu.se/forskn/samnord.htm）から取りました。ページ上のライセンス名は "Open Database License" と "Database Contents License" です。配布ページ https://www.runforum.nordiska.uu.se/en/srd/ には次の文があります（レビュアーが文字どおり確認）。

> "When quoting or re-using information from the Scandinavian Runic-text Database, you are required to refer to the database by naming it and linking to its web site (http://www.nordiska.uu.se/forskn/samnord.htm) on each occasion"

そのため packs/younger.tsv のヘッダにも、同じ名前とリンクを書きます。

**使ったデータ**
- Rundata 2.5 の配布 zip（http://www.runforum.nordiska.uu.se/filer/rundata_2-5.zip）
  - https へ転送され、200・3,017,138 バイトで取得できました。
  - ただし SRD の英語ページからこの zip へのリンクは見つかっていません。
- Rundata-net の SQLite（https://rundata.info/ 、版 `runes.b49815fc5a69.sqlite3?v=20261025-commons-reviewed-import`）
  - 碑文のページは https://rundata.info/inscription/<id>/ で確かめました。
- 割合の数字は機械的に集計したおおよその値です。**レビューでは集計し直していません**。

**状態の書き方**
- **RUN** = ルーン碑文にある（SRD で確かめた）。長枝か短枝かも書きます。
- **ON** = 古ノルド語の辞書・散文にある
- **ModIs** = 現代アイスランド語
- **再建**
- **coined** = Rista の新しい使い方。予約語や型名として使うことは、どの語でも Rista が割り当てたものです。

---

## 判断 7 — ルーン綴りの決まり

**決定**

| 音 | 綴り | 根拠の種類 |
|---|---|---|
| e・é | ᛁ | 多数派（点なし碑文） |
| æ | ᛅ | 多数派 |
| a・á | ᛅ | 多数派 |
| o・ó・u・ú・y・ý・œ・ø | ᚢ | 多数派 |
| ǫ | ᚬ | 規則化 |
| ei | ᛅᛁ | 多数派 |
| au | ᛅᚢ | 多数派 |
| ey | ᛅᚢ（au と同じ） | 最多（48%。過半数ではない） |
| jó・jú | ᛁᚢ | 多数派 |
| ja | ᛁᛅ | 多数派 |
| jǫ | ᛁᚬ | 規則化 |
| g・k | ᚴ | 多数派 |
| d・t | ᛏ | 多数派 |
| b・p | ᛒ | 多数派 |
| 古アイスランド語の pt | ᚠᛏ | 多数派 |
| ð・þ | ᚦ | 多数派 |
| v | ᚢ | 多数派 |
| j | ᛁ | 多数派 |
| h | ᚼ（書く） | 多数派 |
| 閉鎖音の前の鼻音（ng・nk・nd・nt・mb・mp） | 書く | 規則化 |
| ゲルマン祖語 \*-z 由来の語末の r | ᛦ。ただし t・d・ð・þ・s・l・n の直後は ᚱ | 東ノルド語の長枝の多数派 |
| ほかの r | ᚱ | 多数派 |
| 重子音、および同じルーンが続く場合 | 1文字 | 重子音は多数派。語の内部の境目（例: rök＋gildi）への拡張は規則化 |
| 母音の長さ | 書かない | 多数派 |
| 点つきルーン | 使わない（16文字に限る） | 規則化 |

**理由と出典**

1. **長さと重子音**
   - Wikipedia "Younger Futhark"（https://en.wikipedia.org/wiki/Younger_Futhark）に次の文があります。
     > "the writing custom avoided carving the same rune consecutively for the same sound, so the spoken distinction between long and short vowels was lost in writing."
   - SRD では、重子音を1文字で書く例が 99.5% でした。例は Sö 179 の **sun sin** = son sinn です。
   - 長さを書かない例として、Sö 179 の **kafu** = gáfu があります。
   - 母音字を重ねて長母音を書いた例は、長母音を含む 5,177 語のうち 12 語だけでした。ただし、その12語の具体例は確かめていません。
   - 語の内部の境目で同じルーンが続く場合（k＋g → ᚴᚴ）も1文字にします。これは上の書き方を広げた Rista の規則化です。

2. **e → ᛁ**
   - SRD の点なし碑文では、e は i が 53%、a が 33% でした。é は i が 97% です。
   - 例は Sö 179 の **lit** = lét と **þinsa** = þenna です。
   - 前の版では eptir の数（eftiR 250・iftiR 213）を挙げていました。これは点つきルーンを含めると e の方が多いことを示す数で、上の主張の例にはならないため削りました。

3. **ei・au・ey・jó**
   - **ei**: ai が 47%、i が 42% でした。
     - 例は Sö 179 の **raisa : stain** = reisa stein です。
     - i は、東ノルド語で後に単母音になった形です。西ノルド語の語彙に合うのは ai の方です。
   - **au**: au が 77% でした。
     - 例は Öl 31 の **auþbiarn** です。
     - ok も auk と書く例が 817 件あります。
   - **ey**: au が 48% で最多でした。例は Ög 8 の **auint** = Eyvind です。
   - **jó・jú**: iu がそれぞれ 60% と 83% でした。
     - 例は Ög 43 の **hiu** = hjó と U 4 の **iuta** = Júta です。
     - どちらの碑文も rundata.info では "Rune type short-twig" です。
     - 長枝の割合は全体の数字の中に含まれていますが、この2例自体は短枝の碑文です。

4. **ǫ → ᚬ（Rista の規則化。碑文の多数派ではない）**
   - 碑文で ǫ を書く多数派は a（78%）です。
   - ᚬ を使う例もあります。Sö 115 の **foþur** = fǫður と、N 29 の **lantom** = lǫndum です。
   - ヴァイキング時代の ᚬ は、主に（鼻音化した）a を表していました。Wikipedia "Old Norse orthography"（https://en.wikipedia.org/wiki/Old_Norse_orthography）の同じ段落に次の文があります。
     > "the transliteration mon represents Old Norse man in a runestone from Bällsta, and hon represents Old Norse han in the Frösö Runestone"
   - 前の版はこの記事の "the u-umlauted a represented by ǫ is not usually considered, but rendered as the underlying a" を引いていました。しかしこれは、ルーン東ノルド語を正規化するときの約束（"In this standard"）についての文です。ᚬ＝ǫ の根拠にはならないので、根拠から外しました。
   - それでも ᚬ を ǫ だけに使うのは、母音を一対一に対応させて読みを一つに決めるためです。これは歴史的な綴り方ではなく、Rista の約束です。
   - 翻字の約束は Wikipedia "Runic transliteration and transcription"（https://en.wikipedia.org/wiki/Runic_transliteration_and_transcription）に従います。
     > "The ansuz rune is always transliterated as o from the Younger Futhark"

5. **鼻音を書く（規則化）**
   - 碑文の多数派は書きません。
     - ŋ を省く例が約 2/3 です。例は DR 41・DR 42 の **kunukR** = konungr と、Sö 179 の **trikila** = drengila です。
     - m の後の b を省く例が 86% です。例は DR 41 の **kubl** = kumbl です。
     - Schulte の論文（https://journals.lub.lu.se/anf/article/download/11745/10424/26920）に、OCR で "X denotes /k/, /g/, /r/ as well as /nk, ng/ (with the nasal omitted before obstruents)" とあります。
       - OCR のテキストでは "/r/" ですが、文脈から /ŋ/ の誤認識と判断しました。
       - この論文の主題は古フサルクから新フサルクへの変化で、この文は付随的な記述です。
   - 一方で、書く例もあります。
     - Sö 179 の **inkuars** = Ingvars
     - DR 6 の **a enklanti** = á Englandi。この碑文は点つきの e を使うので、16文字の体系の例としては参考程度です。
     - DR 56・Öl 52 の **kumbl**
     - n の後の d・t は書く例の方が多く、63% でした。例は Sö 179 の **sirk:lan:ti** です（翻字には区切りが入っています）。
   - 鼻音を省くと、別の語と同じ綴りになる組が増えます（例: binda ᛒᛁᛏᛅ = bíta）。プログラムは一意に読めることを優先するので、例のある「書く」方を採ります。
   - 鼻音を省いた歴史的な綴りを別名として受け入れることもしません。

6. **語末の r（\*-z 由来）**
   - Wikipedia "Old Norse"（https://en.wikipedia.org/wiki/Old_Norse）では2つの文に分かれて書かれています。
     > "The Old East Norse /ʀ/ …"
     > "It descended from Proto-Germanic * z and eventually developed into /r/, as had already occurred in Old West Norse."
   - Wikipedia "Proto-Norse language"（https://en.wikipedia.org/wiki/Proto-Norse_language）にも次の文があります。
     > "The sound was still written with its own letter in runic Old East Norse around the end of the first millennium."
   - SRD では、母音の後の東ノルド語の R を ᛦ で書く例が 80% でした（デンマークでは 92%）。歯音の後は約 90% が ᚱ で、例は DR 42 の **haraltr** です。
   - この点では報告の意見が分かれました。
     - 反対の意見: ノルウェーのヴァイキング時代の碑文は r 49件・R 0件なので、アイスランド語の語彙なら ᚱ がよい。
     - 決定: このパックは長枝で、長枝は主にデンマーク・スウェーデンの石碑の書き方です。それと一貫させるために ᛦ を採ります。
   - \*-z は再建形です。
   - 今回の語彙で影響を受けるのは strengr だけです。

7. **点つきルーン**
   - ヴァイキング時代の碑文の 40% が点つきルーンを含みます。
   - このパックは16文字の体系なので使いません（規則化）。

8. **語の区切り**
   - 綴りの決まりには含めず、字句解析の別の判断に回します。
   - ただし後の「衝突」の節のとおり、区切りを省くと TRUE と FALSE が曖昧になります。そのため、その判断では「予約語の前後に区切り（空白・᛫・᛬）を必ず置く」ことを条件にします。

**ADR の書き換え**: 前の「Rista の選択（出典のある規則ではない）」を、次の2つに分けて書き換えます。
- **SRD で確かめた多数派**（割合は未再集計）: e→ᛁ、ei→ᛅᛁ、jó/jú→ᛁᚢ、\*-z→ᛦ、重子音、長さ
- **最多だが過半数ではない**: ey→ᛅᚢ
- **Rista の規則化**（碑文には少数例あり）: 鼻音を書く、ǫ→ᚬ、jǫ→ᛁᚬ、点つきルーンを使わない、境目で続く同じルーンを1文字にする

## 判断 5 — 衝突の検査に使う形（長枝か短枝か）

**決定**
- 正規形は長枝にします。
- 短枝の入力は、衝突を検査する前に長枝へ正規化します。対応は ᚭ→ᚬ、ᚽ→ᚼ、ᚿ→ᚾ、ᛆ→ᛅ、ᛌ→ᛋ、ᛐ→ᛏ、ᛓ→ᛒ、ᛙ→ᛘ、ᛧ→ᛦ です。
- 正規化の実装は別の PR にします。

**理由**
- Wikipedia "Younger Futhark" に次の文があります。
  > "A general opinion is that the difference was functional, i.e. the long-branch runes were used for documentation on stone, whereas the short-twig runes were in everyday use for private or official messages on wood."
- 同じ記事には "The difference between the two versions has been a matter of controversy." ともあり、異論があることも書かれています。
- 綴りの決まり（ᛦ・ᚬ・ᛅ の割り当て）は、長枝の碑文の数に基づいています。
- 一方で、短枝の碑文もあります（Rök = Ög 136、N 29、Maeshowe、Hs 7、Ög 43、U 4）。この文書の RUN の証拠にも短枝のものが含まれます。手書きでの入力も考えて、短枝は正規化して受け入れます。

## 判断 3 — 型名を訳すか

**決定**
- ルーンのパックでは訳します。
- `latin` パックでは今の `Int`・`Bool`・`String`・`Float`・`Heap`・`Set`・`Map` を残します。

**理由**
- 訳さないと、ルーンの文の中にラテン文字が混ざります。そうなると認識器もラテン文字を扱わなければなりません。
- 訳語には現代アイスランド語の計算機・数学の用語を使い、状態は ModIs とします。
- 型名として使うこと自体は coined です。

## 判断 9 — 語を選ぶ方針

**決定**: 優先する順は次のとおりです。

**RUN（意味が近いもの）＞ ON（意味が近いもの）＞ ModIs の計算機・数学の用語 ＞ coined**

同じ順位の候補が複数あるときは、次の順で選びます。
1. ほかの予約語と1ルーンの差にならない。また、ほかの予約語の先頭・末尾の部分にならない。
2. 綴りが判断7の規則だけで決まる。
3. 計算機の講義や Tölvuorðasafn で使われている。

**同じ綴りの古ノルド語は、もう選ぶ基準にしません。**
- レビューで、VAR・HEAP・BREAK・RETURN・FUNC にも同じ綴りのふつうの語があると分かりました（後の節を参照）。
- 16文字の体系では、同じ綴りの語を避けることはほぼできません。前の版はこの基準で ella と hætta を退けながら、ほかの語には当てておらず、一貫していませんでした。
- そこで同じ綴りの語は、記録するだけにします。

**理由**
- 碑文と辞書のある語は、歴史的に確かめられる度合いが最も高いからです。
- 古ノルド語にない概念（型名）には、現代アイスランド語が古ノルド語の語根から作った用語を使います。

## 判断 8 — 各語の綴り

各語の出典の引用は、次のページのものです。
- Zoëga: https://norse.ulver.com/dct/zoega/<文字>.html
- Cleasby–Vigfusson（以下 CV）: https://norse.ulver.com/dct/cleasby/<文字>.html
- HÍ: アイスランド大学の Python 講義ノート https://cs.hi.is/python/kafli04/
- Tölvuorðasafn の更新リスト: https://www.sky.is/index.php?id=2&view=category
  - ページの見出しは "Ný og uppfærð orð í Tölvuorðasafninu" です。
  - 本文には "Orðanefnd Ský vinnur stöðugt að því að þýða orð … og setja inn í Tölvuorðasafnið sem er hluti af Íðorðabanka Árnastofnunar" とあります。
  - 推奨する語を先に書き、別の形を括弧に入れる書き方です。例: "code (encode) kóða (kóta)"

**VAR — breyta ᛒᚱᛅᚢᛏᛅ**
- 状態: 動詞は ON、名詞「変数」は ModIs です。RUN はありません。
- 出典:
  - Zoëga b.html: "breyta (-tta, -ttr), v. (1) to change, alter"
  - CV b.html: "BREYTA, tt, [braut, via], to alter, change"
  - HÍ: "Breyta (variable) er nafn á minnishólfi í tölvu, þar sem geyma má gildi (value)."
  - Tölvuorðasafn の更新リスト: "class variable klasabreyta"
- 同じ綴りの語: brauta（braut「道」の属格複数）。Zoëga b.html "brauta-mót , n. meeting of roads"
- binda（束縛）は採りません。予約語としての使い方が coined になり、根拠の順位が下がるからです。

**TRUE — satt ᛋᛅᛏ**
- 状態: ON・ModIs。RUN は短枝の碑文と、n を書く綴りにあります。
- 出典:
  - Zoëga s.html: "sannr (sónn, satt), a. (1) true"
  - Sö 175: "**sant** iaR · þet · sum sakat uaR"（Satt er þat sem sagt var）https://rundata.info/inscription/so-175/
    - 綴りは sant で、n を書いています。ᛋᛅᛏ とは同じではありません。
  - Or Barnes4（Maeshowe、"Rune type short-twig"、12世紀半ば）: "þat · man · **sat** · er (·) ek · sæhe" https://rundata.info/inscription/or-barnes4/
    - 翻字は sat で同じですが、原文は短枝です。長枝の ᛋᛅᛏ と同じになるのは、短枝を正規化した後だけです。
  - is.wikipedia「Tvígildislögmálið」（https://is.wikipedia.org/wiki/Tvígildislögmálið）: "(P eða ekki-P) er satt."

**FALSE — ósatt ᚢᛋᛅᛏ**
- 状態: ON・ModIs。RUN はありません。
- 出典:
  - CV u3.html: "ú-sannr, adj. untrue; úsatt, Fms. vi. 163, vii. 242, xi."
  - Zoëga uu.html: "úsannr, a. (1) untrue"
  - Zoëga oo.html: "ó-, the negative prefix un-. See ‘ú-’."
  - is.wikipedia（同じ記事）: "(P og ekki-P) er ósatt."
- ó と ú はどちらも ᚢ で書くので、綴りは ᚢᛋᛅᛏ の1つに決まります。
- **残る問題**
  - ᛋᛅᛏ との差は先頭の ᚢ 1つだけで、ᛋᛅᛏ は ᚢᛋᛅᛏ の末尾とも一致します。
  - 別案の rangt ᚱᛅᚾᚴᛏ なら、この問題はありません（Zoëga r.html: "rangr, a. (1) wry, crooked … (2) wrong"）。
  - それでも satt・ósatt を採るのは、rangt の意味が「間違い」であって真理値ではないからです。satt・ósatt は ON にあり、現代の論理学の用語でもあります。
- **代わりに加える要件**
  - 認識器: TRUE・FALSE のリテラルは、確かな度合いによらず、必ず利用者に確認させます。
  - 字句解析: 予約語の前後に区切りを必ず置くことにします（判断7の8）。
  - 認識器の試験で取り違えが出たら、FALSE を rangt に替えます。

**IF — ef ᛁᚠ**
- 状態: ON。RUN は短枝の碑文と、時代・地域が不明な碑文にあります。
- 出典:
  - Zoëga e.html: "ef (older form if), conj. (1) if, in case"
  - Hs 7（"Rune type short-twig"、9世紀）: "…auk alt aiku i uarR **if** an hafsk aki rit furiR" https://rundata.info/inscription/hs-7/
  - G 393: "kut : iR : raþa : **if** · þiet" https://rundata.info/inscription/g-393/
    - ルーンの種類はレビューで確かめていません。
- 2ルーンと短いですが、根拠の強さを優先して避けません。

**ELSE — annars ᛅᚾᛅᚱᛋ**
- 状態: ON・ModIs（計算機）。語幹の annarr は RUN（Vg 197 "anar" https://rundata.info/inscription/vg-197/）。
- 出典:
  - Zoëga a.html: "annars, gen. from ‘annarr’, used as adv. otherwise, else"
  - HÍ: "ef-þá-annars (if-then-else)"
- ella ᛁᛚᛅ は採りません。理由は次のとおりで、前の版の「illa と同じ綴り」は判断9の変更で理由から外しました。
  - 計算機の用語として使われているのは annars です。
  - ᛁᛚᛅ は IF ᛁᚠ と先頭が同じで、編集距離は2です。

**FOR（while）— meðan ᛘᛁᚦᛅᚾ**
- 状態: RUN・ON。ModIs の説明文にも使われています。
- 出典:
  - Zoëga m.html: "m. at, m. er (es), as long as, while, whilst"
  - U 114: "at minum · mana ' **miþan** · min li[fa]" https://rundata.info/inscription/u-114/
  - G 343: "eu : **miþan** : uaralt : uakiR" https://rundata.info/inscription/g-343/
  - HÍ: "…halda áfram að endurtaka meðan tiltekið skilyrði er uppfyllt"
- 綴りは碑文の翻字とまったく同じです。

**BREAK — slíta ᛋᛚᛁᛏᛅ**
- 状態: ON。語形（過去形）は RUN です。
- 出典:
  - Zoëga s.html: "slíta … (1) to snap, break … (3) fig. to break, break off, with acc.; s. þing, to break off, dissolve a meeting"
  - U Fv1912;8: "fuhl × ualua × **slait** × (f)aluon" https://rundata.info/inscription/u-fv1912-8/
    - 文脈は "The bird tore apart the pale thief" で、意味は「引き裂く」です。"break off" の意味での例ではありません。
- 同じ綴りの語: slétta「平らにする／平地」、sletta「はね散らす」（Zoëga s.html）
- ほかの候補を採らない理由:
  - brjóta ᛒᚱᛁᚢᛏᛅ: VAR の ᛒᚱᛅᚢᛏᛅ と1ルーンの差になる（判断9の基準1）。
  - hætta ᚼᛅᛏᛅ: hata と同じ綴りであることは、もう理由にしません。それでも採らないのは、ON で "break off" の意味を確かめた slíta の方が根拠が強いからです。

**CONTINUE — fram ᚠᚱᛅᛘ**
- 状態: ON。語形だけが中世の RUN にあります。予約語としての使い方は coined です。
- 出典:
  - Zoëga f.html: "fram, adv. (1) forward … f. rétt, straight on"
  - N 289（13世紀後半）: "um a^lla : **fram**" https://rundata.info/inscription/n-289/
    - 正規化は "Dróttinn um alla fram!"、英訳は "Lord above all!" です。
    - 「前へ・続ける」の意味の例ではないので、意味の RUN とは数えません。
- halda áfram は古い語ではありません。CV h.html: "whence the mod. phrase, halda áfram, to go on, which seems not to occur in old writers."
- 予約語は1語でなければならないので、fram を採ります。

**FUNC — verk ᚢᛁᚱᚴ**
- 状態: ON。予約語としての使い方は coined です。
- 出典:
  - Zoëga v.html: "verk, n. (1) work, business … (2) a piece of work … (3) act, deed"
- 同じ綴りの語: verkr「痛み」の対格単数 verk（Zoëga v.html "verkr ( -jar , -ir ), m. pain (hafa verk í augum)"）
  - DR EM85;151B の uiArki（"that pain"、https://rundata.info/inscription/dr-em85-151b/）は、この「痛み」の語です。
  - したがって「仕事」の意味の RUN はありません。
- **Tölvuorðasafn の公式の訳語は fall です。** 更新リストに次の項があります。
  - "function abstraction fallhjúpun"
  - "friend function vinafall"
  - "function invocation fallbeiting"
- それでも verk を採る理由は次のとおりです。
  - fall ᚠᛅᛚ は3ルーンで、fal とも同じ綴りです。
  - 確認スクリプトで、fall は TRUE ᛋᛅᛏ と CONTINUE ᚠᚱᛅᛘ の両方と編集距離2になります。距離2以下の組が2つ増えます。
  - 古ノルド語の fall の意味（Zoëga f.html: "(1) fall … (2) fall, death in battle … (9) gramm., case"）は「関数」から遠いです。
- これは判断9の順位（ON の語は ModIs の計算機用語より上）に従った選択です。ただし verk の「仕事・行い」も「関数」に近いとは言い切れず、**根拠の強さは fall と大差ありません**。オーナーが公式の訳語を優先するなら、fall に替える余地を残します。

**RETURN — skila ᛋᚴᛁᛚᛅ**
- 状態: ON・ModIs。RUN はありません。
- 出典:
  - CV s.html: "2. skila e-u, to bring back, return a thing; hann skilaði aptr yxnunum, Rd. 257"
  - HÍ: "Ef það skilar engu er return-skipun sleppt."
- 同じ綴りの語: skella（Zoëga s.html "skella ( -da , -dr ), v. (1) to make to slam, clash"）

**Int — heiltala ᚼᛅᛁᛚᛏᛅᛚᛅ**
- 状態: ModIs。部品は ON です。
- 出典:
  - HÍ: "heiltala (int)"
  - Zoëga: heill "(4) whole, entire"、tala "(2) tale, number"

**Bool — rökgildi ᚱᚬᚴᛁᛚᛏᛁ**（前の版の sanngildi から変えました）
- 状態: ModIs（計算機）。部品の rök は ON です。
- 出典:
  - HÍ: "rökgildi (bool) , True og False"
  - Zoëga r.html: "rök , n. pl. (1) reason, ground, origin"
  - 同じページに "rak , n.; pl. rök"（a の u 変音）と "-rök , n. pl. … ; -røkkr , n." があります。Zoëga は ö（= ǫ）と ø を書き分けているので、rök の母音は ǫ と分かります。
- 綴り:
  - ǫ なので ᚬ で書きます。
  - k と g が続いて ᚴᚴ になるので、判断7の「同じルーンは1文字」で ᚴ 1つにします。
  - 結果は ᚱᚬᚴᛁᛚᛏᛁ です。
- 変えた理由:
  - 前の版は「rök の母音が未確認」として rökgildi を退けていました。しかしその点は Zoëga で解決しました。
  - 計算機の講義で bool の訳として使われているのは rökgildi です。
  - 前の版は vörpun の ö を語根から推しただけで ǫ としていました。それと比べても、rökgildi だけを退ける扱いは不揃いでした。
- 別案の sanngildi ᛋᛅᚾᚴᛁᛚᛏᛁ（論理学の「真理値」。is.wikipedia: "getur P haft fleiri sanngildi en einungis „satt“ eða „ósatt“"）は、別案として残します。
- ǫ→ᚬ は判断7の規則化なので、綴りは Rista の約束に依っています。

**String — strengr ᛋᛏᚱᛁᚾᚴᛦ**
- 状態: ON。計算機の意味は ModIs です。
- 出典:
  - Zoëga s.html: strengr "(1) string, cord, rope"
  - HÍ: "strengur (str)"
  - en.wiktionary strengur: "From Old Norse strengr, from Proto-Germanic *strangiz"
- \*-iz の r で、直前が g なので ᛦ になります。

**Float — fleytitala ᚠᛚᛅᚢᛏᛁᛏᛅᛚᛅ**
- 状態: ModIs。ただし Tölvuorðasafn では別形の扱いです。動詞の fleyta は ON です。
- 出典:
  - Tölvuorðasafn の更新リスト: "floating-point notation hlaupakommu táknun (fleytitölu táknun)"
    - **推奨されているのは hlaupakomma で、fleytitala は括弧の中の別形です。**
  - Vísindavefur（https://www.visindavefur.is/svar.php?id=6249）: "Fyrir svokallaðar fleytitölur er einungis skilgreind ein deiling"
  - Zoëga f.html: "fleyta (-tta, -ttr), v. (1) to set, afloat, launch"（原文どおりコンマあり）
- それでも fleytitala を採る理由:
  - 推奨形の hlaupakomma や、HÍ の kommutala（"kommutala (float)"）に含まれる komma は、古ノルド語の語根ではありません。
  - 判断3では、古ノルド語の語根から作った現代語を優先します。
- 欠点:
  - 10ルーンあって長いです。
  - 公式の推奨語と違います。

**Heap — hrúga ᚼᚱᚢᚴᛅ**
- 状態: ON。データ構造の意味は ModIs です。
- 出典:
  - Zoëga h.html: "hrúga, f. heap (liggja í hrúgu)."
  - CV h.html: "HRÚGA, u, f. [Shetl. rudge], a heap"
  - is.wikipedia「Hrúga (tölvunarfræði)」: "Hrúga [1] er gagnagrind."
    - 同じページに "Ekki ruglast við kös (tölvunarfræði) sem er hluti innra minnis" とあります。
    - Rista の Heap は ADR 0015 で最小ヒープ（データ構造）なので、hrúga が合っています。
- 同じ綴りの語: hrukka「しわ」（Zoëga h.html "hrukka , f. wrinkle"）

**Set — mengi ᛘᛁᚾᚴᛁ**
- 状態: ON（multitude）。「集合」の意味は ModIs です。
- 出典:
  - Zoëga m.html: "mengi, n. multitude."
  - HÍ: "Mengi (set)"

**Map — vörpun ᚢᚬᚱᛒᚢᚾ**
- 状態: ModIs（数学の「写像」）。型名としての使い方は coined です。
- 出典:
  - Tölvuorðasafn の更新リスト: "control mapping stýrivörpun"
  - is.wikipedia「Fall (stærðfræði)」: "Í stærðfræði á orðið fall yfirleitt við vörpun"
- 綴り:
  - 語根は Zoëga v.html の "varpa (að), v. to cast, throw" です。
  - ö は a の u 変音と推して、ǫ として ᚬ で書きます。この推定は語根からのもので、vörpun という語自体の歴史的な綴りは確かめていません。
  - p は ᛒ で書きます。
- 別案の uppflettitafla（HÍ: "Uppflettitöflur (dictionary)"）は、14ルーンあって長すぎるので採りません。

---

## 最終の表

翻字は Rundata の約束に従います（R = ᛦ、o = ᚬ）。

| 意味 | 正規化した古ノルド語／アイスランド語 | 新フサルク長枝 | 翻字 | 状態 | 出典 URL |
|---|---|---|---|---|---|
| VAR | breyta | ᛒᚱᛅᚢᛏᛅ | brauta | ON（動詞）＋ModIs（変数） | https://norse.ulver.com/dct/zoega/b.html 、https://cs.hi.is/python/kafli04/ |
| TRUE | satt | ᛋᛅᛏ | sat | ON・ModIs。RUN は短枝（Or Barnes4）と sant（Sö 175） | https://rundata.info/inscription/or-barnes4/ 、https://norse.ulver.com/dct/zoega/s.html |
| FALSE | ósatt（úsatt） | ᚢᛋᛅᛏ | usat | ON・ModIs | https://norse.ulver.com/dct/cleasby/u3.html 、https://is.wikipedia.org/wiki/Tvígildislögmálið |
| IF | ef（if） | ᛁᚠ | if | ON。RUN（Hs 7 は短枝、G 393） | https://rundata.info/inscription/hs-7/ 、https://rundata.info/inscription/g-393/ 、https://norse.ulver.com/dct/zoega/e.html |
| ELSE | annars | ᛅᚾᛅᚱᛋ | anars | ON・ModIs（語幹は RUN） | https://norse.ulver.com/dct/zoega/a.html 、https://cs.hi.is/python/kafli04/ |
| FOR | meðan | ᛘᛁᚦᛅᚾ | miþan | RUN・ON | https://rundata.info/inscription/u-114/ 、https://norse.ulver.com/dct/zoega/m.html |
| BREAK | slíta | ᛋᛚᛁᛏᛅ | slita | ON（語形 slait は RUN。意味は「引き裂く」） | https://norse.ulver.com/dct/zoega/s.html 、https://rundata.info/inscription/u-fv1912-8/ |
| CONTINUE | fram | ᚠᚱᛅᛘ | fram | ON（語形だけ中世の RUN）、使い方は coined | https://norse.ulver.com/dct/zoega/f.html 、https://rundata.info/inscription/n-289/ |
| FUNC | verk | ᚢᛁᚱᚴ | uirk | ON、使い方は coined（公式の訳語は fall） | https://norse.ulver.com/dct/zoega/v.html 、https://www.sky.is/index.php?id=2&view=category |
| RETURN | skila | ᛋᚴᛁᛚᛅ | skila | ON・ModIs | https://norse.ulver.com/dct/cleasby/s.html 、https://cs.hi.is/python/kafli04/ |
| TYPE_INT | heiltala | ᚼᛅᛁᛚᛏᛅᛚᛅ | hailtala | ModIs（部品は ON） | https://cs.hi.is/python/kafli04/ |
| TYPE_BOOL | rökgildi | ᚱᚬᚴᛁᛚᛏᛁ | rokilti | ModIs（計算機）、rök は ON、型名は coined | https://cs.hi.is/python/kafli04/ 、https://norse.ulver.com/dct/zoega/r.html |
| TYPE_STRING | strengr（strengur） | ᛋᛏᚱᛁᚾᚴᛦ | strinkR | ON・ModIs。\*-z は再建 | https://norse.ulver.com/dct/zoega/s.html 、https://cs.hi.is/python/kafli04/ |
| TYPE_FLOAT | fleytitala | ᚠᛚᛅᚢᛏᛁᛏᛅᛚᛅ | flautitala | ModIs（Tölvuorðasafn では別形）。fleyta は ON | https://www.sky.is/index.php?id=2&view=category 、https://www.visindavefur.is/svar.php?id=6249 |
| TYPE_HEAP | hrúga | ᚼᚱᚢᚴᛅ | hruka | ON・ModIs（データ構造） | https://norse.ulver.com/dct/zoega/h.html 、https://is.wikipedia.org/wiki/Hrúga_(tölvunarfræði) |
| TYPE_SET | mengi | ᛘᛁᚾᚴᛁ | minki | ON（multitude）・ModIs（集合） | https://norse.ulver.com/dct/zoega/m.html 、https://cs.hi.is/python/kafli04/ |
| TYPE_MAP | vörpun | ᚢᚬᚱᛒᚢᚾ | uorbun | ModIs（写像）、型名は coined | https://www.sky.is/index.php?id=2&view=category |

**表の検査**

表は検査のスクリプトで確かめました（この結果は `internal/lexicon` の試験 `TestYoungerSpellings` と、`packdata.Check` の衝突の検査でも固定しています）。
- 17語はすべて違う綴りで、16文字（ᚠᚢᚦᚬᚱᚴᚼᚾᛁᛅᛋᛏᛒᛘᛚᛦ）だけでできています。
- 同じルーンが2つ続く綴りはありません。
- ある語がほかの語の先頭部分になっている組はありません。
- ほかの語の末尾部分・途中の部分になっている組は、TRUE ᛋᛅᛏ ⊂ FALSE ᚢᛋᛅᛏ（末尾）の1組だけです。
- 編集距離が2以下の組は2つだけです。
  - TRUE–FALSE（距離1）
  - BREAK ᛋᛚᛁᛏᛅ–RETURN ᛋᚴᛁᛚᛅ（距離2）
- 1〜2ルーンの語は IF ᛁᚠ だけです。

前の版の検査（sanngildi を含む）は、レビュアーが別のスクリプトで再現しました。

## 衝突

**予約語どうし**
- **TRUE ᛋᛅᛏ と FALSE ᚢᛋᛅᛏ**
  - 距離が1で、TRUE が FALSE の末尾と一致します。
  - 区切りを省いた連続書きを受け入れると、ᚢᛋᛅᛏ を ᚢ＋ᛋᛅᛏ と読む曖昧さが出ます。
  - 対処は2つです。認識器は必ず利用者に確認させます。字句解析は予約語の前後に区切りを必ず置くことにします。
- **BREAK ᛋᛚᛁᛏᛅ と RETURN ᛋᚴᛁᛚᛅ**
  - 距離2です（2文字目と4文字目が違う）。
  - 判断9の基準（1ルーンの差を避ける）には触れないので、そのまま使います。

**古ノルド語のふつうの語と同じ綴りになるもの**（CI の対象外。読みやすさの問題）

| 語 | 同じ綴りの語 | 出典 |
|---|---|---|
| VAR ᛒᚱᛅᚢᛏᛅ | brauta（braut「道」の属格複数） | Zoëga b.html |
| TRUE ᛋᛅᛏ | sat（sitja の過去）、sátt "settlement" | Zoëga s.html |
| FALSE ᚢᛋᛅᛏ | úsátt "disagreement" | Zoëga uu.html |
| IF ᛁᚠ | ef と古形 if。同じ語なので害はない | |
| BREAK ᛋᛚᛁᛏᛅ | slétta、sletta | Zoëga s.html |
| FUNC ᚢᛁᚱᚴ | verk（verkr「痛み」の対格） | Zoëga v.html |
| RETURN ᛋᚴᛁᛚᛅ | skella | Zoëga s.html |
| HEAP ᚼᚱᚢᚴᛅ | hrukka「しわ」 | Zoëga h.html |

- ほかの語は辞書全体と照らし合わせていないので、ほかにもある可能性が高いです。
- SET ᛘᛁᚾᚴᛁ が minka の接続法と同じ綴りになるかは推測にとどまり、確かめていません。

## 確かめられなかったこと

- **二次資料**
  - Barnes の *Runes: A Handbook* と Spurkland の *Norwegian Runes and Runic Inscriptions* は本文を読めませんでした。
  - runer.ku.dk はブラウザ確認のページで止まりました。
  - runor.raa.se は JavaScript のアプリなので、本文を取得していません。
  - ONP は開いていません。
- **SRD の割合**
  - 99.5%、53%、80% などの割合は、レビューで集計し直していません。
  - 2014 年版の数と、ノルウェーの碑文（NIyR）での数も確かめていません。
  - 長母音を重ねて書いた12語の具体例も確かめていません。
- **Tölvuorðasafn**
  - idordabanki、malid.is、tos.sky.is はボット対策のページしか返さず、第5版の PDF は 403 でした。
  - 確かめられたのは、sky.is の更新リストにある項だけです（class variable、control mapping、floating-point notation、function 系）。
  - **次の語が公式の訳語かどうかは確かめていません**: heap（hrúga）、Bool（rökgildi か sanngildi か）、set（mengi）、true/false の訳。人が idordabanki で確かめる必要があります。
  - fleytitala は BÍN に載っていませんでした。
- **出典が示せないもの**（根拠から外しました）
  - UGLA の講義 TÖL203G の引用は、URL がないため確かめられません。
  - is.wikipedia「Mengi」は、引用文がないため確かめていません。
- **ルーンの種類**: G 393 のルーンの種類（長枝か短枝か）はレビューで確かめていません。
- **綴りが碑文にない語**
  - breyta、ósatt、annars、verk（「仕事」の意味）、skila、型名の7語すべては、碑文の綴りがありません。判断7の規則で Rista が書き起こしたものです。
  - vörpun の ö＝ǫ は語根 varpa からの推定です。
- **語末の r**
  - ᛦ にするか ᚱ にするかは、報告の間で意見が分かれました。長枝に合わせて ᛦ を採りましたが、ノルウェーの慣習（ᚱ）を推す根拠もあります。
  - 今回の語彙で影響を受けるのは strengr だけです。
- **FUNC**: verk か、公式の訳語 fall かは、根拠の強さに大差がありません。オーナーの判断で替える余地があります。

## レビューで直したこと

1. **Tölvuorðasafn の扱い**
   - sky.is のページは Tölvuorðasafn そのものの更新リストだと分かりました。「Tölvuorðasafn は確かめていない」という記述を直しました。
   - Float: fleytitala はリストでは括弧の中の別形で、推奨は hlaupakomma です。そのことを明記しました。
   - FUNC: 公式の訳語が fall であることを明記し、それでも verk を採る理由（衝突の検査の結果）を書きました。
2. **Bool を sanngildi から rökgildi ᚱᚬᚴᛁᛚᛏᛁ に変えました**
   - rök＝rǫk は Zoëga で確かめられ、前の版の「母音が未確認」という理由がなくなりました。
   - 計算機の用語であることも理由です。
   - k＋g の ᚴᚴ は、規則どおり1文字にしました。レビュアーの案 ᚱᚬᚴᚴᛁᛚᛏᛁ は、判断7の「同じルーンは1文字」に反するので採っていません。
3. **同じ綴りの語の基準を外しました**
   - VAR・HEAP・BREAK・RETURN・FUNC にも同じ綴りの語があると分かりました。
   - 判断9の選ぶ基準から「同じ綴りの語を避ける」を外し、記録だけにしました。
   - ella と hætta を採らない理由も、それに合わせて書き直しました。
4. **ᚬ＝ǫ の根拠を直しました**
   - Wikipedia "Old Norse orthography" の文は正規化の約束についてのもので、ヴァイキング時代の ᚬ は主に a を表すと分かりました。
   - そのため根拠から外し、Rista の規則化だと明記しました。
5. **例の誤りを直しました**
   - kafu は「重ねて書いた例」ではなく「長さを書かない例」に直しました。
   - eptir の数は削りました。
   - ey は「多数派」ではなく「最多（48%）」に直しました。
   - DR 6 が点つきの e を使うことを注記しました。
   - sirk:lan:ti・raisa : stain の区切りを原文どおりにしました。
6. **RUN の証拠の性格を明記しました**
   - Or Barnes4・Hs 7・Ög 43・U 4 は短枝の碑文です。
   - Sö 175 は sant（n を書く綴り）です。
   - 「ᛋᛅᛏ は Maeshowe と同じ」は「翻字が同じ（原文は短枝）」に直しました。
   - N 289 の fram は "above all" の意味で、語形だけの RUN です。
   - slait の意味は「引き裂く」です。
7. **引用を正確にしました**
   - Schulte の引用に、OCR では /r/ であることを注記しました。
   - Wikipedia "Old Norse" の引用は、2つの文をつないでいたので分けました。
   - fleyta の引用のコンマを原文どおりにしました。
   - SRD のライセンス名を正式名にしました。
8. **確かめられない出典を外しました**
   - UGLA TÖL203G と is.wikipedia Mengi は、根拠から外して「確かめられなかったこと」に移しました。
   - レビュアーが curl で原文を確かめた is.wikipedia・Wiktionary・Vísindavefur の引用からは、「要約モデルを通して読んだ」という注意を外しました。
9. **末尾の一致を衝突に加えました**
   - TRUE が FALSE の末尾と一致する問題を衝突に加えました。
   - 字句解析で予約語の前後に区切りを必ず置く、という条件を判断7に加えました。
   - 検査スクリプトに、末尾と途中の一致の検査を加えました。
## 追記（2026-12-11）: STRUCT の語

ADR 0015 の 4 でレコード `STRUCT` が入り、予約語が 18 個になった。段階 4 と同じ手順（辞書 → 碑文 → 綴りの規則 → 衝突検査）で選んだ。

- **採用: smíð 女「作ること; 技の作品、構造物」→ `ᛋᛘᛁᚦ`（翻字 smiþ）**
  - Zoëga s.html（https://norse.ulver.com/dct/zoega/s.html）: "smíð (pl. -ir), f. (1) making, building …; (2) work of skill or art, structure"。
  - Cleasby-Vigfusson s.html（https://norse.ulver.com/dct/cleasby/s.html）: "SMÍÐ, f., … work of skill or art; … öll sjá smíð (edifice) er studd með stólpum"。
  - 碑文: Sm 144（短枝、9 世紀後半）"sunuR na¶ut smiþ¶a kata"、英訳 "The son made good use of Káti …'s handiwork."（smiþa は複数属格）。N B448（中世）"s(m)iþ : (þ)ina"（m は不確か）。Rundata の検索で確かめた。
  - 綴り（判断 7）: s→ᛋ、m→ᛘ、í→ᛁ（長さは書かない）、ð→ᚦ。一通りに決まる。
  - 状態: 語形は碑文と古ノルド語の辞書の両方にある（attested）。予約語としての使い方は coined。現代アイスランド語の計算機用語ではない。
- **衝突検査**: 既存 17 語と同じ綴り・先頭や末尾の一致はない。編集距離の最小は 3（BREAK・FOR・IF・RETURN・TRUE）。FOR `ᛘᛁᚦᛅᚾ` の先頭 3 ルーンと、STRUCT の末尾 3 ルーンが同じ（規則には反しない。認識の試験で確かめる）。同じ綴りの語: smið（smiðr「鍛冶屋」の対格）。判断 9 のとおり記録だけにする。
- **将来への注意**: 現代アイスランド語の「コンストラクタ」は smiður（Tölvuorðasafn の更新一覧 "copy constructor afritasmiður"、https://www.sky.is/index.php?id=2&view=category）。将来 CONSTRUCTOR を smiðr `ᛋᛘᛁᚦᚱ` にすると STRUCT と 1 ルーン差になるので、そのときは別の語を選ぶ。
- **退けた候補**
  - skipan `ᛋᚴᛁᛒᛅᚾ`「秩序、配置」: 意味は一番近い（is.wikipedia「Gagnagrind」の gagnaskipan = data structure）。碑文の例がなく、RETURN `ᛋᚴᛁᛚᛅ` と距離 2 で先頭 3 ルーンが同じ。smíð を外すときの第一候補。
  - færsla「レコード」（現代語）: 古ノルド語の辞書に見出しがなく、æ の綴りが一通りに決まらない。
  - grind「格子戸」・mót「型、刻印」・bálkr「仕切り、法の章」・skrá「巻物」: 意味が遠いか、短くてほかの語と近い。
- **確かめられなかったこと**: Tölvuorðasafn 本体（Íðorðabanki）はボット対策で読めず、struct・record の公式な訳語は確かめていない。ルーン学者の確認は段階 4 の 17 語と同じく、まだ受けていない。

## 追記（2026-12-14）: CLASS・NIL・SELF・INTERFACE の語

ADR 0024（クラス、ブランチ `claude/classes-adr`）の新しい予約語は `CLASS`・`SELF`・`NIL`・`INTERFACE` の4つ。オーナーは 2026-12-14 に、綴りの委任（D0016-3・5・7・8・9）がこの4語にも及ぶと答えた（D0024-13）。段階 4・STRUCT と同じ手順（辞書 → 碑文 → 判断 7 の綴り → 判断 9 の順位と衝突検査）で選んだ。`CLASS`・`NIL` は段階 1 で予約語になったので `packs/younger.tsv` の `pending` 行を adopted にした。`SELF`・`INTERFACE` はまだ予約語でなく、パックの行は予約語（`lexicon.Meaning`）にしか書けないので、ここに **決定済み・未使用** として残し、ADR 0024 の段階 2（`SELF`）・段階 4（`INTERFACE`）で表に入れる。`SELF` は ADR 0024 の段階 2（2026-12-14、ブランチ `claude/class-methods`、2026-12-15 に PR #75 で `main` へマージ）で予約語になり、下の出典のまま `packs/younger.tsv` に adopted の行を足した（`packdata.Check` の検査を通った）。`INTERFACE` も ADR 0024 の段階 4（2026-12-14、ブランチ `claude/class-interface`、2026-12-15 に PR #77 で `main` へマージ）で予約語になり、同じく下の出典のまま adopted の行を足した（`packdata.Check` の検査を通った）。latin の `INTERFACE` は coined。

**使った資料**（どれもこの作業で取得して読んだ）
- Zoëga の各ページ（https://norse.ulver.com/dct/zoega/<文字>.html。a〜yy の 30 ページ全部を取得）
- Cleasby–Vigfusson v.html（https://norse.ulver.com/dct/cleasby/v.html）
- Rundata-net の SQLite（https://rundata.info/ 、段階 4 と同じ版 `runes.b49815fc5a69.sqlite3?v=20261025-commons-reviewed-import`）。古ノルド語の正規化（normalisation_norse）で語を探し、翻字と英訳を読んだ。碑文のページ https://rundata.info/inscription/<id>/ でも確かめた。
- Tölvuorðasafn の更新リスト（https://www.sky.is/index.php?id=2&view=category）

**CLASS — kyn `ᚴᚢᚾ`（翻字 kun）を採用**
- 状態: ON。RUN はない。予約語としての使い方は coined。
- 出典: Zoëga k.html "kyn (gen. pl. kynja), n. (1) kin, kindred … (2) kind, sort, species; ískyldasta kyni, of the most befitting kind; alls kyns, of every kind … (3) gender"
- 綴り（判断 7）: k→ᚴ、y→ᚢ、n→ᚾ。一通りに決まる。
- 碑文: SRD の正規化に kyn の語は見つからなかった。あるのは人名 Kynmundar（Ög 136、Rök。正規化だけで、翻字の語は確かめていない）と、中世の Or Barnes21 の <kynæna>（読みが定まっていない）だけ。
- 現代アイスランド語の計算機の「クラス」は klasi（Tölvuorðasafn "class variable klasabreyta"、"class method klasaaðgerð"）。klasi は古ノルド語の語根ではない（判断 3・9。Float で komma を採らなかったのと同じ）。現代語の kyn はふつう「性、性別」の意味なので、学ぶ人には「種類」の意味（Zoëga (2)）を辞書の画面で示す。
- 同じ綴りの語（記録だけ。判断 9）: kyn「不思議、前兆」（Zoëga の 2 つ目の見出し）、kœnn「賢い」（Zoëga k.html）。見出し語だけの機械的な照合で、変化形（たとえば kunnr の女性形 kunn）は照らしていない。
- 退けた候補
  - ætt `ᛅᛏ`「血筋、家系; 方角」: Zoëga ae.html にある。TRUE `ᛋᛅᛏ` の末尾と一致し、距離 1（判断 9 の基準 1 に反する）。2 ルーンと短い。ADR 0024 の提案でも外していた。
  - kind `ᚴᛁᚾᛏ`「種族; 生き物」: Zoëga "(1) kind, race … (2) creature, being"。衝突はない（最小距離 3）が、散文の用例は「生き物」が中心で、「種類、種」を見出しの意味に持つ kyn の方が近い。kyn を外すときの第一候補。
  - flokkr `ᚠᛚᚢᚴᛦ`「一団、党」: 古ノルド語の意味は人の集まりで、「部類」は現代語の意味。
  - klasi: 上のとおり、古ノルド語の語根でない。

**NIL — ekki `ᛁᚴᛁ`（翻字 iki）を採用**
- 状態: RUN・ON。NIL（オブジェクトがないこと）としての使い方は coined。
- 出典:
  - Zoëga e.html: "ekki, nom. and acc. neut. sing. of ‘engi’, nothing, nought; also used as adv., not, = eigi."
  - Sö 174（ヴァイキング時代。Rundata にルーンの種類の記載なし）: "fluþu : kankiR : þaiR uiþ[ulkuR] : uiltu **iki** halta"、正規化 "vildu ekki halda"、英訳 "they ... would not hold" https://rundata.info/inscription/so-174/
    - 翻字が `ᛁᚴᛁ` の翻字 iki とまったく同じ。ただし意味は副詞の「…ない」で、「何もない」ではない。
  - N 648（中世、14 世紀前半）: "felag **eki** : er · mun:gatet"、正規化 "Ekki er mungátit"、英訳 "there is no beer" https://rundata.info/inscription/n-648/
    - 綴りは eki（点つきの e）。「何もない、ない」の意味の例。
  - ほかに Hs 7 "aki"（短枝、9 世紀）、Öl SAS1989;43 "eki"（950–1100）。
- 綴り（判断 7）: e→ᛁ、kk→ᚴ（重子音は1文字）、i→ᛁ。一通りに決まる。
- 同じ綴りの語: ekki 男「嘆き、悲しみ」（Zoëga e.html "ekki, m. heavy, sobbing, sorrow, grief"）。
- 注意: 現代アイスランド語の論理学では ekki は否定「…でない」（段階 4 の FALSE の出典 "(P og ekki-P) er ósatt"）。Rista の否定は `!` で予約語ではないので衝突はしないが、学ぶ人には「ない（もの）」と説明する。
- 退けた候補
  - engi `ᛁᚾᚴᛁ`「だれも…ない、ひとつも…ない」: RUN（Sö 140 "**inki** : fuþiR : sun"、長枝、英訳 "No-one will bear a more able son"）で、意味も近い。しかし Set `ᛘᛁᚾᚴᛁ` の末尾と一致し、距離 1（判断 9 の基準 1 に反する）。
  - tómr（中性 tómt `ᛏᚢᛘᛏ`）「空の」: Zoëga t.html "tómr, a. (1) empty"。衝突はない（最小距離 3）が、碑文を確かめておらず、意味は「空」で「ないこと」と少し違う。判断 9 の順位で RUN の ekki が先に来る。ekki を外すときの第一候補。
  - núll: ラテン語からの借用で、古ノルド語の語根ではない。
- **残る問題**: `ᛁᚴᛁ` は IF `ᛁᚠ` と Set `ᛘᛁᚾᚴᛁ` の両方と距離 2 になる（基準 1 には反しない。FUNC で fall を退けたときは、距離 2 の組が 2 つ増えることを理由の一つにしたが、そのときは判断 9 の順位も verk を選んでいた。今回は順位が RUN の ekki を選ぶので、順位を優先した）。認識の試験で IF・Set と取り違えが出たら tómt に替える。

**SELF — sjálfr `ᛋᛁᛅᛚᚠᛦ`（翻字 sialfʀ）に決定（段階 2 で採用、2026-12-14）**
- 状態: RUN・ON。`SELF`（受け手）としての使い方は coined。
- 出典:
  - Zoëga s.html: "sjálfr, a. self; hann s., he himself; hón sjálf, she herself"
  - Öl 39（ヴァイキング時代。ルーンの種類の記載なし）: "uikar × sun × ainiki × **sialfR** × raisti × stain"、英訳 "Víkarr, the only son raised the stone himself." https://rundata.info/inscription/ol-39/
    - 翻字が `ᛋᛁᛅᛚᚠᛦ` とまったく同じ（主格、語末 R）。
  - ほかに Sö 176 "sialbR"（短枝、10 世紀）、U 149・U 171・U 194 など多くの "sialfan"（対格）。U 887 は "selfr"（ᚱ）。
- 綴り（判断 7）: s→ᛋ、j→ᛁ、á→ᛅ、l→ᛚ、f→ᚠ。語末の r はゲルマン祖語 \*selbaz の \*-z 由来で、直前が f（歯音でない）なので ᛦ。結果は碑文の綴りと同じ。
- 衝突: 予約語・型名（CLASS・NIL を含む 20 語）との最小距離は 4。同じ綴りの見出し語は sjálfr だけ。
- 退けた候補: sik `ᛋᛁᚴ`（再帰代名詞「自分を」）は RUN に多いが、3 ルーンで TRUE・IF・FUNC・STRUCT・NIL の5語と距離 2 になり、主格に立たない語でもある。
- 現代アイスランド語の計算機用語で self・this を何と訳すかは確かめていない。

**INTERFACE — viðmót `ᚢᛁᚦᛘᚢᛏ`（翻字 uiþmut）に決定（段階 4 で採用、2026-12-14）**
- 状態: ModIs（計算機の「インターフェース」）。CV に見出しがある。部品 við・mót は ON。`INTERFACE` としての使い方は coined。RUN はない。
- 出典:
  - Tölvuorðasafn の更新リスト: "search interface leitarviðmót"
  - CV v.html: "við-mót, n. manners; blíðr, góðr í viðmóti."
    - 用例に古い文献の略号がないので、古ノルド語の文献にある語か、CV の時代の語かは確かめていない。Zoëga には見出しがない。
    - 意味「ふるまい、人への接し方」は、「外から見えるふるまいの決まり」という interface に近いと判断した。
  - Zoëga m.html: "mót, n. (1) meeting … (3) joint, juncture"
- 綴り（判断 7）: v→ᚢ、i→ᛁ、ð→ᚦ、m→ᛘ、ó→ᚢ、t→ᛏ。一通りに決まる。
- 衝突: 20 語との最小距離は 4（FALSE）。先頭の ᚢᛁ は FUNC `ᚢᛁᚱᚴ` と同じ。同じ綴りの見出し語はない。
- 退けた候補
  - mót `ᛘᚢᛏ`「型、刻印; 出会い、継ぎ目」: RUN（N 598 "lofrikr · a · **mot** : þta"、英訳 "Lofríkr owns this stamp."、ヴァイキング時代。N 602・N A331 も同じ）。判断 9 の順位では RUN が先に来るが、碑文の意味は「刻印の型」で、オブジェクトを作る型（むしろ CLASS）に近く、interface（外から見える決まり）とは遠いと判断した。さらに 3 ルーンで、TRUE `ᛋᛅᛏ` と CLASS `ᚴᚢᚾ` の両方と距離 2 になる。**順位と意味の判断が分かれる所なので、ルーン学者・オーナーの確認を求める。**
  - heit `ᚼᛅᛁᛏ`「誓い」: 「約束」は interface の比喩になるが、TRUE と距離 2 で、heiti「名前」・heita「呼ばれる」と紛れやすい。
  - skil `ᛋᚴᛁᛚ`: RETURN `ᛋᚴᛁᛚᛅ` の先頭と一致し距離 1（基準 1 に反する）。計算機の用語としての使われ方も確かめていない。

**衝突検査の結果**（`packs/younger.tsv` の 20 語に SELF・INTERFACE を足した 22 語。段階 4 と同じ検査を、表を読むスクリプトでやり直した）
- 22 語はすべて違う綴りで、16 文字だけでできている。同じルーンが続く綴りはない。1〜2 ルーンの語は IF だけ。
- 先頭・末尾・途中の一致は、前からの TRUE ⊂ FALSE（末尾）の 1 組だけ。新しい語によるものはない。
- 距離 1 は前からの TRUE–FALSE だけ。距離 2 は前からの BREAK–RETURN と、新しい IF–NIL・Set–NIL の 3 組。
- 新しい語の最小距離: CLASS 3（IF）、NIL 2（IF・Set）、SELF 4（IF）、INTERFACE 4（FALSE）。
- `packdata.Check`（`go generate ./internal/lexicon` と `go test ./internal/lexicon/...`）: 同じ綴り・同じ翻字・組み込み関数の名前・識別子として正しいかの検査を通った。翻字は CLASS kun、NIL iki で、ほかの予約語・型名の翻字と重ならない。
- Zoëga の全見出し語を判断 7 の規則で機械的にルーンに直して照らした（見出し語だけ。変化形・複合語の後半は見ていない。語末の r は ᚱ と ᛦ の両方で照らした）。同じ綴りの見出し: `ᚴᚢᚾ` = kyn・kœnn、`ᛁᚴᛁ` = ekki（2 つの見出し）、`ᛋᛁᛅᛚᚠᛦ` = sjálfr、`ᚢᛁᚦᛘᚢᛏ` = なし。照合の正しさは、既存の語（breyta、smíð、skila・skella、hrúga・hrukka）が段階 4 の記録どおりに出ることで確かめた。

**確かめられなかったこと**
- ルーン学者の確認は受けていない（段階 4 の 17 語・STRUCT と同じ）。
- Sö 174・Öl 39・N 648 のルーンの種類（長枝か短枝か）は Rundata に記載がない。
- viðmót が古い文献にあるか（CV に出典の略号がない）。ONP は開いていない。
- Tölvuorðasafn 本体（Íðorðabanki）は段階 4 と同じく読めず、interface・class・null・self の公式な訳語は更新リストにある項（leitarviðmót、klasabreyta、klasaaðgerð）しか確かめていない。
- 同じ綴りの語の照合は Zoëga の見出し語だけで、変化形は照らしていない。
