// SPDX-License-Identifier: MIT

package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Tabs at the left or right (ui.tabs_position: left | right): a column of
// tabs, one per row, with the buttons (sessions, tunnels, log, settings,
// quit) in its last row, separated from the tab body by a line; the status
// bar stays at the bottom across the window. A window too narrow or low for
// the column shows the tabs at the top.

const (
	minSideWidth = 24 // the column with the buttons
	minSideWin   = 60 // narrower windows show the tabs at the top
	sideChipPad  = 2  // the other tabs of a group are indented
)

// tabsBottom reports whether the tab bar is the last row.
func (m *Model) tabsBottom() bool { return m.opt.TabsPosition == "bottom" }

// sideTabs reports whether the tabs are a column at the left or right.
func (m *Model) sideTabs() bool {
	p := m.opt.TabsPosition
	return (p == "left" || p == "right") && m.w >= minSideWin && m.h >= 6
}

// sideWidth is the width of the tab column (without its separator line):
// the tab width plus room for the state, number and buttons, at most a
// third of the window.
func (m *Model) sideWidth() int {
	return max(minSideWidth, min(m.opt.Appearance.TabWidth+8, m.w/3))
}

// sideX is the first column of the tab column.
func (m *Model) sideX() int {
	if m.opt.TabsPosition == "left" {
		return 0
	}
	return m.w - m.sideWidth()
}

// sideRow is one entry of the tab column.
type sideRow struct {
	item   int // index in the items
	indent int
}

// sideRows returns the entries of the tab column and the rows shown: the
// host list first, then the session tabs scrolled to keep the active one
// visible (the last row has the buttons).
func (m *Model) sideRows() ([]barItem, []sideRow) {
	items := m.barItems(max(m.sideWidth()-10, 0))
	n := max(m.h-2, 1) // rows for entries
	first, last := 1, len(items)
	if len(items) > n {
		act := 1
		for i, it := range items {
			if i > 0 && it.tab == m.active {
				act = i
				break
			}
		}
		first = max(1, act-(n-2))
		last = min(len(items), first+n-1)
	}
	rows := []sideRow{{item: 0}}
	for i := first; i < last; i++ {
		r := sideRow{item: i}
		if g := items[i].group; g != "" && items[i-1].group == g {
			r.indent = sideChipPad
		}
		rows = append(rows, r)
	}
	return items, rows
}

// sideColumn renders the tab column: h rows of sideWidth columns.
func (m *Model) sideColumn(h int) []string {
	w := m.sideWidth()
	items, rows := m.sideRows()
	out := make([]string, h)
	for y := range out {
		if y < len(rows) && y < h-1 {
			r := rows[y]
			out[y] = padRight(ansi.Truncate(strings.Repeat(" ", r.indent)+items[r.item].label, w, m.g.ell), w)
			continue
		}
		out[y] = strings.Repeat(" ", w)
	}
	pad := strings.Repeat(" ", m.sideButtonsX()-m.sideX())
	out[h-1] = padRight(ansi.Truncate(pad+m.barButtons(), w, ""), w)
	return out
}

// sideButtonsX is the first column of the buttons in the last row of the
// tab column (right-aligned).
func (m *Model) sideButtonsX() int {
	return m.sideX() + max(0, m.sideWidth()-m.buttonsWidth())
}

// onTabBar reports whether (x, y) of the window is on the tab bar (the
// tab column with its buttons).
func (m *Model) onTabBar(x, y int) bool {
	if !m.sideTabs() {
		return y == m.tabBarY()
	}
	return y < m.statusY() && x >= m.sideX() && x < m.sideX()+m.sideWidth()
}

// barItemAt returns the tab bar entry at (x, y) of the window and x
// relative to it.
func (m *Model) barItemAt(x, y int) (barItem, int, bool) {
	if !m.sideTabs() {
		if y != m.tabBarY() {
			return barItem{}, 0, false
		}
		return m.itemAt(x)
	}
	items, rows := m.sideRows()
	if y < 0 || y >= len(rows) || y >= m.statusY()-1 {
		return barItem{}, 0, false
	}
	r := rows[y]
	x0 := m.sideX() + r.indent
	if x < x0 || x >= x0+ansi.StringWidth(items[r.item].label) {
		return barItem{}, 0, false
	}
	return items[r.item], x - x0, true
}

// barButtonAt names the button at (x, y) of the window ("" = none).
func (m *Model) barButtonAt(x, y int) string {
	if !m.sideTabs() {
		if y != m.tabBarY() || x < m.tabsWidth() {
			return ""
		}
		return m.buttonFrom(m.tabsWidth(), x)
	}
	x0 := m.sideButtonsX()
	if y != m.statusY()-1 || x < x0 || x >= m.sideX()+m.sideWidth() {
		return ""
	}
	return m.buttonFrom(x0, x)
}
