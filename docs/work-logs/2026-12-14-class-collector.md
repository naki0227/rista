# 作業報告: 10^6 個のオブジェクトと GC の測定、クラスの例とページ（2026-12-14）

- 日時: 2026-12-14T16:17Z〜（`date -u` で取得。検査の終わりの時刻は下の「検証」）
- ブランチ: `claude/class-collector`（`claude/proggen-classes`（#78）の上。#78 は `claude/class-interface`（#77）と #69 の上）
- ADR: ADR 0024 段階 6 の残りのうち、「`check-wasm-collector.mjs` に 10^6 ノード（TinyGo の時間の上限）を足し、遅いと測れたときだけクラスごとの置き場に変える」と「`examples/` とページの例」。Phase 4 の終了報告は次の段。ADR 本文は別ブランチ `claude/classes-adr`（#64）にあり、このブランチの `docs/adr` にはない。

## 目的

ADR 0024 の 8「GC」は、1 オブジェクトが Go の割り当て最大 4 つになり、10^6 ノードでは ADR 0015 が避けた「小さな物が多い」形に近いことを欠点として挙げ、段階 6 で測って遅ければ列の置き場（`value{a: 置き場, i: 行}`）に変えるとしている。見直す条件は「段階 6 の測定で、TinyGo の GC が 10^6 ノードで時間の上限を超えたとき」。これを測る。あわせてクラスの例とページの例を足す。

## 変更

- `scripts/check-wasm-nodes.mjs`（新規、200 行）: `check-wasm-collector.mjs` から呼ぶ。作りたての WASM のインスタンスで 4 本を動かし、出力を固定し、時間を `collectorMs` に出す（上限 20 s、ほかの GC の検査と同じ）。
  - `classList`: `CLASS Node { val Int᛬ next Node }` を先頭に 10^6 個つないだ連結リスト。生きている間に 1,000 個の Int の配列を 3,000 個（24 MB）作って捨て、先頭からたどって和を出す（`1000000`・`499999500000`）。
  - `classTree`: `CLASS Tree { key Int᛬ left Tree᛬ right Tree }` の 10^6 個の完全二分木（i の子は 2i+1・2i+2、鍵は線形合同法）。作るのに使った `[]Tree` を捨て、根からしかたどれない状態でごみを作り、スタックで走査して個数と鍵の和を出す（`1000000`・`499676091104`。和は同じ生成器の Python、ネイティブのインタプリタ、生成 C++ で一致）。
  - `arrayList`・`arrayTree`: 同じ形を `[]Int` と添字で書いたもの。オブジェクトの費用を比べるため。
  - ADR 0005 の上限との関係（上限は上げていない）: `FOR` の反復は 1 回の実行の合計で 1,000,000 回なので、作る・つなぐ・たどるループは 1 回に 4 個（木の走査は 1 回にノードと 2 つの子の 3 個）を扱う。10^6 個を一度に生かすという測りたいことは変えずに、木は約 85 万回、リストは約 50 万回の反復に収めた。要素の予算 16,777,216 は、ノード 1 個が 8 + 欄の数（ADR 0024 の 11）なのでリストが 10,000,000、木が 11,000,000 と作るときの配列 1,000,008、ごみ 3,024,000 と走査のスタック。木は予算の 1,600 万の手前にある（ごみを増やすと予算で止まる）。呼び出しは使わない（呼び出しの上限 1,000,000 に当たるので、走査は再帰にしない）。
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

単位は ms。WASM は `runMs`（作りたてのインスタンスで 1 回の `run`）。複数の値は別々の実行。

| | classList | arrayList | classTree | arrayTree |
|---|---|---|---|---|
| TinyGo WASM（既定の階層） | 474・562・640・644・763 | 367・370・376・385・390 | 1,005・1,082・1,093・1,165・1,216 | 399・498・522・557・582 |
| TinyGo WASM `--liftoff-only` | 928 | 550 | 1,708 | 876 |
| TinyGo WASM `--no-liftoff` | 1,179 | 347 | 1,207 | 481 |
| 標準 Go WASM | 1,616・1,622・1,631・1,636・1,716 | 463・582・602・630・655 | 2,817・2,914・2,943・2,946・3,004 | 1,104・1,167・1,193・1,218 |
| ネイティブ `rista run`（プロセスの起動を含む壁時計） | 387・408・435 | 204・230・273 | 641・647・689 | 278・288・301 |
| 生成 C++ `g++ -O2`（同上） | 31・40・40 | 28・39・40 | 50・56・62 | 25・38・45 |

