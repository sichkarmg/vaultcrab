// SPDX-License-Identifier: MIT

package tui

import (
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/sichkarmg/vaultcrab/internal/core"
)

// sideRowOf returns the window row of the tab column that shows tab n.
func sideRowOf(t *testing.T, m *Model, n int) int {
	t.Helper()
	items, rows := m.sideRows()
	for y, r := range rows {
		if items[r.item].tab == n {
			return y + 1 // below the buttons
		}
	}
	t.Fatalf("tab %d not in the column", n)
	return -1
}

// ui.tabs_position left / right: the tabs are a column beside the body, one
// per row, below the buttons in its first row; a click shows a tab, dragging it
// up and down moves it, the buttons work.
func TestSideTabs(t *testing.T) {
	for _, pos := range []string{"left", "right"} {
		t.Run(pos, func(t *testing.T) {
			m, _ := newTestModel(t, false)
			m.opt.TabsPosition = pos
			m.resizeSessions()
			openTabs(t, m, 3)
			waitAllTabs(t, m, core.SessionDisconnected)
			sw := m.sideWidth()
			r := m.bodyRect()
			if r.y != 0 || r.h != 29 || r.w != 120-sw-1 || (pos == "left") != (r.x == sw+1) {
				t.Fatalf("body %+v (column %d)", r, sw)
			}
			if w, _ := m.tabs[0].focused().Term.Size(); w != r.w {
				t.Fatalf("pty width %d, want %d", w, r.w)
			}
			view := m.View()
			checkFrame(t, view, 120, 30)
			lines := strings.Split(ansi.Strip(view), "\n")
			col := func(y int) string {
				if pos == "left" {
					return ansi.Cut(lines[y], 0, sw)
				}
				return ansi.Cut(lines[y], 120-sw, 120)
			}
			if !strings.HasPrefix(col(1), " 0:Hosts") || !strings.Contains(col(2), "1:alpha") || !strings.Contains(col(4), "3:alpha") {
				t.Fatalf("column %q %q %q", col(1), col(2), col(4))
			}
			if !strings.HasSuffix(strings.TrimRight(col(0), " "), "⊗") || !strings.Contains(col(0), "⚙") {
				t.Fatalf("buttons %q", col(0))
			}
			if strings.TrimSpace(col(28)) != "" {
				t.Fatalf("last row %q", col(28))
			}
			if !strings.Contains(lines[29], "Online") {
				t.Fatalf("status bar %q", lines[29])
			}

			x := m.sideX() + 3
			m.Update(tea.MouseMsg{X: x, Y: sideRowOf(t, m, 2), Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
			if m.active != 2 {
				t.Fatalf("active %d", m.active)
			}
			// drag tab 2 down over tab 3
			a, b, c := m.tabs[0], m.tabs[1], m.tabs[2]
			y3 := sideRowOf(t, m, 3)
			m.Update(tea.MouseMsg{X: x, Y: y3, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft})
			m.Update(tea.MouseMsg{X: x, Y: y3, Action: tea.MouseActionRelease})
			if !slices.Equal(m.tabs, []*tab{a, c, b}) || m.curTab() != b {
				t.Fatalf("drag: active %d", m.active)
			}
			// the settings button
			bx := m.sideX() + sw - 1 - ansi.StringWidth(m.quitButton()) - 2
			m.Update(tea.MouseMsg{X: bx, Y: 0, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
			if _, ok := m.modal.(*settingsModal); !ok {
				t.Fatalf("settings not opened by %q at %d: %T", col(0), bx-m.sideX(), m.modal)
			}
		})
	}
}

// Many tabs: the column scrolls to keep the active tab visible; a narrow
// window shows the tabs at the top.
func TestSideTabsScrollAndNarrow(t *testing.T) {
	m, _ := newTestModel(t, false)
	m.opt.TabsPosition = "left"
	openTabs(t, m, 40)
	m.setActive(40)
	sideRowOf(t, m, 40)
	sideRowOf(t, m, 0)
	checkFrame(t, m.View(), 120, 30)

	m.Update(tea.WindowSizeMsg{Width: 50, Height: 20})
	if m.sideTabs() || m.tabBarY() != 0 || m.bodyRect().x != 0 {
		t.Fatal("narrow window: tabs not at the top")
	}
	checkFrame(t, m.View(), 50, 20)
}
