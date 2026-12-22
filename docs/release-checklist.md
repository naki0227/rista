# リリースの点検表

オーナーの答え D0019-2 = C（2026-12-22、[ADR 0019](adr/0019-release-and-compatibility.md) 問い 2）に沿った手順。リリースはまだ一度も行っていない。この表は準備で、下のコマンドのうち「オーナーの操作」は誰も実行していない。

**オーナー（または任された人）だけが行うこと**: タグを打つ、GitHub Releases に出す、公開ドメインに配信する。

## 出す前に決まっていること・いないこと

- 決まっている: タグ `v0.y.z` を打ち、GitHub Releases に TinyGo 版のページ一式と SHA-256 を置く。公開ドメインはタグのコミットから配信する。標準 Go 版は比較用のページとして残し、配布物には入れない。公開用のビルドは `+dirty` なら失敗させる。
- 決まっている（2026-12-22）: 最初の版は `v0.1.0` で、準備ができしだい出す。互換性の範囲は ADR 0019 決定 1 のとおり。セキュリティの報告は SECURITY.md のメールで受ける。
- **未回答**（最初のリリースの前に答えが要る、または関わる）: CHANGELOG の言語（D0019-7）、碑文データベースへの報告（D0019-8）。
- **確かめる**: 配布物に `LICENSE`・`LICENSE-docs` と、同梱する `wasm_exec.js`（TinyGo・Go のもの）のライセンス文を入れるか。今の `dist/` には入っていない。

## 1. 出すコミットを確かめる

- [ ] 出すコミットが `main` にあり、そのコミットの CI のジョブがすべて success（skip・cancel は成功と数えない）。
- [ ] 手元で [building.md](building.md) の手順を、書いてある版のツールで最初から実行し、同じ結果になる（`sh tools/check.sh`、`sh scripts/check-cpp.sh`、ブラウザの確認は `RISTA_REQUIRE_BROWSER=1`）。
- [ ] CHANGELOG の「Unreleased」を版の節にして日付を入れ、前の版からの WASM の大きさの差を書く。最初のリリースでは `CHANGELOG.md` を作る（ADR 0019 決定 3）。
- [ ] README・SECURITY.md・building.md の「まだリリースが無い」「版」の記述を直す。
- [ ] ここまでの変更を `main` に入れ、CI がもう一度すべて success になる。以下はそのコミットで行う。

## 2. タグを打つ（オーナーの操作）

- [ ] 注釈つきのタグ `v0.y.z` を、上で確かめたコミットに打って push する。

## 3. タグのコミットから公開用にビルドする

**新しく clone した作業ツリーで行う。** `--release` だけでは足りない: git が報告しないもの（`.gitignore`・`.git/info/exclude` で無視したファイル、`assume-unchanged`・`skip-worktree` の印を付けたファイル）は見つけられず、ビルドに混ざりうる。`version` には決めた版を入れる。全体を `( )` と `set -eu` で囲んであるので、どれかが失敗すればそこで止まる。

```sh
(
set -eu
version=v0.y.z
[ "$(git describe --exact-match --tags HEAD)" = "$version" ]      # HEAD がタグのコミットか
sh scripts/build-wasm.sh --release          # dist/（TinyGo 版）。+dirty・unknown なら終了コード 1
out=$(mktemp -d)
tar --sort=name --mtime="@$(git log -1 --format=%ct)" --owner=0 --group=0 --numeric-owner --mode=u=rwX,go=rX \
    -cf "$out/rista-web-$version.tar" -C dist .      # GNU tar
gzip -n "$out/rista-web-$version.tar"
(cd "$out" && sha256sum "rista-web-$version.tar.gz" > SHA256SUMS && sha256sum -c SHA256SUMS)
go build -o "$out/rista" ./cmd/rista
"$out/rista" version      # rista v0.y.z と出ること
echo "できたもの: $out"
)
```

- [ ] `--release` は、コミットしていない変更（追跡していないファイルを含む）があるか、リビジョンが分からなければ、何も書かずに失敗する。ビルドの間にファイルかコミットが変わったときも失敗する（このときは途中の出力が残るので使わない）。通れば `dist/` は空から作り直されている。タグの有無は見ないので、上の `git describe` の行で確かめる。
- [ ] `dist/index.html` の `<code id="revision">` が、タグのコミットの先頭 12 桁と同じ。
- [ ] 別の場所でもう一度作り、`SHA256SUMS` が同じになる。
- [ ] `rista version` が `rista v0.y.z` と出る（手元の一時的なタグでは確かめた。公開したタグと `go install …@版` はまだ）。

## 4. 公開する（オーナーの操作）

- [ ] GitHub Releases をタグから作り、`rista-web-v0.y.z.tar.gz` と `SHA256SUMS` を添える。本文に CHANGELOG の節と、対応する環境（building.md）を書く。CLI のバイナリは付けない（`go install github.com/naki0227/rista/cmd/rista@v0.y.z`）。
- [ ] TinyGo 版の公開ドメインに、上の `dist/` をそのまま配信する。
- [ ] 標準 Go 版の比較用ページは `sh scripts/build-wasm.sh --release go` の `dist-go/` を配信する。

## 5. 公開した後

- [ ] 公開した `rista-web-v0.y.z.tar.gz` を落とし直し、`sha256sum -c SHA256SUMS` が通る。
- [ ] 2つのページに出ているコミットがタグのコミットと同じで、例が1つ動く。
- [ ] `go install github.com/naki0227/rista/cmd/rista@v0.y.z` が通る。
- [ ] 配信したもののコミットと SHA-256 を作業報告に残す。
