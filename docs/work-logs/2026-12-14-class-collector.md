# 作業報告: 10^6 個のオブジェクトと GC の測定、クラスの例とページ（2026-12-14）

- 日時: 2026-12-14T16:17Z〜（`date -u` で取得。検査の終わりの時刻は下の「検証」）
- ブランチ: `claude/class-collector`（`claude/proggen-classes`（#78）の上。#78 は `claude/class-interface`（#77）と #69 の上）
- ADR: ADR 0024 段階 6 の残りのうち、「`check-wasm-collector.mjs` に 10^6 ノード（TinyGo の時間の上限）を足し、遅いと測れたときだけクラスごとの置き場に変える」と「`examples/` とページの例」。Phase 4 の終了報告は次の段。ADR 本文は別ブランチ `claude/classes-adr`（#64）にあり、このブランチの `docs/adr` にはない。

## 目的

ADR 0024 の 8「GC」は、1 オブジェクトが Go の割り当て最大 4 つになり、10^6 ノードでは ADR 0015 が避けた「小さな物が多い」形に近いことを欠点として挙げ、段階 6 で測って遅ければ列の置き場（`value{a: 置き場, i: 行}`）に変えるとしている。見直す条件は「段階 6 の測定で、TinyGo の GC が 10^6 ノードで時間の上限を超えたとき」。これを測る。あわせてクラスの例とページの例を足す。

## 変更

- `scripts/check-wasm-nodes.mjs`（新規、200 行）: `check-wasm-collector.mjs` から呼ぶ。作りたての WASM のインスタンスで 4 本を動かし、出力を固定し、時間を `collectorMs` に出す（上限 20 s、ほかの GC の検査と同じ）。
  - `classList`: `CLASS Node { val Int᛬ next Node }` を先頭に 10^6 個つないだ連結リスト。できあがった後に 1,000 個の Int の配列 4,000 個（32 MB）と 2,048 文字の String 7,000 個（保存の形で 43 MB）を作って捨て、先頭からたどって和を出す（ごみはレビュー対応で 24 MB から増やした。下の「レビュー対応」）（`1000000`・`499999500000`）。
  - `classTree`: `CLASS Tree { key Int᛬ left Tree᛬ right Tree }` の 10^6 個の完全二分木（i の子は 2i+1・2i+2、鍵は線形合同法）。作るのに使った `[]Tree` を捨て、根からしかたどれない状態でごみを作り、スタックで走査して個数と鍵の和を出す（`1000000`・`499676091104`。和は同じ生成器の Python、ネイティブのインタプリタ、生成 C++ で一致）。
  - `arrayList`・`arrayTree`: 同じ形を `[]Int` と添字で書いたもの。オブジェクトの費用を比べるため。
  - ADR 0005 の上限との関係（上限は上げていない）: `FOR` の反復は 1 回の実行の合計で 1,000,000 回なので、作る・つなぐ・たどるループは 1 回に 4 個（木の走査は 1 回にノードと 2 つの子の 3 個）を扱う。10^6 個を一度に生かすという測りたいことは変えずに、木は約 85 万回、リストは約 50 万回の反復に収めた。要素の予算 16,777,216 は、ノード 1 個が 8 + 欄の数（ADR 0024 の 11）なのでリストが 10,000,000、木が 11,000,000 と作るときの配列 1,000,008、ごみの配列 4,032,000（レビュー対応の後。前は 3,024,000）と走査のスタック。木は予算の 1,600 万の手前にある（ごみの配列を 4,400 個にすると予算で止まる）ので、残りのごみは別の予算（16,777,216 文字）の String にした。呼び出しは使わない（呼び出しの上限 1,000,000 に当たるので、走査は再帰にしない）。
  - BST に乱数の鍵を 1 個ずつ入れる形は、入れるたびに約 2 log n 回の反復でたどるので反復の上限（10^6）を超える。そのため形は完全二分木にした。
