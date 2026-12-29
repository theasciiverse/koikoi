# Koi-Koi (Asciiverse packaging)

Atsushi Nagase's hanafuda Koi-Koi against the computer (Go, gocui on tcell, MIT),
packaged for the Asciiverse catalog (id `koikoi`, kind `game`, genre `card`). Not
our code: keep our changes small and separate, and list every one in PATCHES.md.
Cards, scoring and the computer player stay as upstream made them.

- `upstream` is github.com/ngs/go-koikoi (branch `master`; never push its tags);
  ours is branch `asciiverse`, `origin` github.com/theasciiverse/koikoi.
- Build: `go build -o out/koikoi .`; test: `go vet . && go test .`; all six
  archives: `asciiverse/build.sh dist`.
- The English is ours: `lang_en.go`, keyed by upstream's Japanese. After a merge
  wrap new texts in `tr` or `trf` and run the tests: they name what is missing,
  and what no longer fits 80x24.
- `Yaku.Name`, `Card.Name` and `roundResult` stay Japanese inside; translate where
  they are shown (`yakuTitle`, `DisplayFull`, `trResult`).
- Play it by script: `python3 asciiverse/play-check.py out/koikoi` (its own scratch
  folders, about half a minute). `asciiverse/table.py` reads the cards off the screen.
- Settings and the saved game are in `$XDG_STATE_HOME/koikoi`. Scripted runs set a
  scratch `HOME` and `XDG_STATE_HOME` in the same command.
- Release: tag `v<version>+<date of upstream's last commit>-av.<n>`, push it.
- Preview: `python3 asciiverse/record-preview.py out/koikoi`.
- Catalog drafts: `asciiverse/koikoi.toml` and `.md`, copied to hub. On our page
  they are "the common Japanese rules"; no company's name.

Upstream's notes on the code, unchanged:

## 開発上の注意

- TUI は gocui (tcell ベース) を使用。CJK 全角文字はターミナル上で2カラム幅を占める
- gocui の `SetView` の overlap パラメータ (0) でポップアップの角が T 字にマージされるのを防止
- ポップアップの `FrameRunes` は11文字指定で、T 字結合位置にコーナー文字を割り当て
- 札の表示は `[月:種]` 形式（例: `[松:光]`）
- ゲーム状態は JSON でシリアライズ。札は ID (0-47) で保存

## ブラウザ (WASM) 版

- <https://koikoi.ngs.io> で公開。GitHub Pages + `.github/workflows/pages.yml`（master push で自動デプロイ）
- gocui は js/wasm 対応のため fork [ngs/gocui](https://github.com/ngs/gocui) を使用（upstream PR: awesome-gocui/gocui#138。マージされたら本家に戻す）
- `storage.go` / `storage_js.go`: 永続化の抽象。js ビルドでは localStorage に保存
- `web/`: 静的アセット。`tcell.js` は tcell 同梱の webfiles にパッチ済み。パッチは `web/tcell.js` 単体で完結せず **index.html の `.wide` CSS とセット**。一覧と再適用手順は [web/PATCHES.md](web/PATCHES.md)
- `web/index.html` の `terminalCells()` / `tcellSetSize()` は fork gocui の `gui_js.go` と対になる契約（ウィンドウいっぱいのセル数で起動・リサイズ追従）
- `make wasm` で `dist/` 生成、`make serve-wasm` でローカル確認（ポート使用中は自動で空きポート）
