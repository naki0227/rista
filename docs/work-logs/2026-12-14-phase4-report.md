# 作業報告: Phase 4 の終了報告（2026-12-14）

- 日時: 2026-12-14T17:07Z〜（`date -u` で取得。検証の時刻は下）
- ブランチ: `claude/phase4-report`（`claude/class-collector`（PR #79）の上。#79 は #78・#77・#76・#75・#74・#72・#71 と、取り込んだ #69 の上）
- ADR: ADR 0024（PR #64、未マージ。`git show origin/claude/classes-adr:docs/adr/0024-classes.md` で読んだ）段階 6 の最後の項目「Phase 4 の終了報告」。

## 目的

[roadmap.md](../roadmap.md) の Phase 4 の終了条件「型・メモリ・実行意味の ADR と回帰テスト、配列でも固定レイアウト」を、項目ごと・機能ごとに、ADR の状態と実在する試験で確かめ、判定する。

## 変更

- `docs/phase4-report.md`（新規、189 行）: ADR の状態の表、機能ごとの ADR・回帰テスト・残り、「配列でも固定レイアウト」の意味と証拠、判定の表、残る作業、オーナーの判断待ち。
- `TODO.md`: 「クラス・配列」の行の「残り: 段階 6 の残り（Phase 4 の終了報告）」を、報告へのリンクと判定に置き換えた。
- `docs/roadmap.md` は変えていない。ロードマップは「実際の進捗は TODO.md を参照」と書き、進捗の注記の書き方を持たないため。

## 調べ方

- ADR の状態は各 ADR の「状態」の行と `docs/owner-decisions.md`（このブランチのものと、PR #64 のもの）から写した。D0024-1〜17 の答えは PR #64 の owner-decisions.md にあり、このブランチの owner-decisions.md にはまだ無い。
- PR の状態は GitHub の REST API（`gh api repos/naki0227/rista/pulls?state=all`）で見た。#61〜#79 はすべて open（マージされていない）。
- 試験の名前・ゴールデン・CI の手順は、このブランチで `grep` と `ls` で有ることを確かめたものだけを書いた（`internal/compiler/testdata` のゴールデン 121 組、`.github/workflows/ci.yml` の差分テストの正規表現、`tools/check.sh`、`scripts/check-cpp.sh`、`scripts/check-wasm-nodes.mjs`）。
- 固定レイアウトは、ADR 0024 の 7.7 と D0024-15 の答え (a) を意味とし、`internal/interp/object.go`（`classLayout`）・`record.go`・`array.go` と、ゴールデン `record_basic.cpp.golden`・`class_list.cpp.golden`・`class_bfs_tree.cpp.golden` の構造体の形で確かめた。意味はオーナーが決めたもの（D0024-15）で、この作業では決めていない。

## 判定（要約）

Phase 4 全体は「一部（未完了）」。回帰テストと固定レイアウト（(a) の意味）は PR スタックの上で満たすが、PR がマージされていない。型・メモリ・実行意味の ADR は全部あるが、0010〜0015・0022 は提案のまま。魔法陣はクラス・interface・`STRUCT` を断る（ADR 0024 段階 5 は未着手）。詳しくは報告の「判定」。

## 検証

- `go test ./...`（go1.27.4 linux/amd64）: 2026-12-14T17:08:49Z〜17:09:17Z、全パッケージ ok（`internal/check`・`tools/packgen` は試験なし）。
- 文書のリンクの検査: `tools/check.sh` に Markdown やリンクの検査は無い（`grep` で確かめた）。代わりに、この作業で書いた 2 つの文書と `TODO.md` の相対リンクについて、指す先のファイルが有ることを手元のスクリプトで確かめた（下の「リンクの確認」）。見出しのアンカーは、G-1・G-6・G-7 の見出しの文字から作った形を目で比べただけで、GitHub の表示では確かめていない。
- `tools/check.sh` の全体・`scripts/check-cpp.sh`・差分テスト（`RISTA_CPP_DIFF`）・ブラウザの検査は、この作業ではコードを変えていないので動かしていない。報告に書いた試験が通ることは、それぞれの PR の作業報告と CI の結果に頼っている。

### リンクの確認

2026-12-14T17:12Z ごろ、`docs/phase4-report.md`・この作業報告・`TODO.md` の相対リンク（`](…)` の形、`http` を除く）を、作業ファイル置き場の短い Python のスクリプトで、指す先のファイルが有るか確かめた。見つからないものは 0 件。アンカー（`#…`）は確かめていない（G-1・G-6・G-7 は、owner-decisions.md の既存のリンクと同じ作り方の形にした）。

## 未確認・残り

- PR #64・#69・#71〜#79 のマージ（オーナーの操作）。マージ後に `docs/owner-decisions.md` に D0024 の行が入ることを確かめる。
- `docs/atcoder-gaps.md` のクラスの記述（ADR 0024 段階 6 の項目。この報告では書いていない）。
- ADR 0024 段階 5（魔法陣のクラス）、任意の段階 3（`STRUCT` のメソッド）。
- 固定レイアウトを `static_assert` などで直接確かめる試験は無い。
- 共通知識 Vault はこの作業環境では使えず、参照も更新もしていない。

## 次回の最初

- `docs/phase4-report.md` の「残る作業」から。マージが進んだら `git log origin/main` で #64・#71〜#79 が入ったかを見て、報告の「前提」と判定の表を更新する。
