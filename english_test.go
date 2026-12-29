package main

import (
	"errors"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/ngs/gocui"
)

func speak(t *testing.T, l string) {
	t.Helper()
	was := lang
	lang, defaultLang = l, l
	t.Cleanup(func() { lang, defaultLang = was, langJA })
}

func setGUISize(g *gocui.Gui, w, h int) {
	for name, v := range map[string]int{"maxX": w, "maxY": h} {
		field := reflect.ValueOf(g).Elem().FieldByName(name)
		*(*int)(unsafe.Pointer(field.UnsafeAddr())) = v
	}
}

// noThreads keeps the layout from starting the CPU and the opening draw in
// the background; the tests take those steps themselves.
func noThreads(t *testing.T) {
	cpuTurnRunning.Store(true)
	parentDetAnimRunning.Store(true)
	t.Cleanup(func() { cpuTurnRunning.Store(false); parentDetAnimRunning.Store(false) })
}

func cjk(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return isWide(r) || r >= 0xff00 && r <= 0xffef })
}

// checkScreen draws the window and fails if a view has more lines or wider
// lines than it can show, or, in English, a letter of Japanese.
func checkScreen(t *testing.T, u *UI, g *gocui.Gui) {
	t.Helper()
	if err := u.layout(g); err != nil {
		t.Fatal(err)
	}
	for _, v := range g.Views() {
		w, h := v.Size()
		lines := strings.Split(strings.TrimRight(v.Buffer(), "\n \x00"), "\n")
		if len(lines) > h && v.Name() != "log" {
			t.Fatalf("%s: %d lines in %d rows, %v\n%s", v.Name(), len(lines), h, u.phase, v.Buffer())
		}
		for _, l := range lines {
			l = strings.TrimRight(l, " \x00")
			if cellWidth(l) > w && !(v.Name() == "log" && !inEnglish()) {
				t.Fatalf("%s: line of %d in %d columns: %q", v.Name(), cellWidth(l), w, l)
			}
			language := v.Name() == "options" && strings.Contains(l, "Language")
			if inEnglish() && cjk(l) && !language {
				t.Fatalf("%s: Japanese on an English screen: %q", v.Name(), l)
			}
		}
	}
}

// windows opens every window over the table.
func windows(t *testing.T, u *UI, g *gocui.Gui) {
	t.Helper()
	for _, open := range []*bool{&u.showLog, &u.showHelp, &u.showOptions, &u.showQuitConf, &u.showOptConf} {
		*open = true
		u.optRounds, u.optDifficulty = 12, diffOptions[rand.Intn(3)]
		for u.helpPage = range helpPages() {
			checkScreen(t, u, g)
			if open != &u.showHelp {
				break
			}
		}
		*open = false
	}
}

func fit(t *testing.T, l string, w, h, games int) {
	speak(t, l)
	noThreads(t)
	u, g := newTestUIWithGUI(t)
	setGUISize(g, w, h)
	most := 0
	for range games {
		u.settings.Rounds = 3
		u.difficulty = diffOptions[rand.Intn(3)]
		u.newGame(3)
		for u.phase != PhaseGameEnd {
			checkScreen(t, u, g)
			if rand.Intn(150) == 0 {
				windows(t, u, g)
			}
			switch u.phase {
			case PhaseParentDetermination:
				if u.parentDetStep == 0 {
					u.parentDetDisplay = &AllCards[rand.Intn(48)]
				}
				if err := u.onParentDeterminationOK(nil); err != nil {
					t.Fatal(err)
				}
			case PhaseCPUTurn:
				if err := u.executeCPUTurn(g); err != nil {
					t.Fatal(err)
				}
			default:
				u.cursor = rand.Intn(max(len(u.game.PlayerHand), 1))
				u.fieldCursor = rand.Intn(2)
				u.koikoiCursor = min(rand.Intn(8), 1) ^ 1 // mostly play on, for full panels
				if err := u.handleEnter(g, nil); err != nil {
					t.Fatal(err)
				}
			}
			most = max(most, len(u.game.Field))
		}
		checkScreen(t, u, g)
		windows(t, u, g)
	}
	t.Logf("%s %dx%d: at most %d cards on the table, panels shortened to level %d", l, w, h, most, u.sideLevel)
}

