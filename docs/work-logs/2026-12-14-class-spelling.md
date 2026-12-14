# 2026-12-14 CLASS・NIL・SELF・INTERFACE の新フサルクの綴り（D0024-13）

- 実測日時: 2026-12-14T09:18Z〜09:36Z ごろ（`date -u`。開始は最初の辞書を取得した 09:18:49 で、開始そのものは測っていない。`tools/check.sh` は 09:28:02〜09:35:39、この報告を書き始めたのは 09:35:54）
- ブランチ: `claude/class-spelling`（`claude/class-fields` = PR #71 の上）。ADR 0024 は `claude/classes-adr` にあり、このブランチにはないので ADR 0024 には追記していない

## 目的

オーナーの答え（D0024-13、2026-12-14）: 綴りの委任（D0016-3・5・7・8・9）は ADR 0024 の新しい予約語 `CLASS`・`SELF`・`NIL`・`INTERFACE` にも及ぶ。ADR 0016 段階 4 と同じ方法（出典と衝突の検査）で4語の綴りを決め、予約語になっている `CLASS`・`NIL` を新フサルクのパックで使えるようにする。

## 決めたこと

| 語 | 古ノルド語 | 綴り | 翻字 | 状態 | 扱い |
|---|---|---|---|---|---|
| CLASS | kyn「種類、種」 | ᚴᚢᚾ | kun | ON（Zoëga）。RUN なし。使い方は coined | `packs/younger.tsv` で adopted |
| NIL | ekki「何もない; …ない」 | ᛁᚴᛁ | iki | RUN（Sö 174 iki、N 648 eki）・ON。使い方は coined | adopted |
| SELF | sjálfr「自身」 | ᛋᛁᛅᛚᚠᛦ | sialfʀ | RUN（Öl 39 sialfR）・ON。使い方は coined | 決定済み・未使用（段階 2） |
| INTERFACE | viðmót「ふるまい; インターフェース」 | ᚢᛁᚦᛘᚢᛏ | uiþmut | ModIs（Tölvuorðasafn leitarviðmót）、CV に見出し。使い方は coined | 決定済み・未使用（段階 4） |

出典の引用、退けた候補（ætt・kind・flokkr・klasi、engi・tómt・núll、sik、mót・heit・skil）と理由、衝突検査の結果は [ADR 0016 段階 4 の追記（2026-12-14）](../adr/0016-stage4-spelling.md) に書いた。

## 変えたこと

- `packs/younger.tsv`: `CLASS`・`NIL` の `pending` 行を、綴り・翻字・出典・同じ綴りの語つきの adopted 行にした。`pending` の説明に「今は pending の行はない」と足した。
- `go generate ./internal/lexicon` で `internal/lexicon/zz_tables.go` を作り直した。
- `pending` の仕組み（`packdata` の検査、`lexicon.Pack.Missing`、`syntax.Convert` の「has no spelling there yet」、整形の Latin への退避）は、語によらない仕組みなので残した。誤りの文の末尾を「(no spelling yet: ADR 0024, D0024-13)」から「(no spelling yet: the pack marks the word pending)」に変え、コメントから CLASS・NIL を名指す所を直した。`SELF`・`INTERFACE` はまだ `lexicon.Meaning` でないのでパックの行に書けない。そのため ADR に残した。
- 試験
  - `TestYoungerSpellings`: CLASS ᚴᚢᚾ（kun）、NIL ᛁᚴᛁ（iki）。
  - `TestRepositoryData`: 新フサルクのパックに `pending` の行がなく、全部 adopted で出典があること。`valid()` は試験用の試案パックで CLASS・NIL を `pending` にしたままにし、`pending` の行の検査（形がある・attested・理由がない・二重など）を試し続ける。
  - `TestClassFormat`（`internal/compiler`）: クラスのプログラムが latin → younger → latin で元に戻り、younger の文がそのまま同じ出力で動く。CLASS・NIL を空にした試験用のパック（`lexicon.NewPack`）で「has no spelling there yet」と `NoSpellingYet` を確かめる。`kun`・`iki` というラテン文字の識別子は新フサルクへ変換すると「transliterates like the reserved word」で断る。
  - `TestPackFixedPoint`・`TestConvertRoundTrip`（`internal/syntax`）と `TestPackEquivalence`（`internal/compiler/packs_test.go`）から `NoSpellingYet` で飛ばす所を外した。`internal/compiler/testdata/class_*.rist` の 9 本も、新フサルクへの変換・往復・同じ AST・同じ出力・同じ C++（位置を除く）で確かめるようになった。
  - パックのゴールデン: `internal/syntax/testdata/pack-sources/classes.rist`（CLASS・NIL・STRUCT・Map を使う）を足し、`TestPackGolden` がそれも変換する。ゴールデンは `testdata/packs/latin/classes.rist` と `testdata/packs/younger/classes.rist`。クラスは魔法陣にまだ書けないので、魔法陣の試験も読む `examples/` には置かなかった。
- 文書: ADR 0016（表と 2026-12-14 の項）、ADR 0016 段階 4（追記）、`specification/language-spec.md`、`TODO.md`。

## 理由と選ばなかった案

- 綴りの選び方は判断 9 の順位（RUN ＞ ON ＞ ModIs の計算機用語 ＞ coined）と基準 1（ほかの語と 1 ルーン差・先頭や末尾の一致を避ける）に従った。NIL の ekki は IF・Set と距離 2 になるが、順位が RUN の ekki を選ぶので採った（tómt を代わりの第一候補として残した）。
- INTERFACE だけは、順位では RUN の mót（碑文 N 598 の「刻印の型」）が先に来るが、碑文の意味が interface から遠いと判断し、短さと距離 2 の組（TRUE・CLASS）も理由にして viðmót を採った。順位と意味の判断が分かれるので、ADR で確認を求めた。
- `SELF`・`INTERFACE` の行をパックに足す案: パックの行は `lexicon.ParseMeaning` で読める意味にしか書けず、予約語でない語を足すには `lexicon.Meaning` を増やす必要がある。それは段階 2・4 の仕事なので、ADR に「決定済み・未使用」と書くだけにした。

