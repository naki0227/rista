# 標準 Go 版と TinyGo 版の公開比較

2026-12-06 17:43–17:45 JST に公開 URL を計測した。標準 Go 版は既存の [公開ページ](https://rista-wasm.enludus.com/) を使用した。TinyGo 版は `dist-tinygo/` を Cloudflare Static Assets の別 Worker `ai-rista-wasm-tiny`（初回デプロイ ID `31fa12bd-f38a-4c9a-a089-cd7002f821c4`）に公開した。[TinyGo 公開ページ](https://rista-wasm-tiny.enludus.com/) と [workers.dev](https://ai-rista-wasm-tiny.nakinakipal.workers.dev/) を使える。

ビルド時に TinyGo の HTML に版名と標準 Go 版へのリンクを追加する。共通テンプレートを使うため、フォームと実行処理は一箇所で保守できる。引数なしのビルドは従来どおり共通 HTML をコピーする。標準 Go の公開先への再デプロイは行っていない。

## 公開 URL での計測

workshop の `measure_url` を日本の作業サーバー（家庭回線）から使用した。両ページの HTML は HTTP 200。計測ツールのページ巡回ではモジュール内の WASM リクエストを検出できなかったため、両版で同じパス `/rista.wasm` を直接指定した。各版で5組（1組2回）を測定し、全リクエストが HTTP 200、`application/wasm`、Brotli だった。標準 Go 版の事前測定1組は集計から外した。

| WASM の項目 | 標準 Go | TinyGo |
|---|---:|---:|
| 展開後の本文（bytes） | 未取得 | 未取得 |
| Brotli 転送量（ツール表示 KB、中央値と範囲） | 838.4（838.2–838.5） | 124.2（124.1–124.2） |
| 1回目の TTFB（ms、中央値と範囲） | 90（85–110） | 61（57–387） |
| 2回目の TTFB（ms、中央値と範囲） | 100（97–105） | 84（59–99） |
| CDN キャッシュ（各組の1回目／2回目） | HIT 5／HIT 5 | HIT 4・MISS 1／HIT 5 |
| ブラウザで WASM 取得開始から評価可能まで（ms） | 未計測 | 未計測 |

ツールの転送量表示では TinyGo 版が約85%小さかった。ツールは丸めた KB のみを返すため、正確なバイト数と HTTP ヘッダーの計上有無（圧縮済み本文のみか、ヘッダー込みか）は確認できない。展開後の公開 WASM を読み取る機能もないため、ローカルのサイズは集計に含めていない。

すべて新規接続で、2回目もブラウザのキャッシュを使った再読み込みではない。表の HIT／MISS はツールが返した Cloudflare の応答キャッシュ状態で、エッジキャッシュの消去はしていない。TinyGo の最初の WASM リクエストは MISS で TTFB 387 ms。独立した CDN 冷間サンプルを各5回集めることはできなかった。アプリの WASM 取得は `cache: "no-store"` で、ブラウザの HTTP キャッシュへの読み書きを避ける。

## 動作確認と引き継ぎ

- workshop で `sh scripts/build-wasm.sh` と `sh scripts/build-wasm.sh tinygo` が成功した。TinyGo の成果物を配信し、workers.dev の HTML も HTTP 200 を確認した。ローカルで `sh -n scripts/build-wasm.sh`、フロントエンドモジュールの `node --check`、`git diff --check` を確認した。両版の配信用 HTML も確認し、標準 Go 版は共通テンプレートと一致した。
- Node.js 22.23.5 の `node scripts/check-wasm.mjs` と `node scripts/check-wasm.mjs tinygo` で既存ケースがすべて成功した。両版で `print(7 - 3)` は `4`、`print(7 - 3);` は `expected exactly one print(<integer> - <integer>)`。DOM を模した Node.js の検査でもボタンの有効化、出力、診断表示を確認した。
- ブラウザを実行できる環境がなく、`measure_url` は HTTP 専用のため、公開ページでのボタン操作と実行可能になるまでの時間は未確認。次は両公開ページを同一ブラウザで開き、README の手順でボタン・出力・診断と「実行可能まで」、展開後のサイズを確認する。厳密な転送量が必要な場合は同じリクエストの Resource Timing から `encodedBodySize` と `transferSize` を個別に記録する。
- Runner は `git diff --check`、`git diff`、`git log --oneline origin/main..HEAD` から確認を再開できる。この段の差分は TinyGo の表示と公開記録。CI ワークフローは未整備で、Private Vault は作業ディレクトリ外のため参照・更新していない。
- ロールバック時はこの段の差分を含むコミットを revert する。配信済みの TinyGo ページから表示変更だけを戻すには、revert 後の `dist-tinygo/` を同じ Worker に再配信する。公開開始自体を戻す場合は、権限者が TinyGo のカスタムドメインと Worker の公開を解除する。
