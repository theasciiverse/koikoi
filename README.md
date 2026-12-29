# Koi-Koi

Flowers in your hand, the moon on the table, and one question: take the points,
or say *koi-koi* and play on for more? This is hanafuda, Japan's flower cards,
against the computer, in your terminal.

This is the Asciiverse edition. The game is Atsushi Nagase's, from
https://github.com/ngs/go-koikoi ; **the English is ours, not the author's**, and
`PATCHES.md` lists what else this edition changes. The original Japanese is still
in it: press `o` and choose the language, or start it with `--lang ja`.

## Play

    av install koikoi
    av play koikoi

It runs on Linux, macOS and Windows, in a window of **80x24 or larger**. It is one
small program: a release archive from this repository works on its own too.

New to the cards? Press `?`: the game, the winning hands and all the cards are on
three pages. The full rules are in [docs/rules.en.md](docs/rules.en.md) (`RULES.md`
in a release archive).

## Controls

| Key | |
|---|---|
| Up / Down | choose a card in your hand |
| Left / Right | choose a card on the table, or a button |
| Enter / Space | play it, press it |
| Mouse | click a card or a button |
| `l` | history: every move so far |
| `o` | options: rounds, level of the computer, language |
| `?` | help |
| `q` | quit; the game is saved |
| Esc | close a window |

## Options

- `--lang en` or `--lang ja`: the language; it is remembered
- `--config DIR`: another folder for the settings and the saved game

Settings and the saved game are in `~/.local/state/koikoi` (in `$XDG_STATE_HOME`
if you set it; on Windows `%LOCALAPPDATA%\koikoi`).

If something goes wrong, `LOG_LEVEL=debug koikoi 2>koikoi.log` keeps a log of the
game.

## Build from source

With [Go](https://go.dev/) 1.25 or newer:

    git clone https://github.com/theasciiverse/koikoi.git
    cd koikoi
    go build -o koikoi .

## License

MIT, see [LICENSE](LICENSE).
