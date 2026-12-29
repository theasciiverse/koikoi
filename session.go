package main

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/ngs/gocui"
)

// The session log: with LOG_LEVEL set (debug, info, warn, error) the game
// goes to stderr, for example
//
//	LOG_LEVEL=info koikoi 2>koikoi.log
var session = openLog()

func openLog() *slog.Logger {
	var level slog.Level
	name := os.Getenv("LOG_LEVEL")
	if name == "" || level.UnmarshalText([]byte(strings.ToUpper(name))) != nil {
		return slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
}

var phaseNames = [...]string{"deal", "hand", "field", "draw-result", "field-draw",
	"koikoi", "cpu-koikoi", "cpu", "round-end", "game-end"}

func (p Phase) String() string {
	if p < 0 || int(p) >= len(phaseNames) {
		return "?"
	}
	return phaseNames[p]
}

// logState writes where the game stands: a change of phase at the info level,
// everything else after each event at the debug level.
func (u *UI) logState(w, h int) {
	g := u.game
	at := []any{"phase", u.phase, "round", g.Round, "of", g.MaxRounds,
		"you", g.PlayerScore, "cpu", g.CPUScore}
	if !u.phaseLogged || u.phase != u.lastPhase {
		u.phaseLogged, u.lastPhase = true, u.phase
		session.Info("phase", at...)
	}
	session.Debug("state", append(at, "cols", w, "rows", h, "cursor", u.cursor,
		"hand", len(g.PlayerHand), "cpuhand", len(g.CPUHand), "field", len(g.Field),
		"deck", len(g.Deck), "taken", len(g.PlayerCaptured), "cputaken", len(g.CPUCaptured),
		"help", u.showHelp, "log", u.showLog, "options", u.showOptions, "quit", u.showQuitConf)...)
}

// logged writes a key or click to the session log before it is handled.
func logged(key any, handler func(*gocui.Gui, *gocui.View) error) func(*gocui.Gui, *gocui.View) error {
	name := fmt.Sprint(key)
	switch k := key.(type) {
	case rune:
		name = string(k)
	case gocui.Key:
		if n, ok := keyNames[k]; ok {
			name = n
		}
	}
	return func(g *gocui.Gui, v *gocui.View) error {
		at := []any{"key", name}
		if v != nil && strings.HasPrefix(name, "click") {
			x, y := v.Cursor()
			at = append(at, "x", x, "y", y)
		}
		session.Debug("input", at...)
		return handler(g, v)
	}
}

var keyNames = map[gocui.Key]string{gocui.KeyCtrlC: "ctrl+c", gocui.KeyArrowUp: "up",
	gocui.KeyArrowDown: "down", gocui.KeyArrowLeft: "left", gocui.KeyArrowRight: "right",
	gocui.KeyEnter: "enter", gocui.KeySpace: "space", gocui.KeyEsc: "esc"}