- `scripts/check-wasm-collector.mjs`: 最後に `checkNodes` を呼び、時間を `collectorMs` に足す。`tools/check.sh` に `node --check scripts/check-wasm-nodes.mjs`。
- `examples/bst.rist`・`bst.in`・`bst.out`（新規）: `Node` と、メソッド `insert`・`has`・`inorder` を持つ `CLASS BST`。`NIL` との比較、`[]Node` のスタックでの中順の走査、`NIL` を受ける再帰関数、代入による共有（`alias == t`）。
- `examples/shapes.rist`・`shapes.out`（新規）: `INTERFACE Shape` を満たす 3 つのクラスを `[]Shape` で呼び分ける。`sq.grow(1)` が配列の中の同じオブジェクトにも見える。
- `internal/syntax/testdata/packs/{latin,younger}/{bst,shapes}.rist`: パックのゴールデン（`-update` で作り、新フサルクの綴り `ᚴᚢᚾ`・`ᚢᛁᚦᛘᚢᛏ`・`ᛋᛁᛅᛚᚠᛦ`・`ᛁᚴᛁ` を確かめた）。
- `internal/recogeval`: 誤認識の評価のデータは `examples/*.rist` を読むが、魔法陣はまだ `CLASS`・`INTERFACE` を描けない（段階 5）ので、それを含むプログラムを「skipped」に数えて外す（`internal/interp` の魔法陣の試験の `hasClass` と同じ扱い）。レイアウトのゴールデンの数の比較も、描ける例の数と比べる。ゴールデンのファイルと評価の数値（208 本）は変わらない。試験を止めたのではなく、描けない入力を入力の集合から外した。段階 5 で魔法陣がクラスを描けるようになったら外す。
- `examples/README.md`: 2 本の行と、魔法陣の試験から外していること。
- ページ: `web/examples.mjs` に例 `classes`（`Rect`・`Square` が `Shape` を満たし、`sq.side = 4` が配列の中にも見える）、`web/index.html` に選択肢「クラスと INTERFACE」と説明の段落（`CLASS`・`SELF`・`NIL`・`INTERFACE`、魔法陣にはまだ描けない）。`scripts/check-wasm.mjs` が両方のビルドで動かし、出力 `rect 10 / square 16 / 26` を固定する。`check-wasm-packs.mjs` はすべての例と同じく、どのパックでも同じ出力になり往復することを確かめる。`web/app.mjs` は変えていない（218 行）。

## 直したこと（検査の 1 回目の失敗）

- `scripts/check-circle-invariance.mjs`: ページの例を描いて動かし、回転・拡大・移動で同じ結果になることを確かめる。`CLASS`・`INTERFACE` を含むページの例では、コードからは誤りなく動き、描いたものは「a magic circle cannot hold a CLASS/an INTERFACE yet」で断られることを確かめ、変換の比較はしない（CLI の例は前から同じ正規表現で外していた）。
- `scripts/check-editor.mjs`・`check-editor-file.mjs`: ページの例の絵を編集・保存する検査。区切りの文字列は改行を持てず（`the text may not hold U+000A`）、クラスの宣言は複数行の 1 区切りになるので、`CLASS`・`INTERFACE` を含む例を外した（描ける例の数は前と同じ 13）。

## 測定（4 CPU、Node v24.23.0、TinyGo 0.45.0、go1.27.4、g++ 13.3.0）

単位は ms。WASM は `runMs`（作りたてのインスタンスで 1 回の `run`）。複数の値は別々の実行。**この表はレビュー前のごみ（24 MB）での値で、TinyGo でも Go でも構造ができた後に GC が 1 回も走っていない**（下の「レビュー対応」の指摘 1）。ごみを増やした後の値は「レビュー対応」の表。

| | classList | arrayList | classTree | arrayTree |
|---|---|---|---|---|
| TinyGo WASM（既定の階層） | 474・562・640・644・763 | 367・370・376・385・390 | 1,005・1,082・1,093・1,165・1,216 | 399・498・522・557・582 |
| TinyGo WASM `--liftoff-only` | 928 | 550 | 1,708 | 876 |
| TinyGo WASM `--no-liftoff` | 1,179 | 347 | 1,207 | 481 |
| 標準 Go WASM | 1,616・1,622・1,631・1,636・1,716 | 463・582・602・630・655 | 2,817・2,914・2,943・2,946・3,004 | 1,104・1,167・1,193・1,218 |
| ネイティブ `rista run`（プロセスの起動を含む壁時計） | 387・408・435 | 204・230・273 | 641・647・689 | 278・288・301 |
| 生成 C++ `g++ -O2`（同上） | 31・40・40 | 28・39・40 | 50・56・62 | 25・38・45 |

- クラス版 / 配列版: 前の版のこの行の範囲（TinyGo のリスト 1.3〜3.4 倍・木 2.0〜2.9 倍など）は、表から出し方が分からない（レビューの指摘 2）。表の同じ行の中央値どうしの比は、TinyGo WASM（既定の階層）でリスト 640 / 376 = 1.7 倍・木 1,093 / 522 = 2.1 倍、標準 Go WASM でリスト 1,631 / 602 = 2.7 倍・木 2,943 / 1,180 = 2.5 倍（配列版の木は 4 回なので中の 2 つの平均）、ネイティブでリスト 408 / 230 = 1.8 倍・木 647 / 288 = 2.2 倍。C++ は差が小さい（置き場の `deque` に作り、走っている間は解放しない）。
- WASM のメモリ（実行の前 → 後）: TinyGo はクラス版 8 → 128 MiB（両方）、配列版 8 → 64 MiB。標準 Go はクラス版 3 → 159 MiB（リスト）・176 MiB（木）、配列版 57・44 MiB。ページは重い実行の後にインスタンスを作り直す（ADR 0021）。
- 判断: どれも検査の上限（20 s）と ADR 0005 の上限の内。ADR 0024 の見直す条件は「時間の上限を超えたとき」だけで、これに当たらないので、列の置き場への切り替えはしない。配列版との比（上の行）は判断の参考として記録したもので、見直す条件ではない（「配列版の 5 倍」という基準は ADR 0024 にない。レビューの指摘 3）。ごみを増やして GC が構造の上を走るようにした後の測定でも同じ（「レビュー対応」）。ADR 0024 の本文はこのブランチにないので、測った値はここに記録し、ADR への追記は Phase 4 の終了報告の段で ADR の PR と合わせる。

