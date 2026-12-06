# TinyGo 版を既定の WASM として公開

2026-12-06 18:08–18:10 JST に検査・公開・実測を行った。前段のビルドと両版比較を再実行し、標準 Go の比較先を先に公開した。標準 Go 相当の転送量と HTTP 200 を確認してから本命を切り替えた。

| 版・成果物 | カスタムドメイン | Worker と新バージョン |
|---|---|---|
| 標準 Go・`dist-go/` | [rista-wasm-go.enludus.com](https://rista-wasm-go.enludus.com/) | [ai-rista-wasm-go](https://ai-rista-wasm-go.nakinakipal.workers.dev/) / `52996aa3-a4c3-44b9-8934-f5fa13e7dfff` |
| TinyGo・`dist/` | [rista-wasm.enludus.com](https://rista-wasm.enludus.com/) | [ai-rista-wasm](https://ai-rista-wasm.nakinakipal.workers.dev/) / `a3106d5b-c6e8-45fe-9f03-ce0888891003` |

両回の `cloudflare_deploy` で name と subdomain を同じ文字列に指定した。旧比較用の `ai-rista-wasm-tiny` は維持した。CLI 設定の Worker 名を `ai-rista-wasm` に合わせた。

## 公開計測

切り替え後、workshop の `measure_url` を日本の作業サーバー（家庭回線）から実行し、各カスタムドメインの HTML と `/rista.wasm` を各5組（各組2回）測った。毎回新規接続で、CDN キャッシュは消去していない。標準 Go の公開直後の事前確認は集計から除外した。全40応答が HTTP 200、Brotli。HTML は `text/html`、WASM は `application/wasm`。

| 版・対象 | 転送量（表示 KB、中央値と範囲） | TTFB 1回目（ms、中央値と範囲） | TTFB 2回目（ms、中央値と範囲） | CDN 1回目／2回目 |
|---|---:|---:|---:|---|
| TinyGo HTML | 0.4（0.4–0.4） | 84（66–251） | 49（42–58） | HIT 4・MISS 1／HIT 5 |
| 標準 Go HTML | 0.4（0.4–0.4） | 54（46–65） | 60（45–69） | HIT 5／HIT 5 |
| TinyGo WASM | 124.2（124.1–124.3） | 76（67–370） | 59（54–96） | HIT 4・MISS 1／HIT 5 |
| 標準 Go WASM | 838.5（838.2–838.7） | 173（99–185） | 110（93–160） | HIT 5／HIT 5 |

TinyGo の WASM は転送量が約85%少なかった。TinyGo WASM の MISS は TTFB 370 ms。キャッシュ条件の揃った冷間比較に必要なサンプルは取得していない。

`measure_url` は HTML からモジュール経由で取得する WASM を検出しなかったため、WASM を直接計測した。ツールは HTML 本文を返さず、作業シェルの DNS 解決および閲覧ツールでの公開 HTML 取得も失敗した。公開先の版は公開した成果物と転送量で照合し、公開ページ内の版名・リンクの直接確認は残った。成果物の HTML では本命の「TinyGo 版」から比較用へ、比較用の「標準 Go 版」から本命へ向かうリンクを確認した。公開本文の展開後サイズ、正確な転送バイト数とヘッダーの計上有無、ブラウザでの実行ボタン・出力・診断・起動時間は未確認。

## 検査と引き継ぎ

- workshop の `sh tools/check.sh` が成功。Go の整形・vet・テスト・ビルド、シェルと JavaScript の構文、両 WASM の出力・診断の一致、版別ランタイム・HTML を確認した。ローカルの展開後 WASM は TinyGo 360,786 bytes、標準 Go 3,096,207 bytes。Node.js の起動は 39.1／76.5 ms、初回評価は 4.83／2.29 ms、1,000回の評価平均は 0.0452／0.0484 ms（TinyGo／標準 Go）。各版1プロセスの参考値。
- CI ワークフローは未整備。Go・TinyGo・Node.js を用意して `sh tools/check.sh` を必須化し、C コンパイラのあるホストで `go test -race ./...` を追加する。race と生成 C++ の実コンパイルは今回未実施。作業環境に `cf` がないため、CLI の配信手順は公式文書との照合まで行った。
- Private Vault は計画時の参照済みという引き継ぎを使用した。今回の作業ではディレクトリ外のため参照・更新とも未実施。
- 次に README のブラウザ計測手順を使い、両カスタムドメインで版名・相互リンク、既定入力の出力、末尾にセミコロンを足した場合の診断、起動時間を確認する。

## ロールバック

Cloudflare ダッシュボードで `ai-rista-wasm` の Deployments を開き、今回のバージョンの直前に稼働していた標準 Go 版を選んで Rollback し、本命ドメインの HTML と WASM を確認する。直前のバージョン ID は配信ツールの出力に含まれていない。履歴から戻せない場合は、切り替え前の `70b18d8` で `sh scripts/build-wasm.sh go` を実行して得た `dist/` を、本命の name と subdomain で再配信する。比較用 Worker を戻す場合は、その Worker に過去の稼働バージョンがあるときに同じ手順を使う。[Cloudflare のロールバック手順](https://developers.cloudflare.com/workers/versions-and-deployments/rollbacks/)
