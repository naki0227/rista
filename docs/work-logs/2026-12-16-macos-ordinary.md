# 作業報告: Apple clang のジョブを普通のジョブにし、標準 Go 版の GC の検査を決める（2026-12-16）

- 日時: 2026-12-16T04:36Z（作業環境の `date -u`）
- 目的: オーナーの 2026-12-16 の答えを反映する。(1)「普通のジョブに書いてもらっていい」: `cpp-macos`（Apple clang）を普通のジョブにする。(2) 標準 Go 版の WASM で、10^6 個のノードを作り終えた後に GC が走ることを検査で求めるか:「どっちでもいいよ、推奨で」。

## 変えたこと

- `.github/workflows/ci.yml` の `cpp-macos`: `continue-on-error: true` と `if: github.event_name != 'pull_request'` を外し、名前を「Generated C++ with Apple clang」にした（「(experimental)」を外した）。時間の上限（ジョブ 60 分、`go test -timeout 50m`）は PR #84 のまま。
- ADR 0023 の見直しの条件に追記、`docs/owner-decisions.md` に答えの 2 行、D0023-6 に答え済みの印、TODO.md・CONTRIBUTING.md の記述を更新。

## 標準 Go 版の GC の検査: 求めない（開発側の推奨）

- 検査（`scripts/check-wasm-nodes.mjs`）の目的は、TinyGo の保守的な GC が、10^6 個のオブジェクトが生きている間にも回収できて止まらないことを確かめること。これまで遅くなる形が見つかったのは TinyGo の GC だけ（ADR 0014）。
- 標準 Go 版で同じことを求めるには、(a) GC の回数を数える `runtime.ReadMemStats` を WASM に戻す（約 14 KB 増える。PR #79 のレビューで外した）と、(b) GOGC=100 の標準 Go の GC を起こすために 122 MB を超えるごみを作る（今の形のごみは上限の内で足りない）が要る。検査が重く遅くなるのに、確かめられるのは Go の実績ある GC の動きで、Rista の不具合を見つける見込みが小さい。
- 標準 Go 版でも、10^6 個の構造を作って正しい出力を出すことは今も検査している（回数を数えないだけ）。
- 欠点: 標準 Go 版で「作り終えた後に回収が走ったか」は確かめない。見直す条件: 標準 Go 版で、10^6 個の規模のプログラムが遅い・止まるという報告が出たとき。

## 影響

- PR ごとに macOS のジョブ（約 35 分）が増え、Apple clang で生成 C++ が通らない変更は PR の段階で失敗する。
- コードと WASM は変わらない。

## 確認

- このPRの CI で `cpp-macos` が pull_request として動き、通ることを確かめる（結果は PR に書く）。
- Vault: この環境では使えないので、参照も更新もしていない。

## 次回の最初のコマンド

`gh api "repos/naki0227/rista/commits/$(git rev-parse origin/main)/check-runs" --jq '.check_runs[]|.name+" "+.conclusion'`