## 検証

- `gofmt -l .`: 出力なし。`go vet ./...`: 問題なし。`go test ./...`: すべて ok（新しい例を加えて）。
- `go test -tags ristadebug ./internal/interp -run Debug`: ok（デバッガの試験は新しい例も読む）。
- `sh scripts/check-cpp.sh`: 終了コード 0（ゴールデン 121、例 31（前は 29）、魔法陣 5。GCC 13.3）。160 s。
- `node scripts/check-wasm.mjs`（ページの例を入れた後、単独）: 成功、52 s。
- `sh tools/check.sh`: 1 回目（16:20:18Z〜16:24:04Z）は終了コード 1。`check-circle-invariance.mjs` がページの例 `classes` を魔法陣に描いて動かし、「a magic circle cannot hold an INTERFACE yet」で出力が無く失敗した（下の「直したこと」）。直した後の 2 回目（16:26:36Z〜16:30:13Z、217 s）は終了コード 0。Playwright の Chromium 158.0.8127.88 でブラウザの検査も dist・dist-go の両方で動いた（skip ではない）。`check-debug-browser.mjs` の揺れは出なかった。2 回目の `collectorMs` は TinyGo classList 560・arrayList 295・classTree 998・arrayTree 498、標準 Go 1,548・645・2,354・991（上の表に含めていない値）。
- `dist/rista.wasm`: 557,933 バイト。変更の前後で同じ（Go のコードは変えていない）。

## 未確認・残り

- CI の runner での時間は測っていない。`check-wasm.mjs` は TinyGo を 3 回（既定・`--liftoff-only`・`--no-liftoff`）と標準 Go を 1 回動かすので、4 本で 1 回あたり TinyGo 約 2〜4 s・標準 Go 約 6 s、合計で 15〜20 s ほど増える見込み。
- ブラウザの E2E（`check-*-browser.mjs`）は特定の例（fizzbuzz・functions・control・basic）だけを選ぶ。新しい例は heap・set・map と同じく `check-wasm.mjs` と `check-wasm-packs.mjs` で確かめ、ブラウザで選んで動かすことはしていない。
- 魔法陣から実行するボタンで新しいページの例を動かすと「a magic circle cannot hold an INTERFACE yet」になる（段階 5 まで。説明の段落に書いた）。
- 10^6 個は 1 回の実行の反復の上限のため 1 ループ 4 個ずつにした。1 個ずつの素直な書き方は、ページでは反復の上限で止まる。
- `docs/atcoder-gaps.md` は変えていない。
- 段階 6 の残り: Phase 4 の終了報告（型・メモリ・実行意味の ADR = 0008・0013・0015・0024、回帰テスト、固定レイアウト）と TODO・roadmap の更新。
- Vault: この環境では使えないため、参照も更新もしていない。

## 次回の最初

`git show origin/claude/classes-adr:docs/adr/0024-classes.md` の「段階」の 6 と「見直す条件」を読み、この報告の測定を ADR に足す形で Phase 4 の終了報告を書く。最初のコマンドは `node scripts/check-wasm.mjs tinygo | tail -c 600`。

## レビュー対応（444b506..aa88115 のレビュー）

- 日時: 2026-12-14T16:45Z〜16:51Z（`date -u` で取得。検査の時刻は下）
- Vault: この環境では使えないため、参照も更新もしていない。

### 指摘 1（重要）: 24 MB のごみでは、10^6 個ができあがった後に GC が走らない

