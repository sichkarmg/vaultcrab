// SPDX-License-Identifier: MIT

package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/sichkarmg/vaultcrab/internal/core"
)

// groupModel opens three tabs of alpha (one group) and a local shell with
// ui.group_style: menu at position pos.
func groupModel(t *testing.T, pos string) *Model {
	t.Helper()
	m, _ := newTestModel(t, false)
	ap := m.opt.Appearance
	ap.GroupTabs, ap.GroupStyle = true, "menu"
	m.applyAppearance(ap)
	m.opt.TabsPosition = pos
	m.resizeSessions()
	openTabs(t, m, 3)
	waitAllTabs(t, m, core.SessionDisconnected)
	keys(m, "t") // a local shell: another host
	m.setActive(1)
	return m
}

// At the top (and bottom) a group is its lead tab with ▾N: a click on ▾N
// drops down the list of its tabs, a click on one shows it.
func TestGroupMenu(t *testing.T) {
	for _, pos := range []string{"top", "bottom"} {
		t.Run(pos, func(t *testing.T) {
			m := groupModel(t, pos)
			items := m.tabItems()
			if len(items) != 3 { // hosts, the group, local
				t.Fatalf("items %d", len(items))
			}
			g := items[1]
			if !strings.Contains(ansi.Strip(g.label), "▾2") || g.menu == [2]int{} {
				t.Fatalf("group entry %q", ansi.Strip(g.label))
			}
			_, starts, _ := m.tabSpans()
			x := starts[1] + g.menu[0]
			m.Update(tea.MouseMsg{X: x, Y: m.tabBarY(), Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
			if m.drop == nil || m.active != 1 {
				t.Fatalf("no list (active %d)", m.active)
			}
			view := m.View()
			checkFrame(t, view, 120, 30)
			lines := strings.Split(ansi.Strip(view), "\n")
			bx, by := m.drop.box[0], m.drop.box[1]
			for i, n := range []string{"1:alpha", "2:alpha", "3:alpha"} {
				if !strings.Contains(ansi.Cut(lines[by+1+i], bx, bx+m.drop.box[2]), n) {
					t.Fatalf("row %d %q", i, lines[by+1+i])
				}
			}
			// a click on the third tab shows it and closes the list
			m.Update(tea.MouseMsg{X: bx + 3, Y: by + 3, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
			if m.active != 3 || m.drop != nil {
				t.Fatalf("active %d drop %v", m.active, m.drop != nil)
			}
			// keys: k (up), Enter
			_, starts, _ = m.tabSpans()
			g = m.tabItems()[1]
			m.Update(tea.MouseMsg{X: starts[1] + g.menu[0], Y: m.tabBarY(), Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
			keys(m, "k", "enter")
			if m.active != 2 || m.drop != nil {
				t.Fatalf("keys: active %d", m.active)
			}
			// Esc closes it, a click beside it too
			m.Update(tea.MouseMsg{X: starts[1] + g.menu[0], Y: m.tabBarY(), Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
			keys(m, "esc")
			if m.drop != nil || m.active != 2 {
				t.Fatal("Esc did not close the list")
			}
		})
	}
}

// At the left (and right) a group is a folder: a line with the host and
// the number of tabs, its tabs under it; a click on the line closes and
// opens it.
func TestGroupFolder(t *testing.T) {
	m := groupModel(t, "left")
	items, rows := m.sideRows()
	if len(rows) != 6 { // hosts, folder, 3 tabs, local
		t.Fatalf("rows %d", len(rows))
	}
	head := items[rows[1].item]
	if !head.folder || !strings.Contains(ansi.Strip(head.label), "▾ alpha (3)") {
		t.Fatalf("folder %q", ansi.Strip(head.label))
	}
	if rows[2].indent == 0 || rows[4].indent == 0 || rows[5].indent != 0 {
		t.Fatalf("indents %+v", rows)
	}
	checkFrame(t, m.View(), 120, 30)
	y := 1 + 1 // below the buttons: hosts, then the folder line
	m.Update(tea.MouseMsg{X: m.sideX() + 2, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	items, rows = m.sideRows()
	if len(rows) != 3 || !strings.Contains(ansi.Strip(items[rows[1].item].label), "▸ alpha (3)") {
		t.Fatalf("closed: rows %d", len(rows))
	}
	if m.active != 1 {
		t.Fatalf("active %d", m.active)
	}
	checkFrame(t, m.View(), 120, 30)
	m.Update(tea.MouseMsg{X: m.sideX() + 2, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if _, rows = m.sideRows(); len(rows) != 6 {
		t.Fatalf("opened again: rows %d", len(rows))
	}
	// a click on a tab in the folder shows it
	m.Update(tea.MouseMsg{X: m.sideX() + sideChipPad + 3, Y: sideRowOf(t, m, 3), Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if m.active != 3 {
		t.Fatalf("click on tab 3: active %d", m.active)
	}
}