## 確かめたこと

- 衝突検査（スクリプトで `packs/younger.tsv` を読み、SELF・INTERFACE を足した 22 語）: すべて違う綴り、16 文字だけ、同じルーンの連続なし。先頭・末尾・途中の一致は前からの TRUE ⊂ FALSE だけ。距離 1 は TRUE–FALSE だけ、距離 2 は BREAK–RETURN（前から）と IF–NIL・Set–NIL（新しい）。
- Zoëga の全 30 ページの見出し語を判断 7 の規則でルーンに直して照らした: `ᚴᚢᚾ` = kyn・kœnn、`ᛁᚴᛁ` = ekki、`ᛋᛁᛅᛚᚠᛦ` = sjálfr、`ᚢᛁᚦᛘᚢᛏ` = なし。既存の語の同じ綴り（skella・hrukka など）が段階 4 の記録どおりに出ることで照合を確かめた。
- Rundata-net の SQLite（段階 4 と同じ版）で ekki・engi・sjálfr・kyn・mót を探し、碑文のページ（so-174・ol-39・n-648・so-140・n-598）を開いた。
- `go generate ./internal/lexicon`（`packdata.Check` を含む）: 通過。
- `go run ./cmd/rista run -pack younger internal/syntax/testdata/packs/younger/classes.rist` の出力が latin と同じ（3、9、true）。`rista fmt -pack younger -to latin` で元の文に戻る。
- `sh tools/check.sh`: exit 0（09:28:02〜09:35:39。gofmt・vet・`go test ./...`・ristadebug・race・js/wasm の vet・TinyGo の試験・WASM のビルドと Node の検査・ブラウザの検査（Chromium 158、TinyGo 版と標準 Go 版の両方で実行され、飛ばしてはいない））。ログは作業環境の scratchpad の `cspell-check.log`。
- WASM: `dist/rista.wasm` 515,702 バイト、`dist/rista-debug.wasm` 551,233 バイト。前の作業報告の値（515,670・551,201）より +32 バイト（表の文字列）。この作業では変更前を測り直していない。

## レビュー対応（2026-12-14T09:41Z〜09:52Z、`date -u` で測った）

- 指摘（nit）: NIL の行の `source` 列が Sö 174（https://rundata.info/inscription/so-174/）を指していたが、そこでの ekki は副詞「…ない」で、隣の `original_meaning` 列の「無、何もないこと」（Zoëga "nothing, nought"）の根拠ではなかった。辞書の意味を書く他の行（RUN の例を持つ STRUCT も含む）は辞書のページを `source` にしている。
- 確かめた結果: 指摘のとおり。データの不整合で、コードの誤りではない。
- 直したこと: `packs/younger.tsv` の NIL の `source` を https://norse.ulver.com/dct/zoega/e.html に変え、Sö 174 の URL は `note` の RUN の例に移した（「Zoëga e.html。」の重複は消した）。綴り・状態・他の列は変えていない。ADR 0016 段階 4 の追記は Zoëga e.html と Sö 174 を別々に書いていたので直す必要がなかった。
- 試験を先に足さなかった理由: 出典の列は人が読むためのもので、`packdata.Check` は URL の形を見るだけで、意味と出典の対応は機械では確かめられない。
- `go generate ./internal/lexicon`: 通過、生成した表に差分なし（出典は表に入らない）。
- `sh tools/check.sh`: 1 回目（09:42:01〜09:47:08）は exit 1。標準 Go 版のデバッグ用ブラウザ検査（`scripts/check-debug-browser.mjs:226` の `waitStatus`）が 30 秒で時間切れになった。TinyGo 版の同じ検査はその前に通っていた。この変更は TSV の出典の列だけで、WASM にもページにも入らないので、時間切れはこの変更によるものではないと判断した（原因は確かめていない）。何も変えずに 2 回目（09:47:18〜09:51:38）を走らせて exit 0。

## 確かめていないこと

- ルーン学者の確認（段階 4・STRUCT と同じく受けていない）。
- Sö 174・Öl 39・N 648 のルーンの種類（Rundata に記載がない）。viðmót が古い文献にあるか（CV に出典の略号がない）。現代アイスランド語で self・this・null を何と訳すか。Tölvuorðasafn 本体。
- 同じ綴りの語の照合は Zoëga の見出し語だけで、変化形は照らしていない。
- `sh scripts/check-cpp.sh` はこの作業では走らせていない（C++ の生成は変えていない。younger の文から生成した C++ が latin と位置を除いて同じことは `internal/compiler` の試験で確かめた）。
- macOS・Windows・arm64 の CI（CI で確かめる）。手書きの認識で NIL ᛁᚴᛁ と IF・Set を取り違えるか（認識の試験）。

## Vault

この環境には共通知識 Vault がないので参照も更新もしていない。

## 次回の最初のファイル・コマンド

- ADR 0024 の段階 2（メソッドと `SELF`）: `internal/lexicon/lexicon.go` に `MSelf` を足し、`packs/latin.tsv`・`packs/younger.tsv` に `SELF`（新フサルクは ᛋᛁᛅᛚᚠᛦ、出典は ADR 0016 段階 4 の 2026-12-14 の追記）を足して `go generate ./internal/lexicon`。
- 認識の試験で NIL ᛁᚴᛁ と IF ᛁᚠ・Set ᛘᛁᚾᚴᛁ の取り違えを測る（`internal/recogeval`）。
