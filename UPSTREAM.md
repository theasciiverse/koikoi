# For upstream

What could go back to [ngs/go-koikoi](https://github.com/ngs/go-koikoi). Nothing
has been sent; David decides.

1. The game can be left where it cannot be resumed: before the first deal (no
   cards, no way on), while choosing a card for the drawn one (the card is lost
   and the hands no longer end together), at the end of a round (the old round is
   played on, and can be won again). See `resume.go`.
2. `handleKoiKoiClick`, `handleQuitConfClick` and `handleOptConfClick` expect
   their buttons one row below where they are drawn. The tests for them skip
   themselves because `SetCursor` fails there; `SetCursorUnrestricted` works.
3. A click on the ◀ of an option counts as ▶: the middle of the window is not the
   middle of the arrows.
4. The table shows one row of cards; at 100 columns the eighth is cut off. The
   hand is cut below 26 rows, the help below 31, and the opening draw's window is
   one row too low for its last line.
5. `CheckReach` lists Sanko and Ame-Shiko when the opponent has the cards needed.
6. The README and rules name h, j, k and Space as keys; none of them is bound.
7. `docs/rules.md` says the player deals the first round; the game draws for it.
8. The English texts, and the session log, if wanted.
