package main

import (
	"fmt"
	"strconv"
	"strings"
)

// The help window. It fits the smallest window; every page is shorter than
// helpH-1 lines and narrower than helpW-1 cells.
const (
	helpW = 77
	helpH = 23
)

func itoa(n int) string { return strconv.Itoa(n) }

func helpPages() []string {
	if inEnglish() {
		return []string{helpGameEN, helpHandsEN, helpCards() + helpCardsNoteEN, helpKeysEN}
	}
	return []string{helpKeysJA, helpHandsJA, helpCards()}
}

// helpCards is the table of the twelve months.
func helpCards() string {
	var b strings.Builder
	cell := func(s string, w int) string {
		return s + strings.Repeat(" ", max(w-cellWidth(s), 0))
	}
	head := [6]string{"", tr("花"), tr("光"), tr("種"), tr("短"), tr("カス")}
	widths := [6]int{6, 11, 12, 14, 12, 0}
	if !inEnglish() {
		widths = [6]int{6, 6, 14, 14, 14, 0}
	}
	line := func(cells [6]string) {
		b.WriteString("\n  ")
		for i, c := range cells {
			b.WriteString(cell(c, widths[i]))
		}
	}
	b.WriteString("\n")
	line(head)
	for m := January; m <= December; m++ {
		row := [6]string{fmt.Sprintf("%d月", m+1), m.String(), "-", "-", "-", ""}
		if inEnglish() {
			row[0] = monthShort[m]
		}
		chaff := 0
		for _, c := range AllCards {
			if c.Month != m {
				continue
			}
			switch c.Type {
			case Hikari:
				row[2] = c.picture()
			case Tane:
				row[3] = c.picture()
			case Tanzaku:
				row[4] = strings.TrimSuffix(c.picture(), " Ribbon")
			default:
				chaff++
			}
		}
		row[5] = itoa(chaff)
		line(row)
	}
	b.WriteString("\n")
	return b.String()
}

// Upstream's help, on two pages so that it fits the window.
const helpKeysJA = `
  === 操作 ================================================

  ↑/↓ 手札選択  ←/→ 場札選択  Enter/Space 決定
  マウスクリック: 手札/場札/ボタンを直接選択
  l 行動履歴  o オプション  ? ヘルプ  q 終了  Ctrl+C 強制終了
  ←/→ ヘルプのページ切り替え

  === 特殊ルール ==========================================

  •7文以上で得点2倍
  •こいこい後に相手が上がると相手の得点2倍`

const helpHandsJA = `
  === 出来役一覧 ==========================================

  五光　　　　　 10文  光札5枚
  四光　　　　　  8文  柳以外の光札4枚
  雨四光　　　　  7文  柳を含む光札4枚
  三光　　　　　  5文  柳以外の光札3枚
  花見で一杯　　  5文  桜に幕 + 菊に盃
  月見で一杯　　  5文  芒に月 + 菊に盃
  猪鹿蝶　　　　  5文  猪・鹿・蝶 (+1文/種札)
  赤短　　　　　  5文  松・梅・桜の短冊 (+1文/短冊)
  青短　　　　　  5文  牡丹・菊・紅葉の短冊 (+1文/短冊)
  赤短・青短重複 10文  赤短+青短 (+1文/短冊)
  タネ　　　　　  1文  種札5枚～ (+1文/枚)
  タン　　　　　  1文  短冊札5枚～ (+1文/枚)
  カス　　　　　  1文  カス札10枚～ (+1文/枚)`
