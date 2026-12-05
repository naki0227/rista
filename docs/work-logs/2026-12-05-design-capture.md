# 初期設計の取り込み

実測日時: 2026年12月05日 12時43分06秒（JST、資料確認時点）。

目的: 設計対話をRistaの実作業リポジトリに引き継ぐ。名称・拡張子を確定し、過去の候補と理由を残す。

確認: GitHub repository metadata / contents / branches/main を取得。作成時点は空リポジトリ、既存CIなし。READMEを初回コミットし、設計資料は別ブランチにまとめる。

変更: README、TODO、research-and-background、ADR候補、language-spec、lexical.regex、syntax.ebnf、spatial-grammar、language-packs、runtime、当報告。実装コードなし、既存コード・依存への影響なし。先行実装の転載なし。

設計意図: 史料・提案・合意を区別し、表現と意味を分離。未決定事項は明示する。

検証: GitHub上の差分・ファイル一覧確認を予定。実装・CIがないためformat/lint/typecheck/test/buildは未実行。史料と正規表現・EBNFの実装検証も未実施。CIを機能実装より先に整備する。

次回: README、TODO、docs/research-and-background.md、specification/language-spec.md、ADR候補を読む。git status / git log -5 --oneline で状態確認後、Grimoireの利用条件、実装言語、ライセンス、CIを先に検討。公開リポジトリに個人情報・秘密・非公開知識を含めない。ロールバックはPRを閉じるかマージ後にrevert。

## 開発方針の追加（2026-12-05、前コミットの実測 12時44分48秒 JST、今回の正確な時刻はコミット記録を参照）
AGENTS.md・CLAUDE.md・CONTRIBUTING.md・docs/roadmap.mdを追加し、READMEとTODOを更新。VaultのGlobal Development Rules、Knowledge-Capture-Workflow、Engineering-Review-Principles、repo-bootstrapを参照。公開向けに必要なルールを明文化した。公式bootstrapのインストーラー、hook/skillの実行は未検証のため未導入。実装言語未確定につきCI/ビルドは未整備。今回のPRは文書のみ。次はPhase 0、公式bootstrapとCIを整える。
