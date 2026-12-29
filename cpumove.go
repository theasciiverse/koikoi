package main

// The computer's last move, shown under its hand (Asciiverse): upstream tells
// it only in the history.

// cpuMove is a card the CPU played or drew, and what it took with it.
type cpuMove struct {
	Card  int   `json:"card"`
	Took  []int `json:"took,omitempty"`
	Drawn bool  `json:"drawn,omitempty"`
}

// noteCPUMove remembers a card and what PlayCard or PlayDrawnCard returned.
func (g *Game) noteCPUMove(card Card, captured []Card, drawn bool) {
	m := cpuMove{Card: card.ID, Drawn: drawn}
	if len(captured) > 1 {
		m.Took = cardIDsFromSlice(captured[1:])
	}
	g.CPUMoves = append(g.CPUMoves, m)
}

// line is the move in few enough letters for the smallest window.
func (m cpuMove) line() string {
	if m.Card < 0 || m.Card >= len(AllCards) {
		return ""
	}
	card := cardLabel(AllCards[m.Card])
	took := cardsFromIDs(m.Took)
	what := ""
	switch {
	case len(took) > 1:
		what = trf("%d枚", len(took))
	case len(took) == 1:
		what = tr(typeNames[took[0].Type])
	}
	switch {
	case m.Drawn && what == "":
		return trf(" めくり: %s → 場へ", card)
	case m.Drawn:
		return trf(" めくり: %s → %sを獲得", card, what)
	case what == "":
		return trf(" 出し札: %s → 場へ", card)
	default:
		return trf(" 出し札: %s → %sを獲得", card, what)
	}
}

var typeNames = map[CardType]string{Hikari: "光札", Tane: "種札", Tanzaku: "短冊札", Kasu: "カス札"}
