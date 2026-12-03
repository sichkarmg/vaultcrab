// SPDX-License-Identifier: MIT

package tui

import (
	"slices"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/sichkarmg/vaultcrab/internal/core"
)

// A pane dragged by its header and dropped on the tab bar becomes a tab
// of its own after the tab under the pointer.
func TestDragPaneToTabBar(t *testing.T) {
	m, tb := splitTab(t)
	m.View()
	right := tb.ws.Panes()[1]
	s := tb.ws.Session(right)
	pr := tb.ws.Geometry().Panes[right]
	r := m.bodyRect()
	m.Update(tea.MouseMsg{X: r.x + pr.X + 2, Y: r.y + pr.Y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if tb.pdrag == nil {
		t.Fatal("no drag after a press on the header")
	}
	m.Update(tea.MouseMsg{X: r.x + pr.X + 2, Y: r.y + 5, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft})
	m.Update(tea.MouseMsg{X: itemX(m, 1), Y: m.tabBarY(), Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft})
	m.Update(tea.MouseMsg{X: itemX(m, 1), Y: m.tabBarY(), Action: tea.MouseActionRelease})
	if len(m.tabs) != 2 || tb.ws.Len() != 1 || m.tabs[0] != tb {
		t.Fatalf("tabs %d, panes left %d", len(m.tabs), tb.ws.Len())
	}
	if nt := m.tabs[1]; nt.focused() != s || m.curTab() != nt {
		t.Fatal("the pane is not the new active tab")
	}

	// a click on the header without a move only focuses the pane
	m2, tb2 := splitTab(t)
	m2.View()
	left := tb2.ws.Panes()[0]
	pl := tb2.ws.Geometry().Panes[left]
	r = m2.bodyRect()
	m2.Update(tea.MouseMsg{X: r.x + pl.X + 2, Y: r.y + pl.Y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m2.Update(tea.MouseMsg{X: r.x + pl.X + 2, Y: m2.tabBarY(), Action: tea.MouseActionRelease})
	if len(m2.tabs) != 1 || tb2.ws.Len() != 2 || tb2.ws.Focused() != left {
		t.Fatalf("click: tabs %d panes %d", len(m2.tabs), tb2.ws.Len())
	}
}

// A tab dragged off the tab bar shows the tab under the pointer; released
// there, a dialog adds the dragged tab to it as a split.
func TestDragTabOutJoins(t *testing.T) {
	for _, c := range []struct {
		pick string
		dir  core.SplitDir
	}{{"enter", core.SplitRight}, {"right", core.SplitDown}, {"esc", 0}} {
		m, _ := newTestModel(t, false)
		openTabs(t, m, 3)
		waitAllTabs(t, m, core.SessionDisconnected)
		a, b, cc := m.tabs[0], m.tabs[1], m.tabs[2]
		r := m.bodyRect()

		barMouse(m, itemX(m, 1), tea.MouseActionPress) // tab a
		m.Update(tea.MouseMsg{X: itemX(m, 1), Y: r.y + 5, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft})
		if m.curTab() != a || m.tabDrag.over != nil {
			t.Fatal("under itself: another tab shown")
		}
		m.Update(tea.MouseMsg{X: itemX(m, 2), Y: r.y + 5, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft})
		if m.curTab() != b {
			t.Fatalf("under b: active %d", m.active)
		}
		m.Update(tea.MouseMsg{X: itemX(m, 2), Y: r.y + 5, Action: tea.MouseActionRelease})
		if _, ok := m.modal.(*choiceModal); !ok {
			t.Fatalf("no dialog: %T", m.modal)
		}
		if c.pick == "right" {
			keys(m, "right", "enter")
		} else {
			keys(m, c.pick)
		}
		if c.pick == "esc" {
			if !slices.Equal(m.tabs, []*tab{a, b, cc}) || m.curTab() != a {
				t.Fatalf("cancel: tabs %d active %d", len(m.tabs), m.active)
			}
			continue
		}
		if !slices.Equal(m.tabs, []*tab{b, cc}) || m.curTab() != b || b.ws.Len() != 2 {
			t.Fatalf("%s: tabs %d active %d panes %d", c.pick, len(m.tabs), m.active, b.ws.Len())
		}
		if got := b.ws.Layout.Root().Dir; got != c.dir {
			t.Fatalf("%s: split %v, want %v", c.pick, got, c.dir)
		}
		checkFrame(t, m.View(), 120, 30)
	}
}

// Back on the tab bar, the dragged tab is shown again and the drag keeps
// moving it; a release there asks nothing.
func TestDragTabOutAndBack(t *testing.T) {
	m, _ := newTestModel(t, false)
	openTabs(t, m, 3)
	waitAllTabs(t, m, core.SessionDisconnected)
	a := m.tabs[0]
	r := m.bodyRect()
	barMouse(m, itemX(m, 1), tea.MouseActionPress)
	m.Update(tea.MouseMsg{X: itemX(m, 3), Y: r.y + 5, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft})
	if m.curTab() == a {
		t.Fatal("the tab under the pointer is not shown")
	}
	barMouse(m, itemX(m, 1), tea.MouseActionMotion)
	if m.curTab() != a {
		t.Fatal("back on the bar: the dragged tab not shown")
	}
	barMouse(m, itemX(m, 1), tea.MouseActionRelease)
	if m.modal != nil || len(m.tabs) != 3 {
		t.Fatalf("release on the bar: modal %T tabs %d", m.modal, len(m.tabs))
	}
}

// Tabs at the left: a tab dragged sideways into the body shows the tab
// of the row under the pointer.
func TestDragTabOutSide(t *testing.T) {
	m, _ := newTestModel(t, false)
	m.opt.TabsPosition = "left"
	m.resizeSessions()
	openTabs(t, m, 3)
	waitAllTabs(t, m, core.SessionDisconnected)
	a, b := m.tabs[0], m.tabs[1]
	x := m.sideX() + 3
	m.Update(tea.MouseMsg{X: x, Y: sideRowOf(t, m, 1), Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	body := m.sideWidth() + 10
	m.Update(tea.MouseMsg{X: body, Y: sideRowOf(t, m, 2), Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft})
	if m.curTab() != b {
		t.Fatalf("active %d", m.active)
	}
	m.Update(tea.MouseMsg{X: body, Y: sideRowOf(t, m, 2), Action: tea.MouseActionRelease})
	keys(m, "enter")
	if len(m.tabs) != 2 || b.ws.Len() != 2 || slices.Contains(m.tabs, a) {
		t.Fatalf("tabs %d panes %d", len(m.tabs), b.ws.Len())
	}
}