- 事実だった。レビュアーと同じく `internal/pace/pace_blocks.go` の `look()` で GC ごとに回数・`Step` の数・HeapAlloc・HeapSys を出す計測ビルド（リポジトリには入れない）で確かめた。リストも木も、作る部分だけのプログラムは `Step` 1,000,000（木は 1,000,003）回で、最後の GC は 620,011（リスト）・578,146（木）回目、heap は 31 → 62 → 125 MB。前のごみ（3,000 個の配列）では GC は増えず、作り終えた後の GC は 0 回。木で「根からしかたどれない」状態の GC も 0 回だった。ネイティブの Go（`GODEBUG=gctrace=1`）でも、作る部分だけと全体で GC の回数が同じ 5 回だった。
- 失敗する試験を先に書くこと: WASM の検査からは GC の回数が見えない（ページの API に出していない）ので、自動の試験にはできなかった。上の計測ビルドでの再現を「失敗する試験」の代わりにした。GC の回数を出すビルド（`ristastack` と同じ形）を検査に足すことはできるが、TinyGo のビルドが 1 回増えるので、このレビュー対応では入れず、残りに書く。
- 直したこと（`scripts/check-wasm-nodes.mjs`）: ごみを 1,000 個の Int の配列 4,000 個（32 MB、要素の予算で 4,032,000）と、2,048 文字の String 7,000 個（保存の形は 1 文字 3 バイトで 43 MB、文字の予算で約 1,430 万）にした。木は要素の予算の残りが少なく（配列 4,400 個で予算で止まる）、文字列の予算は別なので、残りを String にした。反復は 4,000 + 10 + 7,000 回増え、ADR 0005 の上限の内。
- 計測ビルドでの結果（作りたてのインスタンス）:

| | 作る部分の Step | 7 回目の GC の Step | そのときの HeapAlloc / HeapSys | 配列だけのとき | String だけのとき |
|---|---|---|---|---|---|
| classList | 1,000,000 | 1,003,663（配列 約 3,660 個目） | 97 / 251 MB | 1,003,664 | 1,004,801（String 約 4,790 個目） |
| classTree | 1,000,003 | 1,003,168（配列 約 3,170 個目） | 101 / 251 MB | 1,003,168 | 1,004,152（String 約 4,140 個目） |

  - どちらも、作り終えた後（木は配列を捨てて根からしかたどれなくなった後）、走査の前に GC が 1 回走る。その後 heap は 251 MB になり、残りのごみは入る。配列だけ・String だけでもそれぞれ GC が走るので、余裕はおよそ 2 倍。余裕は TinyGo が heap を 2 倍ずつ増やすこと（125 MB → 251 MB）に依る。TinyGo の版が変わって作り終えたときの heap が 251 MB になれば、予算の内のごみでは足りない。そのことをコメントに書いた。
  - ネイティブの Go: 作る部分だけ 5 回、全体 6 回で、作り終えた後に 1 回走る（標準 Go の WASM ビルドは計測していない）。
  - 出力は変わらない（リスト `1000000`・`499999500000`、木 `1000000`・`499676091104`。ネイティブの `rista run` と WASM の両方）。
- 時間（ごみを増やした後。単位 ms、作りたてのインスタンスで 1 回の `run`、5 回、既定の階層）:

| | classList | arrayList | classTree | arrayTree |
|---|---|---|---|---|
| TinyGo WASM | 741・776・813・858・859（中央値 813） | 385・391・393・400・434（393） | 1,054・1,227・1,310・1,337・1,366（1,310） | 552・575・585・593・631（585） |
| 標準 Go WASM | 1,818・1,846・1,927・1,948・1,977（1,927） | 515・575・597・620・661（597） | 3,189・3,477・3,606・3,693・3,700（3,606） | 1,001・1,116・1,118・1,134・1,463（1,118） |
| ネイティブ `rista run`（壁時計、3 回） | 436・473・490（473） | 233・249・281（249） | 621・660・711（660） | 269・318・322（318） |

  - クラス版 / 配列版は中央値どうしの比: TinyGo WASM でリスト 2.1 倍・木 2.2 倍、標準 Go WASM でリスト 3.2 倍・木 3.2 倍、ネイティブでリスト 1.9 倍・木 2.1 倍。同じ実行どうしの最小・最大の比は TinyGo でリスト 1.7〜2.2 倍・木 1.7〜2.5 倍。
  - メモリ（実行の後）: TinyGo はクラス版 256 MiB（前は 128）、配列版 64 MiB。標準 Go はクラス版 209・225 MiB、配列版 57・52 MiB。ページは重い実行の後にインスタンスを作り直す（ADR 0021）。
  - `tools/check.sh` の中の `collectorMs`: TinyGo classList 690・arrayList 345・classTree 1,233・arrayTree 573、標準 Go 1,892・607・3,613・1,112。
- 判断は変わらない: 10^6 個が生きている間の GC を含めても、いちばん遅い標準 Go の classTree で約 3.7 s、TinyGo で 1.4 s 以下で、検査の上限 20 s の内。ADR 0024 の見直す条件（時間の上限を超えたとき）に当たらないので、列の置き場への切り替えはしない。
- TODO の行と、この報告の「変更」の段の 24 MB の記述を直した。上の「測定」の表は前のごみでの値として残し、そう書いた。

