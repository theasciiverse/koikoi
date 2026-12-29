package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// The table shows what the CPU just did, in every window size, and still does
// after the game was saved and loaded.
func TestCPUMoveIsShown(t *testing.T) {
	for _, l := range []string{langEN, langJA} {
		for _, size := range [][2]int{{minCols, minRows}, {100, 30}} {
			speak(t, l)
			noThreads(t)
			u, g := newTestUIWithGUI(t)
			setGUISize(g, size[0], size[1])
			u.newGame(3)
			u.game.StartRound()
			u.phase = PhaseCPUTurn
			hand := cardIDsFromSlice(u.game.CPUHand)
			if err := u.executeCPUTurn(g); err != nil {
				t.Fatal(err)
			}
			moves := u.game.CPUMoves
			if len(moves) != 2 || moves[0].Drawn || !moves[1].Drawn {
				t.Fatalf("moves: %+v", moves)
			}
			played := false
			for _, id := range hand {
				played = played || id == moves[0].Card
			}
			if !played {
				t.Fatalf("card %d was not in the hand %v", moves[0].Card, hand)
			}
			u.phase = PhasePlayerSelectHand
			checkScreen(t, u, g)
			v, _ := g.View("cpu")
			for _, m := range moves {
				if !strings.Contains(v.Buffer(), m.line()) {
					t.Fatalf("%q is not on the table:\n%s", m.line(), v.Buffer())
				}
			}

			path := filepath.Join(t.TempDir(), "game.json")
			sd := GameToSaveData(u.game, u.difficulty, nil)
			if err := SaveGame(path, &sd); err != nil {
				t.Fatal(err)
			}
			back, err := LoadGame(path)
			if err != nil {
				t.Fatal(err)
			}
			if got := SaveDataToGame(&back).CPUMoves; len(got) != 2 || got[0].line() != moves[0].line() {
				t.Fatalf("after loading: %+v", got)
			}
			u.game.StartRound()
			if len(u.game.CPUMoves) != 0 {
				t.Fatal("the last round's move stays")
			}
		}
	}
}
