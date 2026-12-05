# 発想の背景・先行調査

調査・設計日: 2026-12-05。以下は初期調査の記録。引用先の逐語再検証、実装の動作確認、網羅的な競合調査は未実施。

## 発端
OSSへの本格的な貢献を検討し、作品の魔法文字や実在するルーン文字の学習と、言語処理系の開発を結び付けた。単なる英語の文字置換やノード接続ではなく、魔法陣の幾何学自体を構文にする。円の層によるネスト・反復、手書きの個人差と視覚的美しさの両立を重視する。Go風の簡潔さ、静的型付け、オブジェクト指向、既存C++コンパイラを利用したネイティブ出力を目指す。

## 先行言語
| 対象 | 確認内容・調査課題 | 出典 |
|---|---|---|
| Grimoire | 初期調査でGo CLI、画像解析、Python生成、Apache-2.0の記載を確認した候補。実際のコード、CI、認識精度、ライセンス付帯条件は再調査する。 | https://github.com/ayutaz/Grimoire / https://pkg.go.dev/github.com/ayutaz/grimoire |
| Gr3 | 教育向け魔法陣言語、幾何学的デザインの先行例。文字体系・型・ライセンスの詳細は未精査。 | https://zenn.dev/gscrow/articles/1bc7227f7f755d / https://zenn.dev/gscrow/articles/455a161530257c |
| Mystical | 円形プログラム表現の調査候補。詳細仕様・再利用条件未検証。 | https://suberic.net/~dmm/projects/mystical/ |
| Magiscript | 比較候補、詳細未精査。 | 名称から原典を再探索 |
| Rune / Futhark | 同名の既存プログラミング言語。 | https://github.com/rune-rs/rune / https://futhark-lang.org/ |

## 歴史・文字体系
- 古フサルク24字、新フサルク16字を別の言語パックで扱う。ゲルマン祖語は再建形であり、古ノルド語や碑文で確認できる語形と区別する。
- Unicode Runicの U+16EB–16ED は区切り記号、U+16EE–16F0 は暦関連記号。現代の構文への意味割当は創作。https://www.unicode.org/Public/UCD/latest/charts/nameslist/16a0/
- チューン石碑 N KJ72 に「三人の娘」に相当する数詞を含む例がある。碑文解釈には異説もあり、位取り記数法の存在を意味しない。資料候補: https://rundata.info/inscription/n-kj72/ / https://hcmc.uvic.ca/~scancan/koesling_1_28.htm
- 現代アイスランド語の情報科学用語から古ノルド語・ゲルマン祖語へ遡る。breyta（変える、現代では変数の用語にも使われる）をVAR候補、bind系を束縛候補にする。出典候補: https://yrda.is/f/breyta/so / https://idord.arnastofnun.is/faersla/338997
- 追加調査: 数詞の性・格・複合数、長百、ゼロ・負数・小数、円形碑文（Vadstena/Grumpan）、結合ルーン、異体字、歴史的綴り。個別語形の採用には史料照合が必要。

## 命名の経緯（決定）
古ノルド語 rísta（刻む・彫る）に由来する **Rista** を採用。名称はASCII、拡張子は **.rist**、リポジトリは naki0227/rista。CLI名 rista、コンパイラ名 ristac は候補。初期調査では Rune/Futhark は既存言語、Taufr は Tau 系言語との混同懸念、.ris は書誌情報形式、.rst は reStructuredText、.rta は既存ファイル形式と衝突した。短さだけでなく意味と識別性を重視して4文字にした。全世界での未使用・商標の安全性は未保証。ルーン表記は歴史的綴りを確認してから採用する。

## 差別化仮説
歴史的な複数文字体系、実用言語の型・オブジェクトモデル、空間文法、C++生成、手書き認識・編集・実行可視化を統合する。既存言語にこれらがないと断定しない。先行実装とライセンスを尊重し、具体的なサンプルとテストで独自性を示す。
