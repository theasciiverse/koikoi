package main

// The English texts, ours and not the author's: Japanese as it stands in the
// code on the left. A text that is missing here shows in Japanese, and
// TestEnglishScreens fails.
var english = map[string]string{
	// flowers of the months, short enough to be matched by eye
	"松": "Pine", "梅": "Plum", "桜": "Cherry", "藤": "Wisteria",
	"菖蒲": "Iris", "牡丹": "Peony", "萩": "Clover", "芒": "Pampas",
	"菊": "Mum", "紅葉": "Maple", "柳": "Willow", "桐": "Paulownia",

	// the old names of the months
	"睦月": "January", "如月": "February", "弥生": "March", "卯月": "April",
	"皐月": "May", "水無月": "June", "文月": "July", "葉月": "August",
	"長月": "September", "神無月": "October", "霜月": "November", "師走": "December",

	// cards
	"松に鶴": "Pine with Crane", "松に赤短": "Pine with Red Ribbon",
	"松のカス１": "Pine Chaff", "松のカス２": "Pine Chaff",
	"梅に鶯": "Plum with Bush Warbler", "梅に赤短": "Plum with Red Ribbon",
	"梅のカス１": "Plum Chaff", "梅のカス２": "Plum Chaff",
	"桜に幕": "Cherry with Curtain", "桜に赤短": "Cherry with Red Ribbon",
	"桜のカス１": "Cherry Chaff", "桜のカス２": "Cherry Chaff",
	"藤に不如帰": "Wisteria with Cuckoo", "藤に短冊": "Wisteria with Plain Ribbon",
	"藤のカス１": "Wisteria Chaff", "藤のカス２": "Wisteria Chaff",
	"菖蒲に八橋": "Iris with Bridge", "菖蒲に短冊": "Iris with Plain Ribbon",
	"菖蒲のカス１": "Iris Chaff", "菖蒲のカス２": "Iris Chaff",
	"牡丹に蝶": "Peony with Butterflies", "牡丹に短冊": "Peony with Blue Ribbon",
	"牡丹のカス１": "Peony Chaff", "牡丹のカス２": "Peony Chaff",
	"萩に猪": "Clover with Boar", "萩に短冊": "Clover with Plain Ribbon",
	"萩のカス１": "Clover Chaff", "萩のカス２": "Clover Chaff",
	"芒に月": "Pampas with Moon", "芒に雁": "Pampas with Geese",
	"芒のカス１": "Pampas Chaff", "芒のカス２": "Pampas Chaff",
	"菊に盃": "Mum with Sake Cup", "菊に短冊": "Mum with Blue Ribbon",
	"菊のカス１": "Mum Chaff", "菊のカス２": "Mum Chaff",
	"紅葉に鹿": "Maple with Deer", "紅葉に短冊": "Maple with Blue Ribbon",
	"紅葉のカス１": "Maple Chaff", "紅葉のカス２": "Maple Chaff",
	"柳に小野道風": "Willow with Rain Man", "柳に燕": "Willow with Swallow",
	"柳に短冊": "Willow with Plain Ribbon", "柳のカス": "Willow Chaff",
	"桐に鳳凰": "Paulownia with Phoenix", "桐のカス１": "Paulownia Chaff",
	"桐のカス２": "Paulownia Chaff", "桐のカス３": "Paulownia Chaff",

	"花": "Flower",
	// kinds of cards, as the head of a group
	"光": "Brights", "種": "Animals", "短": "Ribbons", "カス": "Chaff",

	// winning hands (their meanings are in yakuMeanings)
	yakuGokou: "Goko", yakuSikou: "Shiko", yakuAmeSikou: "Ame-Shiko",
	yakuSankou: "Sanko", yakuInoshikacho: "Inoshikacho",
	yakuHanami: "Hanami de Ippai", yakuTsukimi: "Tsukimi de Ippai",
	yakuAkatan: "Akatan", yakuAotan: "Aotan", yakuAkatanAotan: "Akatan + Aotan",
	yakuTane: "Tane", yakuTan: "Tan",

	// settings
	"かんたん": "Easy", difficultyLabelNormal: "Normal", "つよい": "Hard",
	"ラウンド数:  ◀ %d ▶":   "Rounds:  ◀ %d ▶",
	"CPU難易度:   ◀ %s ▶": "CPU level:  ◀ %s ▶",
	"言語:  ◀ %s ▶":      "Language:  ◀ %s ▶",
	labelCancel:        " Cancel ", labelApply: " Apply ",
	"↑/↓:項目  ←/→:変更  Enter:決定": "↑/↓: item   ←/→: change   Enter: press",

	// frames
	" 場札 ": " Table ", " 手札 ": " Your Hand ", " CPU獲得札 ": " CPU's Cards ",
	" 山札 ": " Draw Pile ", " 獲得札 ": " Your Cards ",
	" 行動履歴 (lキーで閉じる) ":      " History (l: close) ",
	" オプション (Escで閉じる) ":     " Options (Esc: close) ",
	" ヘルプ %d/%d (?キーで閉じる) ": " Help %d/%d (←/→: page, ?: close) ",
	" 終了確認 ":                " Quit ", " 確認 ": " New Game ", " こいこい？ ": " Koi-Koi? ",
	" 親決め ": " Who Deals First? ", " CPUがこいこい！ ": " CPU Says Koi-Koi! ",
	" ラウンド終了 ": " End of the Round ", " ゲーム終了 ": " Game Over ",

	// table
	" あなた %d文 / CPU %d文 ": " You %d pts / CPU %d pts ",
	" 手札(%d枚): %s":        " Hand (%d): %s",
	" (なし)":               " (none)", " 残り%d枚": " Cards left: %d",
	" 引いた札: %s": " You drew: %s",
	"── リーチ ──": "── One card away ──",
	" %s: あと1枚": " %s: any one more",
	"[%s %d文]":  "[%s %d pts]",
	"  Left/Right で場札を選択、Enterで決定": "  Which one? Left/Right, then Enter",

	// status line
	" Enter/Click: 止める": " Enter/Click: stop", " CPUの札を引いています...": " The CPU is drawing...",
	" Enter/Click: 続ける": " Enter/Click: go on",
	" Up/Down/Click: 選択 | Enter: 決定 | o: オプション | ?: ヘルプ | q: 終了": " Up/Down: choose | Enter: play | l: history | o: options | ?: help | q: quit",
	" Left/Right/Click: 場札選択 | Enter: 決定":                        " Left/Right/Click: choose a card on the table | Enter: take it",
	" Left/Right/Click: 選択 | Enter: 決定":                          " Left/Right/Click: choose | Enter: OK",
	" CPUが考え中...": " The CPU is thinking...", " Enter/Click: 次の月へ": " Enter/Click: next month",
	" Enter: 続行": " Enter: go on",

	// dialogs
	"終了しますか？": "Leave the game?", "(進捗は保存されます)": "(It is saved for next time)",
	"(ゲームは終了しています)": "(This game is over)",
	" はい ":          " Yes ", " いいえ ": " No ",
	"y:はい  n/q/Esc:いいえ  ←/→:選択": "y: yes   n/q/Esc: no   ←/→: choose",
	"設定を適用してゲームをリセットします":        "New settings start a new game.", "よろしいですか？": "Go ahead?",
	"←/→:選択  Enter:決定  Esc:戻る": "←/→: choose   Enter: OK   Esc: back",
	"*** 役が成立しました！ ***":        "*** You made a winning hand! ***",
	"%s (%d文)":                 "%s: %d pts", "合計: %d文 → %d文": "Total: %d pts → %d pts with doubling",
	"合計: %d文": "Total: %d pts", " こいこい（続行） ": " Koi-koi (play on) ",
	" 勝負（得点確定） ":       " Shobu (take the points) ",
	"←/→:選択  Enter:決定": "←/→: choose   Enter: OK",
	"山札から札を引いて親を決めます":  "Draw a card: the earlier month goes first",
	"？？？": "???", "あなた: %s": "You: %s", " 止める ": " Stop ", "Enter:止める": "Enter: stop",
	"→ あなたが親（先攻）です": "→ You are the dealer and go first",
	"→ CPUが親（先攻）です": "→ The CPU is the dealer and goes first",
	"Enter:続ける":     "Enter: go on", "*** CPUがこいこいしました ***": "*** The CPU plays on for more ***",
	"Enter:閉じる":          "Enter: close",
	"第%d局 (%s) 終了":       "Round %d (%s) is over",
	"あなた: %d文  CPU: %d文": "You: %d pts   CPU: %d pts",
	" 次の月へ（%s） ":         " On to %s ",
	" 1月から ":             " Play again ", " 終了する ": " Quit ",
	msgPlayerWin:    "You win! Congratulations!",
	msgCPUWin:       "The CPU wins. Better luck next time!",
	msgDraw:         "It's a tie!",
	"引き分け":          "A draw: no points",
	"あなたの勝ち！ %d文獲得": "You win the round: %d pts",
	"CPUの勝ち！ %d文獲得": "The CPU wins the round: %d pts",
	"画面を %d x %d 以上に広げてください": "Koi-Koi needs a window of %d x %d.",
	"現在 %d x %d  (q: 終了)":    "This one is %d x %d.  (q: quit)",

	// the CPU's last move
	" 出し札: %s → 場へ":    " Played %s, left it",
	" 出し札: %s → %sを獲得": " Played %s, took %s",
	" めくり: %s → 場へ":    " Drew %s, left it",
	" めくり: %s → %sを獲得": " Drew %s, took %s",
	"%d枚":              "all %d",
	"光札":               "a Bright", "種札": "an Animal", "短冊札": "a Ribbon", "カス札": "Chaff",

	// history
	"--- セーブデータを復元しました ---": "--- Saved game restored ---",
	"--- 親決め ---":               "--- Who deals first? ---",
	"  あなた: %s  CPU: %s":        "  You: %s   CPU: %s",
	"  → あなたが親（先攻）":             "  → You are the dealer and go first",
	"  → CPUが親（先攻）":             "  → The CPU is the dealer and goes first",
	"--- 設定変更: %dラウンド / %s ---": "--- New game: %d rounds, level %s ---",
	"--- %s 開始 ---":             "--- %s begins ---",
	"%sを出す - 取る札を選んでください":       "You play %s: choose which card to take",
	"%s -> 獲得: %s":              "You play %s -> you take %s",
	"%s を場に出しました":               "You play %s -> it stays on the table",
	"獲得: %s":                    "You take %s",
	"山札: %s - 取る札を選んでください":      "You draw %s: choose which card to take",
	"山札: %s -> 獲得: %s":          "You draw %s -> you take %s",
	"山札: %s -> 場に置きました":         "You draw %s -> it stays on the table",
	"* %s (%d文) 成立！":            "* You made %s: %d pts!",
	"手札なし → 自動的に勝負！ %d文獲得！":     "Your hand is empty → Shobu! You win %d pts!",
	"こいこい！":                     "You say: Koi-koi!",
	"勝負！ %d文獲得！":                "You say: Shobu! You win %d pts!",
	"手札が尽きました。引き分けです。":          "Both hands are empty. A draw.",
	"--- ゲーム終了 ---":             "--- Game over ---",
	"--- 次は%s ---":              "--- Next: %s ---",
	"--- 1月から再スタート ---":         "--- A new game from January ---",
	"CPU: %s -> 獲得: %s":         "CPU plays %s -> it takes %s",
	"CPU: %sを場に出した":             "CPU plays %s -> it stays on the table",
	"CPU山札: %s -> 獲得: %s":       "CPU draws %s -> it takes %s",
	"CPU山札: %s -> 場へ":           "CPU draws %s -> it stays on the table",
	"CPU * %s (%d文)":            "* The CPU made %s: %d pts",
	"CPU: こいこい！":                "CPU says: Koi-koi!",
	"CPU: 勝負！ %d文獲得":            "CPU says: Shobu! It wins %d pts",

	// command line
	"設定ディレクトリのパス (デフォルト: %s)": "folder for the settings and the saved game (default: %s)",
	"表示言語 (en, ja)。次回も有効":     "language of the game, en or ja; it is remembered",
	"エラー: %v\n":      "Error: %v\n",
	"言語は en か ja です": "the language is en or ja",
}