### 指摘 2（細かい点）: 比の範囲が表から出せない

- 事実だった。前の版の「TinyGo 木 2.0〜2.9 倍」などは出し方が書いておらず、表の値から出せない。「測定」の段の比を、表の同じ行の中央値どうしの比（出し方を明記）に直した。ごみを増やした後の値は上の表で、中央値の比と最小・最大の比を分けて書いた。前の報告の arrayList 295 は `tools/check.sh` の中の 1 回で、表には入れていない（「検証」の段にそう書いてある）。

### 指摘 3（細かい点）: ADR 0024 にない「配列版の 5 倍」という基準

- 事実だった。「判断」の行を直し、見直す条件は ADR 0024 の「時間の上限を超えたとき」だけで、配列版との比は参考として記録したものと書いた。新しい基準は決めていない。

### 検証（レビュー対応）

- 計測ビルド（`ccol-review/instr`、Go のコードはこのブランチと同じ）で上の表: 作る部分だけ・全体・配列だけ・String だけの 4 通りを 2 本で実行。
- ネイティブ `rista run`（このブランチの `go build ./cmd/rista`）で 4 本の出力。配列を 4,300 個にした木は通り、4,400 個で要素の予算で止まることも確かめた。
- `sh tools/check.sh`（ごみを増やしたコミット 5b1d820 の上）: 16:45:36Z〜16:49:30Z、終了コード 0。ブラウザの検査も Chromium 158.0.8127.88 で dist・dist-go の両方で動いた（skip ではない）。`check-debug-browser.mjs` の揺れは出なかった。ログは scratchpad の `ccol-check2.log`。
- その後のコミットはコメントと文書だけ（プログラムの文字列は同じ）。`node --check scripts/check-wasm-nodes.mjs` と、作りたてのインスタンスでの 4 本の出力を確かめた。`tools/check.sh` は回し直していない。
- `dist/rista.wasm`: 557,933 バイト（変わらない）。

### 未確認・残り（レビュー対応）

- 標準 Go の WASM ビルドで、作り終えた後に GC が走るかは計測していない（ネイティブの Go で確かめただけ）。
- （レビュー対応 2 で解決）GC の回数を検査が自動で確かめるしくみ（GC の回数を出すビルドと検査）は入れていない。TinyGo の版を上げたときは、この報告の計測ビルドの手順で余裕を確かめ直す。
- CI の runner での時間は測っていない。

## レビュー対応 2: 作り終えた後に GC が走ったことを検査が自動で確かめる

- 日時: 2026-12-14T17:34Z〜（`date -u`）。Vault は使えない環境なので参照していない。
- 指摘（スレッド）: ごみを増やしたが、作り終えた後に GC が走ったことを確かめる自動の検査がない。計測ビルドで手で確かめただけ。

### 選んだ方法と理由

比べた案:

- (a) WASM に小さな関数 `ristaCollections()`（インスタンスのこれまでの GC の回数）を足し、検査が実行の前後で読む。「作り終えた後」を見るには、1 つの実行の途中では JS から読めない（`ristaEvaluate` の 1 回の呼び出しが 1 本のプログラムで、途中で JS に戻らない。プログラムどうしは状態を共有しない）ので、同じプログラムを 2 回、別々の作りたてのインスタンスで動かして差を取る。
  - 作る部分だけのプログラムと全体のプログラムを別の文字列にすると、コンパイルの割り当てが違い、ヒープの出発点がずれる。そこで 1 本のプログラムにし、作り終えた直後に `IF readInt() == 1 { ごみ・走査・出力 }` の門を置いた。入力 `0` と `1` は同じ長さなので、門までは同じプログラム・同じ入力の長さ・同じ作りたてのインスタンスで、割り当ては同じ順に同じだけ起き、GC も同じ所で走る。入力 `1` の実行が入力 `0` より多く GC を数えれば、その GC は門の後、すなわち 10^6 個ができあがった後に（木は配列を捨てて根からしかたどれなくなった後に）、全部が生きている間に走ったもの。`readInt` 自体は両方で走るので差に入らない。
  - TinyGo の回数は `runtime.poolGCCount`（ペーサーと同じ。GC は世界を止めて走るので、数えた回数に途中のものは入らない）。4 本とも入力 `0`/`1` で 3/4・5/7・3/4・2/4 回で、既定・`--liftoff-only`・`--no-liftoff` と、続けて 2 回の実行で同じだった（決定的）。
  - 費用: 検査が作る部分だけの実行を 4 本ぶん（`check-wasm.mjs` は TinyGo 版を 3 パス、標準 Go 版を 1 パス）多く動かす。その分だけの時間は測っていない。`check-wasm.mjs` 全体は 65 s（17:43:36Z〜17:44:41Z）。
