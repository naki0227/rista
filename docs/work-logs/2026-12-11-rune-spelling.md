# 作業報告: 新フサルクの綴りの決定（ADR 0016 段階 4）

- 日時: 2026-12-11T09:22Z（`date -u` で取得）
- ブランチ: `claude/rune-spelling`（`claude/circlefile-cli`、#56 の上に積む）

## 目的

オーナーが 2026-12-11 に、ルーンの綴りの決まりと各語の綴りを開発側に任せた（「綴りとか決まりの話は、すごい、調べて決めてほしい」）。調べて決め、試案のパック `younger-draft` を採用した綴りのパック `younger` に置き換える。

## 調べ方

- 3 つの調査を並べた: 綴りの決まり（ルーン碑文のデータベース SRD で、実際の碑文がどう書いたか）、語彙（Zoëga・Cleasby–Vigfusson）、現代アイスランド語の計算機用語と候補の語の碑文での例。
- 決定の案を 1 つにまとめ、2 人のレビュアーがそれぞれ「出典の URL と引用が本当にあるか」「綴りが規則と音価に合うか、碑文の ID と翻字が正しいか」を確かめ、その結果で直した。
- 結果は `docs/adr/0016-stage4-spelling.md`（出典・引用・残る疑問・レビューで直したことをそのまま残す）。要点は ADR 0016 の「段階 4 で決めたこと」。

## 変更

- `packs/younger.tsv`（新規、17 行すべて adopted、出典の URL つき）、`packs/younger-draft.tsv`（削除）、`packs/packs.tsv`、`internal/lexicon/zz_tables.go`（生成）。
- 型名もルーンになった（ᚼᛅᛁᛚᛏᛅᛚᛅ など）。FALSE は ᚱᛅᚾᚴᛏ から ᚢᛋᛅᛏ に変わった。ほかの予約語の綴りは試案と同じ。
- 試験と試験データ: `younger-draft` を `younger` にし、型名と FALSE を新しい綴りに直した。`internal/syntax/testdata/packs/younger/`（`go test -update` で作り直した）、`internal/circlefile/testdata/ok/fizzbuzz-younger.*`（`scripts/make-circlefile-golden.mjs` で作り直した）。
- 認識の関門の試験（`TestGateAlternatives`）は、TRUE ᛋᛅᛏ と FALSE ᚢᛋᛅᛏ の取り違えそのものを例にした。
- ブラウザの試験: ビルドのパックに試案がなくなったので、「試案」の印はページの単体の試験（`check-page.mjs` の `packLabel`）だけで確かめる。
- 文書: ADR 0016（状態・段階 4・問いの答え）、`docs/owner-decisions.md`（D0015-1・D0017-7・D0020-1・D0016-3/5/7/8/9 の答え）、TODO、README、`specification/language-packs.md`。

## 理由と選んだこと

- 試案のパックを残すと、ほとんど同じ綴りのパックが 2 つ並ぶ。`younger-draft` は公開していない（リリースなし）ので、別名を残さず置き換えた。
- TRUE と FALSE が1ルーン差なのは、調査の決定どおり残した（意味の正しさを優先）。代わりに認識では人が必ず確かめる（D0020-1）。取り違えが試験で出たら FALSE を *rangt* に替える。

## 検証

- `go test ./...`: ok。
- `node scripts/check-wasm-packs.mjs`・`check-page.mjs`・`check-editor-file.mjs`・`check-circle-invariance.mjs`・`check-wasm-recycle.mjs`: ok。
- `sh tools/check.sh`: 結果は下の追記。

## 未確認

- ルーン学者のレビュー。調査が読めなかった二次資料（Barnes、Spurkland）、ONP、Tölvuorðasafn の本体（ボット対策で読めず、更新リストだけ読んだ）。SRD の割合の再集計。
- Private Vault は参照していない（この環境では使えない）。

## 次回

- 短枝の入力を長枝に正規化する（ADR 0016 段階 4 の問い 5 の決定）。
- D0015-1（`STRUCT`）の実装。

## 追記（検証の結果）

- `sh tools/check.sh`: 1 回目はブラウザの試験（`check-page-browser.mjs`）で止まった。辞書の欄で、採用した行の出典の URL がリンクになったため（試案の行は出典が URL でなかった）。試験を「採用した行の https の出典と、注入した1つ」に直し、`sh scripts/check-browser.sh dist dist-go` と `tools/check.sh` の残り（117 行目以降）を流して exit 0。ブラウザより前の段は 1 回目で通っている。
- `sh scripts/check-cpp.sh`: exit 0（例 26、魔法陣 5）。`gofmt -l`: なし。`go vet ./...`: ok。
- `dist/rista.wasm`: 441,448 バイト（前の 441,318 から +130。型名の綴りが長くなった分）。
