// SPDX-License-Identifier: MIT

package tui

import (
	"fmt"
	"slices"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/sichkarmg/vaultcrab/internal/core"
)

// tabDrag is a tab moved along the tab bar with the left button held: a
// press on a tab shows it and starts the drag, moving the pointer over
// another tab puts the dragged one in its place, the release ends it. A
// tab of a group (ui.group_tabs) moves the whole group.
//
// Dragged off the tab bar (down from a bar at the top, up from one at the
// bottom, sideways from a column), the tab under the pointer along the bar
// is shown; a release there asks whether to add the dragged tab to it as
// a split, side by side or one above the other.
type tabDrag struct {
	t     *tab
	group string // the group moved with it ("" = the tab alone)
	lastX int    // the column (the row of a tab column) of the last event
	over  *tab   // off the bar: the tab shown under the pointer (nil = none)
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
	if !m.onTabBar(msg.X, msg.Y) {
		m.dragOut(msg)
		return
	}
	if d.over != nil { // back on the bar: the dragged tab again
		d.over = nil
		m.showTab(d.t)
	}
	if dx == 0 {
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

// showTab shows tab t if it is still open.
func (m *Model) showTab(t *tab) {
	if i := slices.Index(m.tabs, t); i >= 0 {
		m.switchTab(i + 1)
	}
}

// dragOut shows the tab under the pointer along the tab bar while the
// dragged tab is off the bar (the dragged tab itself where there is none).
func (m *Model) dragOut(msg tea.MouseMsg) {
	d := m.tabDrag
	var it barItem
	var ok bool
	if m.sideTabs() {
		it, _, ok = m.barItemAt(m.sideX()+sideChipPad, msg.Y)
	} else {
		it, _, ok = m.barItemAt(msg.X, m.tabBarY())
	}
	var over *tab
	if ok && it.tab >= 1 && it.tab <= len(m.tabs) && m.tabs[it.tab-1] != d.t {
		over = m.tabs[it.tab-1]
	}
	if over == d.over {
		return
	}
	d.over = over
	if over == nil {
		m.showTab(d.t)
		return
	}
	m.showTab(over)
	m.notify(false, "release to add %q to this tab as a split", d.t.title(m.g))
}

// endTabDrag ends the drag of a tab (a release or another button): off the
// tab bar over another tab it asks whether to add the dragged tab to it.
func (m *Model) endTabDrag(msg tea.MouseMsg) {
	d := m.tabDrag
	m.tabDrag = nil
	if d.over == nil {
		return
	}
	if msg.Action != tea.MouseActionRelease || m.onTabBar(msg.X, msg.Y) || d.t.parked != nil {
		m.showTab(d.t)
		return
	}
	a, b := d.t, d.over
	m.modal = newChoice(fmt.Sprintf("Add %q to %q as a split?", a.title(m.g), b.title(m.g)),
		[]string{"Side by side", "One above the other", "Cancel"},
		func(m *Model, i int) tea.Cmd {
			switch i {
			case 0:
				m.joinTab(a, b, core.SplitRight)
			case 1:
				m.joinTab(a, b, core.SplitDown)
			default:
				m.showTab(a)
			}
			return nil
		})
}

// joinTab moves the panes of tab a into tab b (each split off the focused
// pane in dir) and closes a without closing its sessions.
func (m *Model) joinTab(a, b *tab, dir core.SplitDir) {
	ia, ib := slices.Index(m.tabs, a), slices.Index(m.tabs, b)
	if ia < 0 || ib < 0 || a == b {
		return
	}
	for _, id := range a.ws.Panes() {
		if s, _ := a.ws.Take(id); s != nil {
			b.ws.Split(dir, s)
		}
	}
	m.tabs = slices.Delete(m.tabs, ia, ia+1)
	m.active = 0 // b is shown below; the index of the old active tab may be gone
	m.showTab(b)
}
