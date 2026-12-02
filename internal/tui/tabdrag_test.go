// SPDX-License-Identifier: MIT

package tui

import (
	"slices"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/sichkarmg/vaultcrab/internal/core"
)

// barMouse sends a left button event at column x of the tab bar.
func barMouse(m *Model, x int, a tea.MouseAction) {
	b := tea.MouseButtonLeft
	if a == tea.MouseActionRelease {
		b = tea.MouseButtonNone
	}
	m.Update(tea.MouseMsg{X: x, Y: m.tabBarY(), Action: a, Button: b})
}

// itemX returns a column inside the tab bar entry i.
func itemX(m *Model, i int) int {
	_, starts, _ := m.tabSpans()
	return starts[i] + 1
}

// A tab dragged along the tab bar takes the place of the tab under the
// pointer and stays active; the release ends the drag.
func TestTabDrag(t *testing.T) {
	m, _ := newTestModel(t, false)
	openTabs(t, m, 3)
	waitAllTabs(t, m, core.SessionDisconnected)
	a, b, c := m.tabs[0], m.tabs[1], m.tabs[2]

	barMouse(m, itemX(m, 1), tea.MouseActionPress) // tab a: shown, dragged
	if m.active != 1 || m.tabDrag == nil {
		t.Fatalf("press: active %d drag %v", m.active, m.tabDrag)
	}
	barMouse(m, itemX(m, 2), tea.MouseActionMotion) // over b
	if !slices.Equal(m.tabs, []*tab{b, a, c}) || m.curTab() != a {
		t.Fatalf("after b: active %d", m.active)
	}
	barMouse(m, itemX(m, 3), tea.MouseActionMotion) // over c
	if !slices.Equal(m.tabs, []*tab{b, c, a}) || m.active != 3 {
		t.Fatalf("after c: active %d", m.active)
	}
	barMouse(m, itemX(m, 1), tea.MouseActionMotion) // back to the start
	if !slices.Equal(m.tabs, []*tab{a, b, c}) || m.active != 1 {
		t.Fatalf("back: active %d", m.active)
	}
	barMouse(m, itemX(m, 0), tea.MouseActionMotion) // the host list stays first
	if !slices.Equal(m.tabs, []*tab{a, b, c}) {
		t.Fatal("moved before the host list")
	}
	barMouse(m, itemX(m, 2), tea.MouseActionRelease)
	if m.tabDrag != nil {
		t.Fatal("drag after the release")
	}
	barMouse(m, itemX(m, 3), tea.MouseActionMotion) // no button held: nothing moves
	if !slices.Equal(m.tabs, []*tab{a, b, c}) {
		t.Fatal("moved without a drag")
	}
}

// A wide tab under the pointer does not swap back while the pointer goes on
// in the same direction.
func TestTabDragNoFlip(t *testing.T) {
	m, _ := newTestModel(t, false)
	openTabs(t, m, 2)
	waitAllTabs(t, m, core.SessionDisconnected)
	a, b := m.tabs[0], m.tabs[1]
	a.name = "a-very-long-tab-title"
	_, starts, _ := m.tabSpans()
	barMouse(m, starts[2]+1, tea.MouseActionPress)  // b (narrow)
	barMouse(m, starts[2]-2, tea.MouseActionMotion) // over a (starts[2]-1 is the separator)
	if !slices.Equal(m.tabs, []*tab{b, a}) {
		t.Fatal("not moved left")
	}
	// the pointer is now over a (moved right of b): still going left, no swap
	barMouse(m, starts[2]-3, tea.MouseActionMotion)
	if !slices.Equal(m.tabs, []*tab{b, a}) {
		t.Fatal("swapped back")
	}
}

// With ui.group_tabs a tab of a group moves the whole group.
func TestTabDragGroup(t *testing.T) {
	m, _ := newTestModel(t, false)
	ap := m.opt.Appearance
	ap.GroupTabs = true
	m.applyAppearance(ap)
	openTabs(t, m, 2)
	waitAllTabs(t, m, core.SessionDisconnected)
	keys(m, "t") // a local shell: another host
	g1, g2, l := m.tabs[0], m.tabs[1], m.tabs[2]
	m.setActive(1)
	items := m.tabItems() // hosts, the group lead, its chip, local
	barMouse(m, itemX(m, 1), tea.MouseActionPress)
	barMouse(m, itemX(m, len(items)-1), tea.MouseActionMotion)
	if !slices.Equal(m.tabs, []*tab{l, g1, g2}) || m.curTab() != g1 {
		t.Fatalf("group not moved: active %d", m.active)
	}
}
