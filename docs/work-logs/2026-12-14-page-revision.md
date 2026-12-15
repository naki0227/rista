# 作業報告: ページにビルドしたコミットを表示する（2026-12-14）

- 日時: 2026-12-14T21:09Z（作業環境の `date -u`）
- 目的: Phase 7 の残り「ページの版の表示」（TODO の OSS 公開品質の行）。ADR 0019 が書いていた方針（ビルド時に `index.html` に埋める、WASM には入れない）どおりにする。
- 変更:
  - `scripts/build-wasm.sh`: `git rev-parse --short=12 HEAD` を `@REVISION@` に埋める。コミット前の変更があれば `+dirty`、git が無ければ `unknown`。sed に渡るのは `[0-9a-f]`・`+dirty`・`unknown` だけ。
  - `web/index.html`・`web/style.css`: 見出しの下に「コミット 612554530cdb」の形で小さく出す。
  - `tools/check.sh`: 両版の `index.html` に 12 桁のコミット（か `unknown`）があり、`@…@` の置き場所が残っていないことを確かめる。
  - ADR 0019（提案のまま）の該当の文と TODO を更新。
- 理由: 配信中のページがどのコミットか分からない（ADR 0019 の「背景」）。タグはまだ無く、リリースを出すかはオーナーの判断待ちなので、版の番号ではなくコミットを出す。
- 影響: WASM は変わらない（ページの HTML だけ）。公開ドメインに出るのは次の手でのデプロイから（この作業ではデプロイしていない）。
- 確認: `sh tools/check.sh` exit 0（両版の `index.html` に `612554530cdb+dirty`。作業中の未コミットの変更があったため）。CI はこの PR で確かめる。
- 未確認: git の無い環境で `unknown` になる経路は手で試していない。タグからビルドしたときにタグ名を出すかは決めていない（ADR 0019、オーナーの判断）。
- Vault: この環境では使えないので、参照も更新もしていない。
- 次回の最初のコマンド: `sh scripts/build-wasm.sh && grep -o 'id="revision">[^<]*' dist/index.html`

## レビュー対応（2026-12-14T21:34Z、`date -u`）

- スレッド 1 の #4044〜#4047: 表示は HTML を作った時点のコミットで、キャッシュに古い WASM が残ると動いている WASM と一致しない。ページの説明（`title`）と ADR 0019 の文に、その範囲を書いた。
- 公開ページに `+dirty` が出るのを防ぐため公開用のビルドを失敗させる案は、デプロイの手順（手で行う）とともにオーナーの判断にした（ADR 0019 に追記）。
- 確認: `sh scripts/build-wasm.sh && sh scripts/build-wasm.sh go` の後、`tools/check.sh` の該当部分の `grep` を両版に手で実行し、両方とも通った。全体の `tools/check.sh` は再実行していない（HTML の属性と文書だけの変更）。
