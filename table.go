package main

import (
	"strings"

	"github.com/ngs/gocui"
)

// The smallest window everything fits in, in both languages
// (TestEverythingFits plays games to prove it).
const (
	minCols = 80
	minRows = 24
)

// arrangement is where the parts of the table go in the window. Upstream has
// fixed heights for a window of about 120x35; this one gives the cards their
// room first and spends what is left on blank lines and the framed header.
type arrangement struct {
	top      int  // row of the line under the header
	bottom   int  // row of the line above the status
	leftW    int  // column of the line between left and right, plus one
	boxed    bool // the header has its frame
	moves    int  // lines for the CPU's last move
	cpuPad   int  // blank lines above and below the CPU's hand
	fieldPad int
	handPad  int
	slots    []fieldSlot
	fieldH   int // rows of cards on the table

	sidePad int // blank lines in the panels on the right
	cpuCap  []string
	deck    []string
	myCap   []string
}

// fieldSlot is the place of a card in the table's view, without the padding.
type fieldSlot struct {
	card     Card
	row, col int
	w        int
}

func fieldSlots(cards []Card, width int) []fieldSlot {
	var slots []fieldSlot
	row, col := 0, 1
	for _, c := range cards {
		w := cellWidth(cardLabel(c))
		if col > 1 && col+w > width {
			row++
			col = 1
		}
		slots = append(slots, fieldSlot{c, row, col, w})
		col += w + 1
	}
	return slots
}

const handSize = 8

func (u *UI) arrange(maxX, maxY int) arrangement {
	a := arrangement{leftW: maxX * 60 / 100, bottom: maxY - 2, top: 1, fieldH: 2}
	if maxX < 100 {
		a.leftW = maxX * 55 / 100
	}
	a.slots = fieldSlots(u.game.Field, a.leftW-1)
	if n := len(a.slots); n > 0 {
		a.fieldH = max(a.fieldH, a.slots[n-1].row+1)
	}

	// left: header, line, CPU, line, table, line, hand, line, status
	spare := maxY - (1 + 1 + 1 + 1 + a.fieldH + 1 + handSize + 1 + 1)
	grant := func(rows int) bool {
		if spare < rows {
			return false
		}
		spare -= rows
		return true
	}
	for a.moves < 2 && grant(1) {
		a.moves++
	}
	if grant(1) {
		a.handPad = 1
	}
	if grant(2) {
		a.fieldPad = 1
	}
	if grant(2) {
		a.cpuPad = 1
	}
	if maxY >= 28 && grant(4) {
		a.boxed = true
		a.top = 5
	}

	// right: the CPU's cards, line, draw pile, line, the player's cards
	width := maxX - a.leftW
	rows := a.bottom - a.top - 1 - 2
	for level := range 6 {
		a.sidePad = 0
		if level == 0 {
			a.sidePad = 1
		}
		u.sideLevel = max(u.sideLevel, level)
		a.cpuCap = capturedLines(u.game.CPUCaptured, width, level)
		if level == 5 {
			a.cpuCap = capturedCounts(u.game.CPUCaptured, width)
		}
		a.deck = u.deckLines(width)
		a.myCap = append(capturedLines(u.game.PlayerCaptured, width, level), u.reachLines(width, level)...)
		if len(a.cpuCap)+len(a.deck)+len(a.myCap)+5*a.sidePad <= rows {
			break
		}
	}
	return a
}

func dim(lines []string) []string {
	for i, l := range lines {
		lines[i] = ansiDim + l + ansiReset
	}
	return lines
}

func (u *UI) deckLines(width int) []string {
	lines := []string{trf(" 残り%d枚", len(u.game.Deck))}
	if u.phase == PhasePlayerSelectFieldDraw {
		lines = append(lines, wrapWords(trf(" 引いた札: %s", u.drawnCard.Display()), width, "   ")...)
	}
	return lines
}

// capturedLines lists captured cards. From level 2 on the Chaff is only
// counted, to save room.
func capturedLines(cards []Card, width, level int) []string {
	if len(cards) == 0 {
		return []string{tr(" (なし)")}
	}
	var lines []string
	if yakus := CheckYaku(cards); len(yakus) > 0 {
		var tags []string
		for _, y := range yakus {
			tags = append(tags, trf("[%s %d文]", yakuShort(y.Name), y.Points))
		}
		for _, l := range wrapTokens(" ", tags, " ", width) {
			lines = append(lines, ansiYellow+l+ansiReset)
		}
	}
	sep, space := " / ", ""
	if inEnglish() {
		sep, space = ", ", " "
	}
	for _, gr := range capturedGroups {
		filtered := filterByType(cards, gr.typ)
		if len(filtered) == 0 {
			continue
		}
		head := " " + tr(gr.label) + space + "(" + itoa(len(filtered)) + ")"
		if gr.typ == Kasu && level >= 2 {
			lines = append(lines, head)
			continue
		}
		lines = append(lines, wrapTokens(head+": ", capturedTokens(filtered), sep, width)...)
	}
	return lines
}

// capturedCounts only says how many cards of each kind there are.
func capturedCounts(cards []Card, width int) []string {
	var counts []string
	for _, gr := range capturedGroups {
		if n := len(filterByType(cards, gr.typ)); n > 0 {
			counts = append(counts, trf("%s %d", tr(gr.label), n))
		}
	}
	return wrapTokens(" ", counts, ", ", width)
}

// reachLines lists the hands the player is one card away from. From level 3 on
// without their meanings, at level 4 without the missing cards.
func (u *UI) reachLines(width, level int) []string {
	if u.phase == PhaseRoundEnd || u.phase == PhaseGameEnd {
		return nil
	}
	reaches := CheckReach(u.game.PlayerCaptured, u.game.CPUCaptured)
	if len(reaches) == 0 {
		return nil
	}
	var lines, names []string
	if level == 0 {
		lines = append(lines, "")
	}
	lines = append(lines, " "+tr("── リーチ ──"))
	for _, r := range reaches {
		name := yakuTitle(r.Name)
		if level >= 3 {
			name = yakuShort(r.Name)
		}
		names = append(names, name)
		if level >= 4 {
			continue
		}
		if len(r.Missing) == 0 {
			lines = append(lines, wrapWords(trf(" %s: あと1枚", name), width, "   ")...)
			continue
		}
		var missing []string
		for _, c := range r.Missing {
			missing = append(missing, c.DisplayFull())
		}
		lines = append(lines, wrapTokens(" "+name+": ", missing, " / ", width)...)
	}
	if level >= 4 {
		lines = append(lines, wrapTokens(" ", names, " / ", width)...)
	}
	return dim(lines)
}

// writePanel fills one of the panels on the right.
func writePanel(v *gocui.View, lines []string, pad int) {
	v.Clear()
	_, _ = v.Write([]byte(strings.Repeat("\n", pad) + strings.Join(lines, "\n") + "\n"))
}