// yakuMeanings says in plain English what the winning hands are called.
var yakuMeanings = map[string]string{
	yakuGokou:       "Five Brights",
	yakuSikou:       "Four Brights",
	yakuAmeSikou:    "Rainy Four Brights",
	yakuSankou:      "Three Brights",
	yakuInoshikacho: "Boar, Deer, Butterflies",
	yakuHanami:      "Blossom Viewing",
	yakuTsukimi:     "Moon Viewing",
	yakuAkatan:      "Red Ribbons",
	yakuAotan:       "Blue Ribbons",
	yakuAkatanAotan: "Red and Blue Ribbons",
	yakuTane:        "Animals",
	yakuTan:         "Ribbons",
	yakuKasu:        "Chaff",
}

// monthShort stands on every card: [Jan Pine:B].
var monthShort = [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun",
	"Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

// typeLetters are the kinds of cards in English: Bright, Animal, Ribbon, Chaff.
var typeLetters = map[CardType]string{Hikari: "B", Tane: "A", Tanzaku: "R", Kasu: "C"}

// The pages of the English help; the page of cards is made from AllCards.
const helpGameEN = `
  Koi-Koi is played with the 48 flower cards of Japan: twelve months, four
  cards each. Collect cards and make a winning hand before the CPU does.

  === YOUR TURN ========================================================
  1. Play a card from your hand. If the table has a card of the same month,
     you take both. If it has two, choose one; if it has three, take all.
     With no match, your card stays on the table.
  2. The top card of the draw pile is then played the same way.

  === A WINNING HAND? KOI-KOI OR SHOBU =================================
  Koi-koi  "Come on!" Play on for more. You score only if you make another
           or a better hand, and if the CPU gets there first, its points
           are doubled. The same goes for you when the CPU plays on.
  Shobu    "Showdown!" The round ends and you take your points.

  7 points or more are doubled, before any doubling for koi-koi.
  The winner of a round deals the next one and goes first. When both hands
  are empty and nobody has won, the round is a draw. After the last round,
  the higher score wins.`

const helpHandsEN = `
  Hand               Meaning             Points   Cards
  Goko               Five Brights             10   all five Brights
  Shiko              Four Brights              8   all but the Rain Man
  Ame-Shiko          Rainy Four Brights        7   the Rain Man + any 3
  Sanko              Three Brights             5   any 3, no Rain Man
  Hanami de Ippai    Blossom Viewing           5   Curtain + Sake Cup
  Tsukimi de Ippai   Moon Viewing              5   Moon + Sake Cup
  Inoshikacho        Boar, Deer, Butterflies   5+  those 3 Animals
  Akatan             Red Ribbons               5+  Pine, Plum, Cherry
  Aotan              Blue Ribbons              5+  Peony, Mum, Maple
  Akatan + Aotan     Red and Blue Ribbons     10+  all 6 of those
  Tane               Animals                   1+  any 5 Animals
  Tan                Ribbons                   1+  any 5 Ribbons
  Kasu               Chaff                     1+  any 10 Chaff

  +  and 1 point more for every further card of that kind

  Points for several hands add up, but only the best hand of Brights
  counts, Tane doesn't count with Inoshikacho, and Tan doesn't count
  with Akatan or Aotan.`

const helpCardsNoteEN = `
  B Bright, A Animal, R Ribbon, C Chaff (just the plant). Clover is bush
  clover, Mum is short for chrysanthemum, Pampas is Japan's autumn grass.
  The Rain Man is the calligrapher Ono no Michikaze with his umbrella.`

const helpKeysEN = `
  Up / Down          choose a card in your hand
  Left / Right       choose a card on the table, or a button
  Enter, Space       play the card, press the button
  Mouse              click a card or a button

  l                  history: every move so far
  o                  options: rounds, level of the CPU, language
  ?                  this help
  q                  quit; the game is saved for next time
  Esc                close a window
  Ctrl+C             quit at once, back to the last save

  A yellow card on the table matches the card you are on. The number
  behind a card in your hand says how many cards it matches.

  "One card away" lists the hands you are about to make, and the card
  that is missing.`
