package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Languages of the game. The texts in the code are upstream's Japanese; tr
// looks them up in the table in lang_en.go when the game speaks English.
const (
	langEN = "en"
	langJA = "ja"
)

var lang, defaultLang = langEN, langEN

var langNames = map[string]string{langEN: "English", langJA: "日本語"}

func validLang(l string) bool {
	return l == langEN || l == langJA
}

func inEnglish() bool {
	return lang == langEN
}

// tr returns s in the language of the game.
func tr(s string) string {
	if inEnglish() {
		if t, ok := english[s]; ok {
			return t
		}
	}
	return s
}

var onePoint = regexp.MustCompile(`\b1 pts\b`)

// trf is Sprintf with a translated format.
func trf(format string, args ...any) string {
	s := fmt.Sprintf(tr(format), args...)
	if inEnglish() {
		s = onePoint.ReplaceAllString(s, "1 pt")
	}
	return s
}

var number = regexp.MustCompile(`\d+`)

// trResult translates the result of a round, which the game keeps as
// Japanese text with the points in it, so that it follows a change of language.
func trResult(s string) string {
	n := number.FindString(s)
	if n == "" || !inEnglish() {
		return tr(s)
	}
	t := strings.Replace(tr(strings.Replace(s, n, "%d", 1)), "%d", n, 1)
	return onePoint.ReplaceAllString(t, "1 pt")
}

// yakuTitle is the name of a winning hand; English has its meaning too:
// "Inoshikacho (Boar, Deer, Butterflies)".
func yakuTitle(name string) string {
	if m, ok := yakuMeanings[name]; ok && inEnglish() {
		return yakuShort(name) + " (" + m + ")"
	}
	return name
}

// yakuShort is the name alone. Kasu is a hand and a kind of card, one word in
// Japanese: the hand keeps its name in English, the cards are Chaff.
func yakuShort(name string) string {
	if name == yakuKasu && inEnglish() {
		return "Kasu"
	}
	return tr(name)
}

// ---- cards ----

// picture is what tells a card from the others of its month: "Crane", "Red
// Ribbon". Japanese shows the whole name instead.
func (c Card) picture() string {
	name := tr(c.Name)
	if !inEnglish() {
		return name
	}
	if _, p, ok := strings.Cut(name, " with "); ok {
		return p
	}
	return tr("カス")
}

// handLine is a card in the player's hand.
func handLine(c Card) string {
	if !inEnglish() {
		return cardLabel(c) + " " + c.Name
	}
	return fmt.Sprintf("%-17s %s", cardLabel(c), c.picture())
}

// capturedTokens are the captured cards of one kind for the side panels.
func capturedTokens(cards []Card) []string {
	var out []string
	if !inEnglish() {
		for _, c := range cards {
			out = append(out, c.Name)
		}
		return out
	}
	count := map[Month]int{}
	for _, c := range cards {
		count[c.Month]++
	}
	for _, c := range cards {
		flower := c.Month.String()
		switch c.Type {
		case Kasu: // one entry for a month
			if n := count[c.Month]; n > 1 {
				out = append(out, fmt.Sprintf("%s x%d", flower, n))
			} else if n == 1 {
				out = append(out, flower)
			}
			count[c.Month] = 0
		case Tanzaku:
			out = append(out, flower+" "+strings.TrimSuffix(c.picture(), " Ribbon"))
		default:
			out = append(out, c.picture())
		}
	}
	return out
}

// ---- lines ----

// wrapTokens sets tokens behind a prefix, breaking lines between tokens only
// (or between words, when a single token is too long).
func wrapTokens(prefix string, tokens []string, sep string, width int) []string {
	const indent = "   "
	var lines []string
	line, empty := prefix, true
	for i, t := range tokens {
		if i < len(tokens)-1 {
			t += strings.TrimRight(sep, " ")
		}
		if empty {
			if cellWidth(line+t) > width && len(tokens) > 1 {
				lines = append(lines, strings.TrimRight(line, " "))
				line = indent
			}
			line += t
			empty = false
			continue
		}
		if gap := sep[len(strings.TrimRight(sep, " ")):]; cellWidth(line+gap+t) <= width {
			line += gap + t
			continue
		}
		lines = append(lines, line)
		line = indent + t
	}
	lines = append(lines, line)
	var out []string
	for _, l := range lines {
		out = append(out, wrapWords(l, width, indent)...)
	}
	return out
}

// wrapWords breaks a line at spaces so that it fits, and inside a word only
// when that is wider than the line.
func wrapWords(s string, width int, indent string) []string {
	var out []string
	for cellWidth(s) > width {
		runes := []rune(s)
		w, cut, space := 0, len(runes), -1
		for i, r := range runes {
			w += cellWidth(string(r))
			if r == ' ' && i > len([]rune(indent)) && w <= width+1 {
				space = i
			}
			if w > width {
				cut = i
				break
			}
		}
		if space > 0 {
			cut = space
		}
		if cut <= len([]rune(indent)) {
			break
		}
		out = append(out, strings.TrimRight(string(runes[:cut]), " "))
		s = indent + strings.TrimLeft(string(runes[cut:]), " ")
	}
	return append(out, s)
}

// popW is the width of a dialog: English texts are longer than upstream's.
func popW(w int) int {
	if inEnglish() {
		return w + 14
	}
	return w
}

// setLang changes the language of the game and remembers it. The history is
// kept as text, so it starts afresh.
func (u *UI) setLang(l string) {
	if l == lang {
		return
	}
	lang = l
	u.logLines = nil
	u.settings.Lang = l
	_ = SaveSettings(u.settingsPath, u.settings)
	session.Info("language", "lang", l)
}
