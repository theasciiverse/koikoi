# The rules, in English

A translation of [rules.md](rules.md), checked against the code. The English is
ours, not the author's. These are the common Japanese rules for two players.

## The cards

48 cards: twelve months, four cards each. Every month is a plant.

| Month | Plant | Bright | Animal | Ribbon | Chaff |
|---|---|---|---|---|---|
| January | Pine | Crane | | Red | 2 |
| February | Plum | | Bush Warbler | Red | 2 |
| March | Cherry | Curtain | | Red | 2 |
| April | Wisteria | | Cuckoo | Plain | 2 |
| May | Iris | | Bridge | Plain | 2 |
| June | Peony | | Butterflies | Blue | 2 |
| July | Clover (bush clover) | | Boar | Plain | 2 |
| August | Pampas (pampas grass) | Moon | Geese | | 2 |
| September | Mum (chrysanthemum) | | Sake Cup | Blue | 2 |
| October | Maple | | Deer | Blue | 2 |
| November | Willow | Rain Man | Swallow | Plain | 1 |
| December | Paulownia | Phoenix | | | 3 |

- **Brights** (hikari): the five most valuable cards. The Rain Man is the
  calligrapher Ono no Michikaze, out in the rain with an umbrella.
- **Animals** (tane): nine cards. The Bridge and the Sake Cup are among them.
- **Ribbons** (tanzaku): ten cards, three red, three blue, four plain.
- **Chaff** (kasu): 24 cards with nothing but the plant.

On the screen a card is its month, its plant and the first letter of its kind:
`[Mar Cherry:B]` is the Curtain, a Bright.

## A round

Both players get eight cards and eight go face up on the table. The rest is the
draw pile.

On your turn:

1. Play a card from your hand. Does the table have a card of the same month?
   - none: your card stays on the table
   - one: you take both
   - two: you choose one, and take it with yours
   - three: you take all three with yours
2. Turn over the top card of the draw pile. It is played the same way.
3. If the cards you have taken make a new winning hand (yaku), or a better one,
   you choose: **koi-koi** or **shobu**.

**Shobu** ends the round and you score all your winning hands. **Koi-koi** plays
on for more, at a risk: if the other player makes a winning hand first and ends
the round, they score, and their points are doubled.

A winning hand made with the last card of your hand is scored at once. If both
hands are empty and nobody has ended the round, it is a draw without points.

## Winning hands

| Hand | Meaning | Points | Cards |
|---|---|---|---|
| Goko | Five Brights | 10 | all five Brights |
| Shiko | Four Brights | 8 | all but the Rain Man |
| Ame-Shiko | Rainy Four Brights | 7 | the Rain Man and three others |
| Sanko | Three Brights | 5 | three without the Rain Man |
| Hanami de Ippai | Blossom Viewing | 5 | Curtain and Sake Cup |
| Tsukimi de Ippai | Moon Viewing | 5 | Moon and Sake Cup |
| Inoshikacho | Boar, Deer, Butterflies | 5, and 1 for each further Animal | those three |
| Akatan | Red Ribbons | 5, and 1 for each further Ribbon | the three red ones |
| Aotan | Blue Ribbons | 5, and 1 for each further Ribbon | the three blue ones |
| Akatan + Aotan | Red and Blue Ribbons | 10, and 1 for each further Ribbon | all six |
| Tane | Animals | 1, and 1 for each further Animal | five Animals |
| Tan | Ribbons | 1, and 1 for each further Ribbon | five Ribbons |
| Kasu | Chaff | 1, and 1 for each further card of Chaff | ten cards of Chaff |

Several hands add up. Of the Brights only the best hand counts. Tane does not
count together with Inoshikacho, nor Tan with Akatan or Aotan.

Then the doubling: 7 points or more are doubled, and points are doubled again if
the other player had said koi-koi. Both together make four times the points.

## The game

A game is 3, 6 or 12 rounds, one for each month. For the first round both draw a
card, and the earlier month is the dealer, who goes first. After that the winner
of a round is the next dealer; after a draw the dealer stays.

## The computer

| Level | How it plays |
|---|---|
| Easy | one card in three at random; never says koi-koi |
| Normal | goes for the most valuable cards; stops with two cards left or from 7 points |
| Hard | also looks at the hands it is close to; stops with one card left or from 10 points |