func TestEverythingFits(t *testing.T) {
	for _, l := range []string{langEN, langJA} {
		for _, size := range [][2]int{{minCols, minRows}, {100, 30}, {90, 27}, {140, 40}} {
			t.Run(l, func(t *testing.T) { fit(t, l, size[0], size[1], 40) })
		}
	}
}

func TestSmallWindowSaysSo(t *testing.T) {
	speak(t, langEN)
	noThreads(t)
	u, g := newTestUIWithGUI(t)
	setGUISize(g, 60, 20)
	checkScreen(t, u, g)
	if v, _ := g.View("small"); v == nil || !strings.Contains(v.Buffer(), "80 x 24") {
		t.Fatal("no message")
	}
	setGUISize(g, 80, 24)
	checkScreen(t, u, g)
	if v, _ := g.View("small"); v != nil {
		t.Fatal("the message stays")
	}
}

// Every Japanese text in the code has its English.
func TestEveryTextIsTranslated(t *testing.T) {
	speak(t, langEN)
	files, _ := filepath.Glob("*.go")
	text := regexp.MustCompile(`"((?:[^"\\]|\\.)*)"`)
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") || strings.HasPrefix(name, "lang") || strings.HasSuffix(name, "_js.go") {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			code, _, _ := strings.Cut(line, "// ")
			for _, m := range text.FindAllStringSubmatch(code, -1) {
				s := strings.ReplaceAll(m[1], `\n`, "\n")
				if s == "カ" || s == "%d月" { // Japanese screens only
					continue
				}
				if cjk(s) && cjk(tr(s)) {
					t.Errorf("%s:%d: %q", name, i+1, s)
				}
			}
		}
	}
	for ja, en := range english {
		if cjk(en) || strings.ContainsAny(en, "\u2013\u2014") {
			t.Errorf("%q: %q", ja, en)
		}
		if a, b := strings.Count(ja, "%"), strings.Count(en, "%"); a != b {
			t.Errorf("%q has %d values, %q has %d", ja, a, en, b)
		}
	}
	for _, c := range AllCards {
		want := map[CardType]string{Hikari: " with ", Tane: " with ", Tanzaku: " Ribbon", Kasu: " Chaff"}[c.Type]
		if n := c.DisplayFull(); !strings.HasPrefix(n, c.Month.String()+" ") || !strings.Contains(n, want) {
			t.Errorf("card %d is called %q", c.ID, n)
		}
	}
	for _, r := range []string{"引き分け", "CPUの勝ち！ 12文獲得"} {
		if cjk(trResult(r)) {
			t.Error(trResult(r))
		}
	}
	if got := trResult("あなたの勝ち！ 1文獲得"); got != "You win the round: 1 pt" {
		t.Error(got)
	}
}

// The ribbons' colors are in the English names only; they must agree with the
// hands Akatan and Aotan.
func TestRibbonColors(t *testing.T) {
	speak(t, langEN)
	colors := map[string][]Card{}
	for _, c := range AllCards {
		if c.Type == Tanzaku {
			colors[c.picture()] = append(colors[c.picture()], c)
		}
	}
	for color, hand := range map[string]string{"Red Ribbon": yakuAkatan, "Blue Ribbon": yakuAotan} {
		y := CheckYaku(colors[color])
		if len(colors[color]) != 3 || len(y) != 1 || y[0].Name != hand {
			t.Errorf("%s: %v %v", color, colors[color], y)
		}
	}
	if len(colors["Plain Ribbon"]) != 4 {
		t.Error(colors["Plain Ribbon"])
	}
}