- クラス版 / 配列版: TinyGo WASM でリスト 1.3〜3.4 倍、木 2.0〜2.9 倍。標準 Go WASM でリスト 2.5〜3.7 倍、木 2.4〜2.7 倍。ネイティブで約 1.5〜2.4 倍。C++ は差が小さい（置き場の `deque` に作り、走っている間は解放しない）。
- WASM のメモリ（実行の前 → 後）: TinyGo はクラス版 8 → 128 MiB（両方）、配列版 8 → 64 MiB。標準 Go はクラス版 3 → 159 MiB（リスト）・176 MiB（木）、配列版 57・44 MiB。ページは重い実行の後にインスタンスを作り直す（ADR 0021）。
- 判断: どれも検査の上限（20 s）と ADR 0005 の上限の内で、配列版の 5 倍を超えず、病的に遅くはない。ADR 0024 の見直す条件（時間の上限を超える）に当たらないので、列の置き場への切り替えはしない。ADR 0024 の本文はこのブランチにないので、測った値はここに記録し、ADR への追記は Phase 4 の終了報告の段で ADR の PR と合わせる。

## 検証

- `gofmt -l .`: 出力なし。`go vet ./...`: 問題なし。`go test ./...`: すべて ok（新しい例を加えて）。
- `go test -tags ristadebug ./internal/interp -run Debug`: ok（デバッガの試験は新しい例も読む）。
- `sh scripts/check-cpp.sh`: 終了コード 0（ゴールデン 121、例 31（前は 29）、魔法陣 5。GCC 13.3）。160 s。
- `node scripts/check-wasm.mjs`（ページの例を入れた後、単独）: 成功、52 s。
- `sh tools/check.sh`: 1 回目（16:20:18Z〜16:24:04Z）は終了コード 1。`check-circle-invariance.mjs` がページの例 `classes` を魔法陣に描いて動かし、「a magic circle cannot hold an INTERFACE yet」で出力が無く失敗した（下の「直したこと」）。直した後の 2 回目（16:26:36Z〜16:30:13Z、217 s）は終了コード 0。Playwright の Chromium 158.0.8127.88 でブラウザの検査も dist・dist-go の両方で動いた（skip ではない）。`check-debug-browser.mjs` の揺れは出なかった。2 回目の `collectorMs` は TinyGo classList 560・arrayList 295・classTree 998・arrayTree 498、標準 Go 1,548・645・2,354・991（上の表に含めていない値）。
- `dist/rista.wasm`: 557,933 バイト。変更の前後で同じ（Go のコードは変えていない）。

## 未確認・残り

- CI の runner での時間は測っていない。`check-wasm.mjs` は TinyGo を 3 回（既定・`--liftoff-only`・`--no-liftoff`）と標準 Go を 1 回動かすので、4 本で 1 回あたり TinyGo 約 2〜4 s・標準 Go 約 6 s、合計で 15〜20 s ほど増える見込み。
- ブラウザの E2E（`check-*-browser.mjs`）は特定の例（fizzbuzz・functions・control・basic）だけを選ぶ。新しい例は heap・set・map と同じく `check-wasm.mjs` と `check-wasm-packs.mjs` で確かめ、ブラウザで選んで動かすことはしていない。BROWSER_NOTE
- 魔法陣から実行するボタンで新しいページの例を動かすと「a magic circle cannot hold an INTERFACE yet」になる（段階 5 まで。説明の段落に書いた）。
- 10^6 個は 1 回の実行の反復の上限のため 1 ループ 4 個ずつにした。1 個ずつの素直な書き方は、ページでは反復の上限で止まる。
- `docs/atcoder-gaps.md` は変えていない。
- 段階 6 の残り: Phase 4 の終了報告（型・メモリ・実行意味の ADR = 0008・0013・0015・0024、回帰テスト、固定レイアウト）と TODO・roadmap の更新。
- Vault: この環境では使えないため、参照も更新もしていない。

## 次回の最初

`git show origin/claude/classes-adr:docs/adr/0024-classes.md` の「段階」の 6 と「見直す条件」を読み、この報告の測定を ADR に足す形で Phase 4 の終了報告を書く。最初のコマンドは `node scripts/check-wasm.mjs tinygo | tail -c 600`。