- (b) 回数を出すビルドタグ（`ristastack` と同じ形）の TinyGo ビルドを検査に足す: ページの WASM は変わらないが、TinyGo のビルドが 1 回増え（`-tags ristastack` の今のビルドで 9.2 s、タグなしで 9.3 s。同じ機械でキャッシュがある状態で 1 回ずつ）、標準 Go 版にも別のビルドが要る。検査は出荷するビルドではなく別のビルドで動く。
- (c) 1 本の実行の中で GC を観測する方法（メモリの大きさ、出力など）: 実行の途中で JS に戻らないので、どれも実行の後にしか読めない。メモリが増えたことは GC が走った証拠にならない。

決定: (a)。出荷するビルドそのもので確かめられ、ビルドは増えず、WASM の増分は TinyGo 版で 629 バイト。

### 変更

- `internal/pace`: `Collections()` を足した。TinyGo の WASM（`pace_blocks.go`）は `collections()`（`runtime.poolGCCount`）をそのまま返す。ほかのビルド（`pace_other.go`、標準 Go の WASM とホストの `go test`）は `runtime.ReadMemStats` の `NumGC`（世界を止めるので実行の外でだけ呼ぶ）。`pace_test.go` に `TestCollectionsCounts`（`runtime.GC()` の後に増える）。
- `cmd/rista-wasm/main.go`: `ristaCollections` を登録（ページは使わない）。
- `web/wasm.mjs`: `names` に `collections` を足し（前のインスタンスの関数は `start` が globalThis から外す）、`loadRista` の戻り値に `collections()`。`web/debug/session.mjs`: デバッグ用 WASM も同じ main なので、`pageNames` に `ristaCollections` を足し、デバッグのインスタンスの関数が globalThis に残らないようにした。
- `scripts/check-wasm-nodes.mjs`: 4 本のプログラムに上の門を入れ、`checkNodes` が入力 `0`（出力は空）と `1`（今までと同じ出力と時間の上限）で別々の作りたてのインスタンスで動かし、差を `afterBuild` として返す。インスタンスは作り直さない（`recycleBytes: Infinity`）ので、後の回数は実行したインスタンスのもの。`afterBuild` が 0 なら失敗。`check-wasm-collector.mjs` はそれを `collectorMs.afterBuild` に出す。
- `scripts/check-wasm.mjs`: 0 を失敗にするのは TinyGo 版だけ（`{ afterBuild: variant === "tinygo" }`）。理由は次の段。

### 標準 Go 版では、リストを作り終えた後に GC が走らない（新しく分かったこと）

- `check-wasm.mjs` は TinyGo 版（`dist`）と標準 Go 版（`dist-go`）の両方で `checkCollector` を動かす（`checkVariant` の中。確かめた）。そこで両方で失敗にするつもりだったが、標準 Go 版の `classList` は今のごみでも `afterBuild` が 0（作る部分だけ 3 回、全体 3 回。2 回の実行で同じ）。ほかは `arrayList` 4、`classTree` 1、`arrayTree` 3〜4。
- 理由（`HeapAlloc`・`NextGC`・`TotalAlloc` を返すようにした計測ビルド、リポジトリには入れない）: 標準 Go の GC は、前の GC で生きていた量だけヒープが増えると走る（GOGC=100）。リストを作り終えたときヒープは 122 MB、次の GC は 244 MB で、122 MB のごみが要る。今のごみ（配列 31 MB・String 41 MB、`TotalAlloc` で測定）は 72 MB。木は作り終えて 137 MB・次が 201 MB で、64 MB に対して 72 MB なので走るが、余裕は約 1.1 倍しかない。
- ADR 0005 の上限の内でごみを増やせるか: リストの要素の予算の残りは約 677 万で、Int の配列は 1 要素約 7.75 B、オブジェクトは約 10〜13 B（欄 0・1・2 個のクラスで測定）、`Set` の鍵は 2 要素で約 65 B、`Map` の鍵は 3 要素で約 97 B（どちらも 1 要素あたり約 32 B）。String は 16,777,216 文字で約 48 MB まで（`x`・`ᚱ`・絵文字で同じ大きさだった）。`Set`・`Map` なら予算の上では足りるが、`FOR` の反復の残り（リスト約 49 万回、木約 15 万回）と、TinyGo で 10^6 個が生きている間に作る小さな物が増えることの時間を測り直す必要があり、木は反復が足りない。このレビュー対応では、ごみの形は変えなかった。
- そのため、標準 Go 版の数は `collectorMs.afterBuild` に出すだけにし、失敗にはしない。このことを `check-wasm-nodes.mjs` のコメントに書いた。10^6 個の上での GC の時間が問題になったのは TinyGo の GC（ADR 0014・0015）で、元のごみの目的も TinyGo 版。標準 Go 版でも確かめるかどうか（ごみを `Set`/`Map` に変える、または上限を変える）は判断が要るので、TODO の残りに書いた。