// A game left at any moment comes back as it was, and can be played to its end.
func TestLeaveAndComeBack(t *testing.T) {
	speak(t, langEN)
	seen := map[Phase]int{}
	for range 120 {
		u, _ := newTestUIWithGUI(t)
		if err := SaveSettings(u.settingsPath, Settings{Rounds: 3, Difficulty: DifficultyNormal}); err != nil {
			t.Fatal(err)
		}
		u.Init(u.configDir)
		for steps := 0; u.phase != PhaseGameEnd; steps++ {
			if steps > 500 {
				t.Fatalf("stuck in %v with %d and %d cards", u.phase, len(u.game.PlayerHand), len(u.game.CPUHand))
			}
			if u.phase != PhaseParentDetermination || u.parentDetStep == 0 {
				seen[u.phase]++
				before, phase := *u.game, u.phase
				if err := u.handleYesForTest(); !errors.Is(err, gocui.ErrQuit) {
					t.Fatal(err)
				}
				v := NewUI()
				v.Init(u.configDir)
				if phase == PhasePlayerSelectField {
					phase = PhasePlayerSelectHand
				}
				if v.phase != phase {
					t.Fatalf("left in %v, back in %v", phase, v.phase)
				}
				if phase != PhaseParentDetermination {
					after := *v.game
					before.PlayerDrawnCard, before.CPUDrawnCard = nil, nil
					for _, s := range []*[]Card{&before.Deck, &before.Field, &before.PlayerHand, &before.CPUHand, &before.PlayerCaptured, &before.CPUCaptured,
						&after.Deck, &after.Field, &after.PlayerHand, &after.CPUHand, &after.PlayerCaptured, &after.CPUCaptured} {
						*s = slices.Clip(append([]Card{}, *s...))
					}
					if !reflect.DeepEqual(before.PlayerPrevYaku, after.PlayerPrevYaku) || !reflect.DeepEqual(before.CPUPrevYaku, after.CPUPrevYaku) {
						t.Fatalf("hands already counted: %v %v", before, after)
					}
					if !reflect.DeepEqual(before, after) {
						t.Fatalf("%v:\n%+v\n%+v", phase, before, after)
					}
				}
				u = v
			}
			var err error
			switch u.phase {
			case PhaseCPUTurn:
				err = u.executeCPUTurn(nil)
			case PhasePlayerSelectHand:
				u.cursor = rand.Intn(len(u.game.PlayerHand))
				err = u.handleEnter(nil, nil)
			case PhaseKoiKoi:
				u.koikoiCursor = rand.Intn(2)
				err = u.handleEnter(nil, nil)
			default:
				err = u.handleEnter(nil, nil)
			}
			if err != nil {
				t.Fatal(err)
			}
			if u.phase == PhasePlayerSelectField { // play on past the choice as well
				if rand.Intn(2) == 0 {
					_ = u.handleEnter(nil, nil)
				}
			}
		}
		u.autoSave()
		if _, err := os.Stat(u.savePath); err == nil {
			t.Fatal("a finished game is saved")
		}
	}
	for p := PhaseParentDetermination; p < PhaseGameEnd; p++ {
		if p != PhasePlayerDrawResult && seen[p] == 0 {
			t.Errorf("never left in %v", p)
		}
	}
	t.Log(seen)
}

func (u *UI) handleYesForTest() error {
	u.showQuitConf = true
	err := u.handleYes(nil, nil)
	u.showQuitConf = false
	return err
}

func TestLanguage(t *testing.T) {
	speak(t, langEN)
	u, _ := newTestUIWithGUI(t)
	u.Init(u.configDir)
	u.showOptions, u.optCursor = true, 3
	_ = u.handleRight(nil, nil)
	if lang != langJA || AllCards[0].Display() != testCardLabel0 {
		t.Fatal(lang, AllCards[0].Display())
	}
	u.phase = PhasePlayerSelectHand
	u.game.StartRound()
	u.addLog("記録")
	u.autoSave()
	v := NewUI()
	v.Init(u.configDir)
	if lang != langJA || len(v.logLines) != 2 {
		t.Fatalf("not remembered: %s %q", lang, v.logLines)
	}
	w := NewUI()
	w.langFlag = langEN
	w.Init(u.configDir)
	if lang != langEN || cjk(strings.Join(w.logLines, "")) {
		t.Fatalf("--lang en: %s %q", lang, w.logLines)
	}
}

