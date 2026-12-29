# Changes from upstream

This is the Asciiverse packaging of [go-koikoi](https://github.com/ngs/go-koikoi)
by Atsushi Nagase, hanafuda Koi-Koi against the computer in Go (MIT, `LICENSE`).
Upstream is the `upstream` remote; this build is `master` at 2cfcbc0 (August 11,
2026), newer than its v0.0.7. The `asciiverse` branch carries the changes below.
The cards, the scoring and the computer player are upstream's.

## English

**The English is ours, not the author's.** Upstream is in Japanese only.

- `lang_en.go` (new) holds every English text beside its Japanese; `lang.go` (new)
  looks them up. The Japanese stays where upstream has it, so merges stay easy.
- English is the default. The Options window switches to Japanese and back at
  once, `--lang en|ja` does it from the command line, and the choice is remembered.
- The winning hands keep their Japanese names, with the English meaning beside
  them. Cards show month, plant and kind, as in `[Mar Cherry:B]`. Upstream calls
  every ribbon but the red ones just a ribbon; the English says which are blue.
- The history is kept as text, so it starts afresh when the language changes.
- `docs/rules.en.md` (new): the rules in English. The help has pages for the game,
  the winning hands, all the cards, and the keys (`help.go`, new).
- `english_test.go` (new) plays games in both languages and fails on a Japanese
  letter on an English screen, a missing translation, or a text that is cut off.

## Code

- **Window size** (`table.go`, new; `layout` in `ui.go`): everything fits in 80x24.
  Upstream cut off cards on the table beyond the first row, cards in the hand
  below 26 rows, its help at 30 rows, and long lists of captured cards. The cards
  on the table now use as many rows as they need. A smaller window says so.
- **Leaving and coming back** (`resume.go`, new; `save.go`): the saved game knows
  what the player was being asked. Before, a game left while choosing a card for
  the drawn one lost that card, one left at the end of a round could be won twice,
  and one left before the first deal came back without cards and no way on. A
  finished game is no longer saved.
- **Mouse** (`ui.go`): the buttons of the Koi-Koi window and of the two yes/no
  windows were one row above the place that took the click, and a click on the
  left arrow of an option could count as the right one. Clicks beside a window no
  longer reach the dialog under it.
- **One card away** (`yaku.go`): Sanko and Ame-Shiko are no longer listed when the
  computer has the cards they need.
- **The computer's last move** (`cpumove.go`, new): two lines under its hand say which
  card it played, which it drew, and what each took. Upstream tells it only in the
  history. The saved game keeps them.
- Space does what Enter does, as upstream's README says.
- The last line of the opening draw was outside its window.
- **State folder** (`statedir.go`, new): settings and the saved game are in
  `$XDG_STATE_HOME/koikoi` (default `~/.local/state/koikoi`; Windows
  `%LOCALAPPDATA%\koikoi`) instead of `~/.koikoi`.
- **Session log** (`session.go`, new): `LOG_LEVEL=info koikoi 2>koikoi.log` has the
  moves and phases; `debug` adds keys, clicks and the state after each.

The game makes no sound, opens no connections and looks for no updates.

## Packaging

- Upstream's workflows and GoReleaser setup are removed on this branch. Its browser
  version (`web/`) is left as it is and not in the archives.
- `.github/workflows/asciiverse-release.yml`, `asciiverse/build.sh` (new): av
  archives for Linux (static), macOS and Windows, on x86-64 and ARM64, plus
  SHA256SUMS, on a `*-av.*` tag.
- `.github/workflows/asciiverse-smoke.yml`, `asciiverse/smoke-local.py`,
  `asciiverse/play-check.py`, `asciiverse/table.py` (new): hub's smoke test
  against this repo's own release, then a whole game by script.
- `asciiverse/record-preview.py` (new): the catalog preview.
- `asciiverse/koikoi.toml`, `.md`, `.cast` (new): the catalog manifest, store page
  and preview.
- `README.md` and `CLAUDE.md` are ours; upstream's notes on the code are in the
  latter. `PATCHES.md`, `UPSTREAM.md` (new): notes.
