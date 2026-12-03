// SPDX-License-Identifier: MIT

package tui

import (
	"slices"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// ui.group_style: menu. A group of the tabs of one host is one entry: at
// the top or bottom its lead tab with ▾N, a click on ▾N drops down the
// list of its tabs; in a tab column a folder line "▾ host (N)" with the
// tabs under it, a click on the line closes or opens the folder.

// groupEntry returns the tab bar entries of group k (members are its tabs,
// 1-based; lead is shown).
func (m *Model) groupEntry(k string, members []int, lead, titleW int) []barItem {
	if !m.sideTabs() {
		it := m.tabItem(lead, titleW)
		it.group = k
		x := ansi.StringWidth(it.label)
		btn := m.ascii("▾") + strconv.Itoa(len(members)-1) + " "
		it.label += stKey.Render(btn)
		it.menu = [2]int{x, x + ansi.StringWidth(btn)}
		return []barItem{it}
	}
	closed := m.groupClosed[k]
	arrow := m.ascii("▾")
	if closed {
		arrow = m.ascii("▸")
	}
	name := sessionTitle(m.tabs[lead-1].focused(), m.g)
	st := stGroup
	if closed && slices.Contains(members, m.active) {
		st = stTabActive // the active tab is inside
	}
	head := barItem{tab: lead, group: k, folder: true,
		label: " " + st.Render(arrow+" "+name+" ("+strconv.Itoa(len(members))+")") + " "}
	out := []barItem{head}
	if closed {
		return out
	}
	for _, n := range members {
		it := m.tabItem(n, titleW)
		it.group = k
		out = append(out, it)
	}
	return out
}

// toggleFolder opens or closes the folder of group k in a tab column.
func (m *Model) toggleFolder(k string) {
	if m.groupClosed == nil {
		m.groupClosed = map[string]bool{}
	}
	m.groupClosed[k] = !m.groupClosed[k]
}

// groupDrop is the drop-down list of a group at the top or bottom.
type groupDrop struct {
	key    string
	x      int // the column of the entry
	cursor int
	rows   []int // the tabs listed (1-based)
	box    [4]int
}

// groupMembers returns the tabs (1-based) of group k shown on the tab bar.
func (m *Model) groupMembers(k string) []int {
	var out []int
	for i, t := range m.tabs {
		if t.groupKey() == k && !m.inMenu(i+1) {
			out = append(out, i+1)
		}
	}
	return out
}

// openGroupDrop drops down the list of group k under (above) the entry at
// column x.
func (m *Model) openGroupDrop(k string, x int) {
	d := &groupDrop{key: k, x: x, rows: m.groupMembers(k)}
	for i, n := range d.rows {
		if n == m.active {
			d.cursor = i
		}
	}
	m.drop = d
}

// dropLines renders the drop-down list and sets its place (x, y, w, h in
// the window); nil when the group is gone.
func (m *Model) dropLines() []string {
	d := m.drop
	d.rows = m.groupMembers(d.key)
	if len(d.rows) == 0 {
		m.drop = nil
		return nil
	}
	d.cursor = max(0, min(d.cursor, len(d.rows)-1))
	labels := make([]string, len(d.rows))
	w := 0
	for i, n := range d.rows {
		t := m.tabs[n-1]
		labels[i] = " " + t.icon(m, n == m.active) + " " + strconv.Itoa(n) + ":" + ansi.Truncate(t.title(m.g), 40, m.g.ell) + " "
		w = max(w, ansi.StringWidth(labels[i]))
	}
	w = min(w, max(m.w-2, 4))
	b := m.g.border
	out := []string{stBorderFocus.Render(b.TopLeft + strings.Repeat(b.Top, w) + b.TopRight)}
	for i, l := range labels {
		l = padRight(ansi.Truncate(l, w, m.g.ell), w)
		switch {
		case i == d.cursor:
			l = stSelected.Render(ansi.Strip(l))
		case d.rows[i] == m.active:
			l = stBold.Render(l)
		}
		out = append(out, stBorderFocus.Render(b.Left)+l+stBorderFocus.Render(b.Right))
	}
	out = append(out, stBorderFocus.Render(b.BottomLeft+strings.Repeat(b.Bottom, w)+b.BottomRight))
	x := max(0, min(d.x, m.w-w-2))
	y := m.tabBarY() + 1
	if m.tabsBottom() {
		y = max(0, m.statusY()-len(out))
	}
	d.box = [4]int{x, y, w + 2, len(out)}
	return out
}

// overlayAt draws box over lines with its top left corner at (x, y).
func overlayAt(lines, box []string, x, y int) {
	for i, b := range box {
		r := y + i
		if r < 0 || r >= len(lines) {
			continue
		}
		l := lines[r]
		bw := ansi.StringWidth(b)
		lines[r] = padRight(ansi.Truncate(l, x, ""), x) + b + ansi.TruncateLeft(l, x+bw, "")
	}
}

// dropKey handles a key while the list is open: arrows choose, Enter
// shows the tab, Esc closes the list.
func (m *Model) dropKey(msg tea.KeyMsg) {
	d := m.drop
	d.rows = m.groupMembers(d.key)
	if len(d.rows) == 0 {
		m.drop = nil
		return
	}
	switch msg.String() {
	case "up", "k", "shift+tab":
		d.cursor = max(0, d.cursor-1)
	case "down", "j", "tab":
		d.cursor = min(len(d.rows)-1, d.cursor+1)
	case "enter", " ":
		m.drop = nil
		if d.cursor < len(d.rows) && d.rows[d.cursor] <= len(m.tabs) {
			m.switchTab(d.rows[d.cursor])
		}
	default:
		m.drop = nil // Esc and any other key close it
	}
}

// dropMouse handles the mouse while the list is open: a click on a tab
// shows it, a click elsewhere closes the list; it reports whether the
// event was used.
func (m *Model) dropMouse(msg tea.MouseMsg) bool {
	d := m.drop
	bx, by, bw, bh := d.box[0], d.box[1], d.box[2], d.box[3]
	inside := msg.X >= bx && msg.X < bx+bw && msg.Y >= by && msg.Y < by+bh
	if msg.Action == tea.MouseActionMotion && inside {
		if i := msg.Y - by - 1; i >= 0 && i < len(d.rows) {
			d.cursor = i
		}
		return true
	}
	if msg.Action != tea.MouseActionPress {
		return inside
	}
	m.drop = nil
	if !inside {
		return false // the click acts where it is
	}
	if i := msg.Y - by - 1; i >= 0 && i < len(d.rows) && d.rows[i] <= len(m.tabs) {
		m.switchTab(d.rows[i])
	}
	return true
}