### WASM の大きさ（`ls -l`、変更の前後で `sh scripts/build-wasm.sh` と `sh scripts/build-wasm.sh go`）

| | 前 | 後 | 増分 |
|---|---|---|---|
| `dist/rista.wasm`（TinyGo） | 557,933 | 558,562 | +629 |
| `dist/rista-debug.wasm` | 594,041 | 594,670 | +629 |
| `dist-go/rista.wasm`（標準 Go） | 3,419,599 | 3,433,724 | +14,125 |
| `dist-go/rista-debug.wasm` | 3,515,999 | 3,529,998 | +13,999 |

- 標準 Go 版の増分のほとんどは `runtime.ReadMemStats`（その部分を 0 を返すだけにすると +816 バイト）。ほかに回数を読む公開の方法は `runtime/debug.ReadGCStats`（+20,358）と `runtime/metrics.Read`（+121,701）で、どちらも大きい。標準 Go の WASM で、関数の中で `runtime.GC()` を呼んで途中の GC を終わらせてから読む形も試したが、`classList` の数は変わらなかった（途中の GC が数え漏れているのではない）ので入れていない。

### 前のごみで失敗することの確認（コミットしていない）

- scratchpad に `check-wasm-nodes.mjs` を写し、ごみだけを前の形（1,000 個の Int の配列 3,000 個、String なし）に戻して、TinyGo 版の `dist` で `checkNodes` を動かした（17:42:23Z）: `classList: no collection after the million nodes were made (3 while making them, 3 in all)` で失敗。失敗にしない写しで 4 本の数を出すと、作る部分だけ/全体が 3/3・5/6・3/3・2/2（`afterBuild` は 0・1・0・0）。今のごみでは 3/4・5/7・3/4・2/4 で通る。前の計測ビルドでの結果（前のごみでは作り終えた後の GC が 0 回）と合う。

### 検証（レビュー対応 2）

- `gofmt -l cmd internal`: 何も出ない。`go vet ./...`: 通った。`go test ./...`: 全部 ok（17:43:08Z〜17:43:32Z）。
- `node scripts/check-wasm.mjs`: 通った（17:43:36Z〜17:44:41Z）。`afterBuild` は TinyGo 版 1・2・1・2、標準 Go 版 0・4・1・3。
- `sh tools/check.sh`: 1 回目（17:44:46Z〜17:49:52Z）は `check-debug-browser.mjs` が `dist`（TinyGo 版）で `paused deep in the recursion: NaN` で失敗した（ほかはそこまで全部通り、`check-wasm.mjs` も通った）。既知の揺れは `dist-go` で出るものとされていたが、同じ検査の同じ種類（一時停止の位置が時間に依る）と見て、1 回だけ回し直した。2 回目（17:50:10Z〜17:54:30Z）は終了コード 0。ブラウザの検査は Chromium 158.0.8127.88 で `dist`・`dist-go` の両方で動いた（skip ではない）。ログは scratchpad の `ccnt-check-run1.log`（1 回目）と `ccnt-check.log`（2 回目）。
- その後 `check-wasm-nodes.mjs` のコメントを 1 か所直し、`node --check` と `node scripts/check-wasm.mjs`（17:54:44Z〜17:55:51Z、通った）を回し直した。`tools/check.sh` は回し直していない。

### 未確認・残り（レビュー対応 2）

- 標準 Go 版で 10^6 個の上の GC を求めるか（上の段）。判断が要る。
- `check-debug-browser.mjs` の揺れが `dist` でも出た。今回の変更（`web/debug/session.mjs` の `pageNames` に 1 つ足しただけ）との関係は調べていない。
- 作る部分だけの実行を足した分の検査の時間は分けて測っていない。CI の runner では回していない。
- TinyGo の版を上げて作り終えたときのヒープが変わり、ごみが足りなくなれば、この検査が失敗して知らせる（前の段の「計測ビルドで確かめ直す」は要らなくなった）。

### 次回の最初

- `scripts/check-wasm-nodes.mjs` の `checkNodes` と、`node scripts/check-wasm.mjs` の出力の `collectorMs.afterBuild`。

## レビュー対応 3: ee60a91 のレビュー（指摘は小さなものだけ）

- 日時: 2026-12-14T18:01Z〜18:13Z（`date -u`）。Vault は使えない環境なので参照していない。
- レビューの結論: 正しさの問題はない（TinyGo 版の回数は時間に依らず、ごみなしの写しでは `afterBuild` が 0/0/0/0 で偽の合格は出ない）。小さな指摘 5 つ。どれも動きを変えないので、先に失敗するテストは書いていない。

### 指摘と対応