// clickOn clicks a text in a view where it is drawn.
func clickOn(t *testing.T, g *gocui.Gui, view, text string, handler func(*gocui.Gui, *gocui.View) error) {
	t.Helper()
	v, err := g.View(view)
	if err != nil {
		t.Fatal(view, err)
	}
	for y, line := range strings.Split(v.Buffer(), "\n") {
		if before, _, ok := strings.Cut(line, text); ok {
			if err := v.SetCursorUnrestricted(cellWidth(before)+cellWidth(text)/2, y); err != nil {
				t.Fatal(err)
			}
			if err := handler(g, v); err != nil && !errors.Is(err, gocui.ErrQuit) {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatalf("no %q in %s:\n%s", text, view, v.Buffer())
}

// Every button and every card can be clicked where it is drawn.
func TestClicks(t *testing.T) {
	for _, l := range []string{langEN, langJA} {
		for _, size := range [][2]int{{80, 24}, {100, 30}} {
			t.Run(l, func(t *testing.T) {
				speak(t, l)
				noThreads(t)
				u, g := newTestUIWithGUI(t)
				setGUISize(g, size[0], size[1])

				u.showOptions, u.optRounds, u.optDifficulty = true, 6, DifficultyNormal
				checkScreen(t, u, g)
				clickOn(t, g, "options", "6 ▶", u.handleOptionsClick)
				checkScreen(t, u, g)
				if u.optRounds != 12 {
					t.Error("rounds up:", u.optRounds)
				}
				clickOn(t, g, "options", "◀ 12", u.handleOptionsClick)
				clickOn(t, g, "options", "◀ "+DifficultyNormal.Label(), u.handleOptionsClick)
				if u.optRounds != 6 || u.optDifficulty != DifficultyEasy {
					t.Error("down:", u.optRounds, u.optDifficulty)
				}
				clickOn(t, g, "options", tr(labelApply), u.handleOptionsClick)
				if !u.showOptConf {
					t.Fatal("Apply")
				}
				checkScreen(t, u, g)
				clickOn(t, g, "optconf", tr(" いいえ "), u.handleOptConfClick)
				if u.showOptConf {
					t.Error("No")
				}
				u.showOptConf = true
				checkScreen(t, u, g)
				clickOn(t, g, "optconf", tr(" はい "), u.handleOptConfClick)
				if u.showOptions || u.game.MaxRounds != 6 {
					t.Error("Yes")
				}

				u.game.StartRound()
				u.game.IsPlayerTurn = true
				u.game.PlayerHand = []Card{AllCards[8], AllCards[44]}
				u.game.Field = []Card{AllCards[0], AllCards[4], AllCards[12], AllCards[13], AllCards[16], AllCards[17], AllCards[10], AllCards[9]}
				u.game.Deck = []Card{AllCards[20], AllCards[1]}
				u.phase = PhasePlayerSelectHand
				checkScreen(t, u, g)
				clickOn(t, g, "hand", handLine(AllCards[8]), u.handleHandClick)
				if u.phase != PhasePlayerSelectField {
					t.Fatal("card in the hand:", u.phase)
				}
				checkScreen(t, u, g)
				clickOn(t, g, "field", cardLabel(AllCards[9]), u.handleFieldClick)
				if !contains(cardIDs(u.game.PlayerCaptured), 9) {
					t.Error("card on the table")
				}

				u.showQuitConf = true
				checkScreen(t, u, g)
				clickOn(t, g, "quitconf", tr(" いいえ "), u.handleQuitConfClick)
				if u.showQuitConf {
					t.Error("stay")
				}

				for button, says := range map[string]bool{" こいこい（続行） ": true, " 勝負（得点確定） ": false} {
					u.game.PlayerCaptured = []Card{AllCards[8], AllCards[32], AllCards[28]}
					u.game.PlayerKoiKoi, u.game.PlayerPrevYaku = false, nil
					u.newYaku = u.game.CheckNewYaku(true)
					u.phase = PhaseKoiKoi
					checkScreen(t, u, g)
					clickOn(t, g, "koikoi", tr(button), u.handleKoiKoiClick)
					if u.phase == PhaseKoiKoi || u.game.PlayerKoiKoi != says {
						t.Error(button, u.phase)
					}
				}
				u.phase, u.roundResult, u.gameResult = PhaseGameEnd, "引き分け", msgDraw
				checkScreen(t, u, g)
				clickOn(t, g, "gameend", tr(" 1月から "), u.handleGameEndClick)
				if u.phase != PhaseParentDetermination {
					t.Error("play again")
				}
			})
		}
	}
}
