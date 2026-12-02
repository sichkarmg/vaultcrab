// SPDX-License-Identifier: MIT

package tui

import (
	"slices"

	tea "github.com/charmbracelet/bubbletea"
)

// tabDrag is a tab moved along the tab bar with the left button held: a
// press on a tab shows it and starts the drag, moving the pointer over
// another tab puts the dragged one in its place, the release ends it. A
// tab of a group (ui.group_tabs) moves the whole group.
type tabDrag struct {
	t     *tab
	group string // the group moved with it ("" = the tab alone)
	lastX int    // the column (the row of a tab column) of the last event
}

// dragPos is the position of msg along the tab bar: the column, the row
// for tabs at the left or right.
func (m *Model) dragPos(msg tea.MouseMsg) int {
	if m.sideTabs() {
		return msg.Y
	}
	return msg.X
}

// startTabDrag starts dragging the tab bar entry it, pressed at column x.
func (m *Model) startTabDrag(it barItem, x int) {
	if it.tab < 1 || it.tab > len(m.tabs) {
		return
	}
	m.tabDrag = &tabDrag{t: m.tabs[it.tab-1], group: it.group, lastX: x}
}

// dragTab moves the dragged tab to the tab under the pointer (a motion
// event with the left button held on the tab bar row). It moves only in
// the direction the pointer goes, so that a wide neighbor does not swap
// back and forth under a still pointer.
func (m *Model) dragTab(msg tea.MouseMsg) {
	d := m.tabDrag
	pos := m.dragPos(msg)
	dx := pos - d.lastX
	d.lastX = pos
	if !m.onTabBar(msg.X, msg.Y) || dx == 0 {
		return
	}
	it, _, ok := m.barItemAt(msg.X, msg.Y)
	if m.sideTabs() && !ok { // anywhere on the row of an entry
		it, _, ok = m.barItemAt(m.sideX()+sideChipPad, msg.Y)
	}
	if !ok || it.tab < 1 || it.tab > len(m.tabs) {
		return
	}
	block := m.dragBlock(d.t, d.group)
	target := m.dragBlock(m.tabs[it.tab-1], it.group)
	if len(block) == 0 || slices.ContainsFunc(target, func(t *tab) bool { return slices.Contains(block, t) }) {
		return
	}
	from, to := slices.Index(m.tabs, block[0]), slices.Index(m.tabs, target[0])
	right := to > from
	if right != (dx > 0) {
		return
	}
	active := m.curTab()
	rest := slices.DeleteFunc(slices.Clone(m.tabs), func(t *tab) bool { return slices.Contains(block, t) })
	at := slices.Index(rest, target[0])
	if right {
		at = slices.Index(rest, target[len(target)-1]) + 1
	}
	m.tabs = slices.Concat(rest[:at], block, rest[at:])
	if active != nil {
		m.active = slices.Index(m.tabs, active) + 1
	}
}

// dragBlock returns the tabs that move together with t: its group shown on
// the tab bar (in tab order), or t alone.
func (m *Model) dragBlock(t *tab, group string) []*tab {
	if group == "" {
		return []*tab{t}
	}
	var out []*tab
	for i, u := range m.tabs {
		if u.groupKey() == group && !m.inMenu(i+1) {
			out = append(out, u)
		}
	}
	return out
}