- `check-wasm-nodes.mjs` の使わない `builtMs`: 消した（`runMs` を除いた残りを比べるのは同じ）。作る部分だけの時間は出力に足していない（足すと `collectorMs` の形が変わる。時間はレビューで測られている: TinyGo 約 1.8 s・標準 Go 約 6.0 s／パス）。
- 前の段の「GC の回数を検査が自動で確かめるしくみは入れていない」: 「レビュー対応 2 で解決」と書き足した。
- ADR 0019 の WASM の JS の API: `ristaCollections()` は検査のためだけで互換性の対象ではない、と書き足した。`ristaDebug*` は今回の範囲外として触れていない。
- `TestCollectionsCounts` は標準 Go の道しか試していない、という指摘: 受けない。`tools/check.sh` は `tinygo test -target wasm ./internal/pace` を回し、そのビルドタグ（`tinygo info -target wasm`: `tinygo.wasm`・`gc.precise`・`tinygo.unicore`）では `pace_blocks.go`（`runtime.poolGCCount`）が使われる。`-run TestCollectionsCounts -v` で PASS を確かめた（18:01Z）。そのことをテストのコメントに書いた。
- 大きさの目安: 変えていない（`check-wasm-nodes.mjs` は 259 行）。

### `check-debug-browser.mjs` の揺れ

- レビューの指摘どおり、揺れは `dist-go` だけでなく `dist` でも出る（前の報告の書き方は不十分だった）。
- `sh tools/check.sh` は 2 回とも `dist` の `paused deep in the recursion: NaN` で止まった（1 回目 18:01:37Z〜18:05:49Z、2 回目 18:05:54Z〜18:09:51Z。ログは scratchpad の `ccnt-check2-run1.log`・`ccnt-check2.log`）。それより前の検査（`go test`・`tinygo test`・`check-wasm.mjs` など）は 2 回とも通った。`afterBuild` は TinyGo 版 1/2/1/2、標準 Go 版 0/4/1/3。
- その検査だけを続けて回すと: `dist` 3 回中 1 回、`dist-go` 2 回中 1 回失敗（18:10Z）。`dist` で今の `session.mjs` 6 回中 1 回失敗、`dist/debug/session.mjs` だけ 32702c2 のもの（`ristaCollections` を外さない）にすると 6 回中 6 回失敗（18:11Z。戻した）。今回の `pageNames` の変更が揺れを生んでいるのではない。古い形で増えるのは、デバッグのインスタンスが globalThis に残るためと思われるが、調べていない。
- `tools/check.sh` の止まった所より後（`check-editor-browser.mjs dist`、`check-browser.sh dist-go`（3 つのブラウザの検査）、末尾の `cmp`・`grep`・`test`）は別に回して通った（18:12:09Z〜18:12:28Z、ログ `ccnt-check2-rest.log`）。したがって `tools/check.sh` の 1 回の通しでは通っていない。

### 未確認・残り（レビュー対応 3）

- `check-debug-browser.mjs` の一時停止の位置の揺れを直すこと（時間に依らない待ち方にする）は別の作業。
- 標準 Go 版で 10^6 個の上の GC を求めるかは、前の段のとおり判断が要る。

### 次回の最初

- `scripts/check-debug-browser.mjs` の 225〜231 行（一時停止の後の `#debug-frames`）。

## レビュー対応 4（談話室スレッド 1 #4014〜#4016、2026-12-14T18:53:42Z）

- 指摘: 標準 Go 版の WASM の +14 KB（`runtime.ReadMemStats`）は、数を失敗にしないのだから払う理由が薄い。
- 対応: `cmd/rista-wasm` の `collectionCount` を build tag で分けた。TinyGo 版（`collections_tinygo.go`）は今までどおり `pace.Collections()`、標準 Go 版（`collections_go.go`）は `-1`（数えない）。`scripts/check-wasm-nodes.mjs` は `-1` を「数えない」と読み、そのビルドの `afterBuild` を `null` にする。`afterBuild` を求められたビルドが数えないなら失敗する。`internal/pace` の `Collections`（標準 Go の道）は `go test` の `TestCollectionsCounts` だけが使う。
- サイズ: `dist-go/rista.wasm` 3,433,724 → 3,420,302 バイト（32702c2 の 3,419,599 から +703）。`dist/rista.wasm` は 558,562 バイトで変わらない。
- 確認: `go build ./...`、`go vet ./cmd/...`、`GOOS=js GOARCH=wasm go vet ./cmd/rista-wasm`、`sh tools/check.sh` exit 0（2026-12-14T18:4x〜18:50Z。TinyGo の afterBuild 1/2/1/2、標準 Go は null）。最初の実行は新しいファイルに `js && wasm` の tag が無く、ネイティブの build で `main` が無いと落ちたので、tag を足して直した。
- Vault はこの環境では使えない（参照・更新していない）。
