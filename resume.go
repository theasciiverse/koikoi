package main

// Upstream saves the cards and whose turn it is, but not what the player was
// being asked. Left in the middle of a turn, at the end of a round or before
// the first deal, a game came back with a card missing, a round that could be
// won twice, or no cards and no way on. These fields say where it stood.

func (u *UI) savePhase(sd *SaveData) {
	g := u.game
	sd.Lang = lang
	sd.PlayerPrev, sd.CPUPrev = g.PlayerPrevYaku, g.CPUPrevYaku
	sd.Phase = u.phase.String()
	switch u.phase {
	case PhasePlayerSelectField:
		// the card is still in the hand: choose it again
		sd.Phase = PhasePlayerSelectHand.String()
	case PhasePlayerSelectFieldDraw:
		sd.DrawnID = u.drawnCard.ID
	case PhaseCPUKoiKoi:
		sd.CPUNewYaku = u.cpuKoiKoiYaku
	case PhaseRoundEnd:
		sd.RoundResult = u.roundResult
	}
}

// restorePhase follows setInitialPhase, which is all an older save has.
func (u *UI) restorePhase(sd *SaveData) {
	g := u.game
	g.PlayerPrevYaku, g.CPUPrevYaku = sd.PlayerPrev, sd.CPUPrev
	dealt := len(sd.DeckIDs) > 0
	switch {
	case sd.Phase == PhaseRoundEnd.String():
		u.phase = PhaseRoundEnd
		u.roundResult = sd.RoundResult
	case !dealt:
		// left before the first deal
		u.newGame(g.MaxRounds)
	case sd.Phase == PhasePlayerSelectFieldDraw.String():
		if sd.DrawnID < 0 || sd.DrawnID >= len(AllCards) {
			return
		}
		u.drawnCard = AllCards[sd.DrawnID]
		u.matchingCards = g.MatchingFieldCards(u.drawnCard)
		u.fieldCursor = 0
		if len(u.matchingCards) == 2 {
			u.phase = PhasePlayerSelectFieldDraw
		}
	case sd.Phase == PhaseKoiKoi.String():
		if u.newYaku = g.CheckNewYaku(true); len(u.newYaku) > 0 {
			u.koikoiCursor = 0
			u.phase = PhaseKoiKoi
		}
	case sd.Phase == PhaseCPUKoiKoi.String():
		u.cpuKoiKoiYaku = sd.CPUNewYaku
		u.phase = PhaseCPUKoiKoi
	}
}
