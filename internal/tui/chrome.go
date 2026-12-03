// SPDX-License-Identifier: MIT

package tui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/sichkarmg/vaultcrab/internal/core"
)

var (
	stTabActive   = lipgloss.NewStyle().Bold(true).Reverse(true)
	stTabInactive = lipgloss.NewStyle()
	stTabBar      = lipgloss.NewStyle().Faint(true)
	stStatus      = lipgloss.NewStyle().Reverse(true)
	stStatusErr   = lipgloss.NewStyle().Reverse(true).Foreground(lipgloss.Color("1"))
	stDim         = lipgloss.NewStyle().Faint(true)
	stBold        = lipgloss.NewStyle().Bold(true)
	stSelected    = lipgloss.NewStyle().Reverse(true)
	stGroup       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("4"))
	stOrg         = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("5"))
	stErr         = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	stOK          = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	stWarn        = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	stActivity    = lipgloss.NewStyle().Foreground(lipgloss.Color("12")) // new output in a hidden tab
	stBorder      = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	stBorderFocus = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	stKey         = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	stQuit        = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("1"))
)

// sessionIcon returns the state icon of a session.
func (m *Model) sessionIcon(s *core.Session) string {
	if s.Exited() {
		return m.opt.Icons.Get(core.IconIdle) // finished cleanly
	}
	st, _ := s.State()
	return m.stateIcon(st)
}

// barItem is an entry of the tab bar: the host list, a session tab, or a
// tab of a group of the tabs of one host (the lead tab in full, the others
// as chips after it).
type barItem struct {
	label  string
	tab    int    // the tab (0 = host list)
	group  string // the host of a grouped tab ("" = a plain tab)
	status [2]int // the x range (relative) of the state icon and number
	close  [2]int // the x range (relative) of the close button ([0 0] = none)
	joined bool   // no separator after it (inside a group)
	menu   [2]int // the x range (relative) of ▾N that opens the list of its group
	folder bool   // the folder line of a group in a tab column (a click opens / closes it)
}

// groupKey groups tabs: the host of the focused pane.
func (t *tab) groupKey() string { return t.focused().Host.ID }

// tabItems returns the entries of the tab bar (index 0 = host list).
// With ui.tab_fit the titles are cut at the widest common length with
// which all tabs fit the bar (down to none: the number, the pane count and
// the group stay).
func (m *Model) tabItems() []barItem {
	if !m.opt.Appearance.TabFit {
		return m.barItems(m.tabWidth())
	}
	fits := func(items []barItem) bool {
		w := 0
		for _, it := range items {
			w += ansi.StringWidth(it.label)
			if !it.joined {
				w++ // separator
			}
		}
		return w <= m.tabsWidth()
	}
	full := m.barItems(core.MaxTabWidth)
	if fits(full) {
		return full
	}
	lo, hi := 0, core.MaxTabWidth // the answer is in [lo, hi)
	for lo+1 < hi {
		mid := (lo + hi) / 2
		if fits(m.barItems(mid)) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return m.barItems(lo)
}

// barItems returns the entries of the tab bar with titles of at most
// titleW columns.
func (m *Model) barItems(titleW int) []barItem {
	hosts := fmt.Sprintf(" 0:%s ", "Hosts")
	if m.parked != nil {
		mark := m.ascii("✎") // a dialog waits there
		if _, ok := m.parked.(*jumpPicker); ok {
			mark = m.g.jump
		}
		hosts = " 0:Hosts " + mark + " "
	}
	st := stTabInactive
	if m.active == 0 {
		st = stTabActive
	}
	items := []barItem{{label: st.Render(hosts), tab: 0}}
	count := map[string]int{}
	if m.opt.Appearance.GroupTabs {
		for i, t := range m.tabs {
			if !m.inMenu(i + 1) {
				count[t.groupKey()]++
			}
		}
	}
	seen := map[string]bool{}
	for i, t := range m.tabs {
		if m.inMenu(i + 1) {
			continue
		}
		k := t.groupKey()
		if count[k] < 2 {
			items = append(items, m.tabItem(i+1, titleW))
			continue
		}
		if seen[k] {
			continue
		}
		seen[k] = true
		var members []int
		for j, u := range m.tabs {
			if u.groupKey() == k && !m.inMenu(j+1) {
				members = append(members, j+1)
			}
		}
		// the lead tab in full (its number first: a click on it acts as on
		// any tab), then the other tabs of the group by state and number:
		// 4:web-01 ●5 ●6 — a click on one makes it the active lead
		lead := members[0]
		if slices.Contains(members, m.active) {
			lead = m.active
		} else if l := m.groupLead[k]; l != nil {
			for _, n := range members {
				if m.tabs[n-1] == l {
					lead = n
				}
			}
		}
		if m.opt.Appearance.GroupStyle == "menu" {
			items = append(items, m.groupEntry(k, members, lead, titleW)...)
			continue
		}
		it := m.tabItem(lead, titleW)
		it.group, it.joined = k, true
		items = append(items, it)
		var rest []int
		for _, n := range members {
			if n != lead {
				rest = append(rest, n)
			}
		}
		for i, n := range rest {
			c := m.tabChip(n)
			c.group = k
			c.joined = i < len(rest)-1
			items = append(items, c)
		}
	}
	return items
}

// tabItem renders the entry of tab n (1-based) with a title of at most
// titleW columns (0: the number only); the pane count is never cut.
func (m *Model) tabItem(n int, titleW int) barItem {
	t := m.tabs[n-1]
	active := n == m.active
	title, panes := t.titleParts(m.g)
	if !m.opt.Appearance.TabFit {
		titleW = max(1, titleW-ansi.StringWidth(panes))
	}
	if ansi.StringWidth(title) > titleW {
		title = ansi.Truncate(title, titleW, m.g.ell)
	}
	colon := ":"
	if title == "" {
		colon = "" // only the number is left
	}
	title += panes
	zoom := ""
	if t.zoomed() {
		zoom = m.opt.Icons.Get(core.IconZoom)
	}
	if t.parked != nil {
		zoom += " " + m.ascii("✎") // the paste dialog waits there
	}
	base := stTabInactive
	if active {
		base = stTabActive
	}
	num := strconv.Itoa(n)
	it := barItem{tab: n}
	var head string
	if m.opt.Appearance.TabStatus == "color" {
		// the number in the state color instead of an icon
		ns := base
		if c, ok := t.stateColor(active); ok {
			ns = base.Foreground(c)
		}
		head = base.Render(" ") + ns.Render(num) + base.Render(colon)
	} else {
		// the state icon first, outside the highlight of the active tab
		head = " " + t.icon(m, active) + base.Render(" "+num+colon)
	}
	it.status = [2]int{0, ansi.StringWidth(head)}
	ts := base
	if c := m.sessionColor(&t.focused().Host); c != "" {
		ts = labelStyle(c, active)
	}
	label := head + ts.Render(title+zoom) + base.Render(" ")
	if active && m.opt.Appearance.TabCloseButton {
		x := ansi.StringWidth(label)
		btn := m.ascii("✕")
		label += stQuit.Render(btn) + " "
		it.close = [2]int{x, x + ansi.StringWidth(btn) + 1}
	}
	it.label = label
	return it
}

// tabChip is a tab of a group after its lead: its state and number only
// (the name is in the lead), e.g. ●5, or ‹5 in the number color in the
// color mode. A click shows it (it becomes the lead); with
// ui.tab_status_close a click on the state icon closes it.
func (m *Model) tabChip(n int) barItem {
	t := m.tabs[n-1]
	base := stTabInactive
	num := strconv.Itoa(n)
	it := barItem{tab: n}
	if m.opt.Appearance.TabStatus == "color" {
		ns := base
		if c, ok := t.stateColor(false); ok {
			ns = base.Foreground(c)
		}
		it.label = base.Render(m.g.more) + ns.Render(num) + base.Render(" ")
		return it
	}
	icon := t.icon(m, false)
	it.label = icon + base.Render(num+" ")
	it.status = [2]int{0, ansi.StringWidth(icon)}
	return it
}

// tabLabels returns the rendered labels of the tab bar entries.
func (m *Model) tabLabels() []string {
	var out []string
	for _, it := range m.tabItems() {
		out = append(out, it.label)
	}
	return out
}

// tabWidth is the longest tab title (Settings → Tab width, ui.tab_width).
func (m *Model) tabWidth() int {
	if w := m.opt.Appearance.TabWidth; w > 0 {
		return w
	}
	return core.DefaultTabWidth
}

// quitButton is the close button at the right end of the tab bar.
func (m *Model) quitButton() string { return " " + m.opt.Icons.Get(core.IconQuit) + " " }

// tabsWidth is the width of the tab bar without the settings and close
// buttons.
func (m *Model) tabsWidth() int {
	return max(0, m.w-m.buttonsWidth())
}

// logButton opens the event log; shown while the log is on.
func (m *Model) logButton() string {
	if !m.svc.LogEnabled() {
		return ""
	}
	return " " + m.opt.Icons.Get(core.IconLog) + " "
}

// buttonsWidth is the width of the log (if shown), settings and close
// buttons at the right end of the tab bar, each after a separator.
func (m *Model) buttonsWidth() int {
	w := 2*ansi.StringWidth(m.g.v) + ansi.StringWidth(m.settingsButton()) + ansi.StringWidth(m.quitButton())
	if jb, _ := m.menuButton(); jb != "" {
		w += ansi.StringWidth(m.g.v) + ansi.StringWidth(jb)
	}
	if tb, _ := m.tunnelButton(); tb != "" {
		w += ansi.StringWidth(m.g.v) + ansi.StringWidth(tb)
	}
	if lb := m.logButton(); lb != "" {
		w += ansi.StringWidth(m.g.v) + ansi.StringWidth(lb)
	}
	return w
}

// buttonAt names the tab bar button at column x (x >= tabsWidth):
// "sessions", "tunnels", "log", "settings" or "quit"; the separator before a button
// belongs to it.
func (m *Model) buttonAt(x int) string { return m.buttonFrom(m.tabsWidth(), x) }

// buttonFrom names the button at column x of the buttons drawn from x0.
func (m *Model) buttonFrom(x0, x int) string {
	sep := ansi.StringWidth(m.g.v)
	if jb, _ := m.menuButton(); jb != "" {
		if x < x0+sep+ansi.StringWidth(jb) {
			return "sessions"
		}
		x0 += sep + ansi.StringWidth(jb)
	}
	if tb, _ := m.tunnelButton(); tb != "" {
		if x < x0+sep+ansi.StringWidth(tb) {
			return "tunnels"
		}
		x0 += sep + ansi.StringWidth(tb)
	}
	if lb := m.logButton(); lb != "" {
		if x < x0+sep+ansi.StringWidth(lb) {
			return "log"
		}
		x0 += sep + ansi.StringWidth(lb)
	}
	if x < x0+sep+ansi.StringWidth(m.settingsButton()) {
		return "settings"
	}
	return "quit"
}

// tabSpans returns the x ranges of tab labels as displayed (starts[i] < 0:
// scrolled out). The host list tab (0) always stays at the left; the
// session tabs after it scroll, first being the first one shown (a ‹ marks
// hidden ones).
func (m *Model) tabSpans() (labels []string, starts []int, first int) {
	items := m.tabItems()
	labels = make([]string, len(items))
	activeItem := 0
	for i, it := range items {
		labels[i] = it.label
		if it.tab == m.active && (m.active == 0) == (i == 0) {
			activeItem = i
		}
	}
	widths := make([]int, len(labels))
	for i, l := range labels {
		widths[i] = ansi.StringWidth(l)
		if !items[i].joined {
			widths[i]++ // separator
		}
	}
	more := ansi.StringWidth(m.g.more)
	// Scroll so the active tab fits.
	first = 1
	for first < activeItem {
		x := widths[0]
		if first > 1 {
			x += more
		}
		for i := first; i <= activeItem; i++ {
			x += widths[i]
		}
		if x <= m.tabsWidth() {
			break
		}
		first++
	}
	starts = make([]int, len(labels))
	x := 0
	for i := range labels {
		switch {
		case i == 0:
		case i < first:
			starts[i] = -1
			continue
		case i == first && first > 1:
			x += more
		}
		starts[i] = x
		x += widths[i]
	}
	return labels, starts, first
}

func (m *Model) tabBar() string {
	labels, starts, first := m.tabSpans()
	items := m.tabItems()
	var b strings.Builder
	for i, l := range labels {
		if starts[i] < 0 {
			continue
		}
		if starts[i] >= m.tabsWidth() {
			break
		}
		if i == first && first > 1 {
			b.WriteString(m.g.more)
		}
		b.WriteString(l)
		if !items[i].joined {
			b.WriteString(stTabBar.Render(m.g.v))
		}
	}
	return padRight(b.String(), m.tabsWidth()) + m.barButtons()
}

// barButtons renders the buttons of the tab bar, each after a separator
// (buttonsWidth wide).
func (m *Model) barButtons() string {
	sep := stTabBar.Render(m.g.v)
	out := ""
	if jb, st := m.menuButton(); jb != "" {
		out = sep + st.Render(jb)
	}
	if tb, st := m.tunnelButton(); tb != "" {
		out += sep + st.Render(tb)
	}
	if lb := m.logButton(); lb != "" {
		out += sep + stKey.Render(lb)
	}
	return out + sep + stKey.Render(m.settingsButton()) + sep + stQuit.Render(m.quitButton())
}

// tabAt returns the tab at column x of the tab bar (0 = host list), or -1;
// a collapsed group gives the tab it shows.
func (m *Model) tabAt(x int) int {
	if it, _, ok := m.itemAt(x); ok {
		return it.tab
	}
	return -1
}

// itemAt returns the tab bar entry at column x and x relative to it.
func (m *Model) itemAt(x int) (barItem, int, bool) {
	labels, starts, _ := m.tabSpans()
	items := m.tabItems()
	for i := range labels {
		if starts[i] < 0 || i >= len(items) {
			continue
		}
		if x >= starts[i] && x < starts[i]+ansi.StringWidth(labels[i]) {
			return items[i], x - starts[i], true
		}
	}
	return barItem{}, 0, false
}

// tabBarY is the row of the tab bar (-1: the tabs are a column).
func (m *Model) tabBarY() int {
	switch {
	case m.sideTabs():
		return -1
	case m.tabsBottom():
		return m.h - 1
	}
	return 0
}

func (m *Model) statusY() int {
	if m.tabsBottom() && !m.sideTabs() {
		return m.h - 2
	}
	return m.h - 1
}

// vaultStatus renders the vault state for the status bar; several vaults
// are listed each with its state icon (and the state when it is not online).
func (m *Model) vaultStatus() string {
	if vs := m.svc.Vaults(); len(vs) > 1 {
		ic := m.opt.Icons
		var parts []string
		for _, v := range vs {
			s := v.Label()
			switch {
			case v.State == core.Online && v.SyncErr != nil:
				s = ic.Get(core.IconCached) + " " + s + " (server unreachable, local copy)"
			case v.State == core.Crashed:
				s = ic.Get(core.IconSyncing) + " " + s + " restarting bw serve…"
			case v.State == core.Online:
				s = ic.Get(core.IconOnline) + " " + s
			case v.State == core.Locked:
				s = ic.Get(core.IconLocked) + " " + s + " locked (u)"
			case v.State == core.NeedLogin:
				s = ic.Get(core.IconOffline) + " " + s + " not logged in (L)"
			case v.State == core.Starting || v.State == core.Syncing:
				s = ic.Get(core.IconSyncing) + " " + s + " " + v.State.String() + "…"
			default:
				s = ic.Get(core.IconOffline) + " " + s + " offline"
			}
			parts = append(parts, s)
		}
		return strings.Join(parts, " · ")
	}
	st := m.svc.Status()
	ic := m.opt.Icons
	var s string
	switch {
	case st.State == core.Starting:
		s = ic.Get(core.IconSyncing) + " starting bw…"
	case st.State == core.Syncing:
		s = ic.Get(core.IconSyncing) + " syncing…"
	case st.State == core.Crashed:
		s = ic.Get(core.IconSyncing) + " bw serve stopped, restarting…"
	case st.State == core.Online && st.SyncErr != nil:
		// Unlocked, but the server is unreachable (no network, VPN down):
		// bw's local copy is used (passwords included); the server is
		// checked again with a growing delay (s: now).
		s = ic.Get(core.IconCached) + " Offline: server unreachable, local copy"
		if !st.SyncedAt.IsZero() {
			s += ", synced " + st.SyncedAt.Format("02.01 15:04")
		}
	case st.State == core.Online:
		s = ic.Get(core.IconOnline) + " Online"
		if !st.SyncedAt.IsZero() {
			s += " " + st.SyncedAt.Format("15:04")
		}
	case st.State == core.Locked:
		s = ic.Get(core.IconLocked) + " Locked (u: unlock)"
	case st.State == core.NeedLogin:
		s = ic.Get(core.IconOffline) + " bw not logged in (L: login)"
	case st.State == core.Offline:
		s = ic.Get(core.IconOffline) + " bw serve unreachable (s: retry)"
	}
	if st.FromCache && st.State != core.Online {
		s += " · cache"
		if !st.SyncedAt.IsZero() {
			s += " " + st.SyncedAt.Format("02.01 15:04")
		}
	}
	return s
}

func (m *Model) statusBar() string {
	left := " " + m.vaultStatus() + " " + m.g.v + " "
	var mid string
	if t := m.curTab(); t != nil {
		mid = t.status(m)
	} else {
		mid = m.list.status()
	}
	right := ""
	switch {
	case m.prefix:
		right = " [" + m.opt.Prefix + "] "
	case m.debugButton() != "":
		right = m.debugButton()
	case m.opt.Version != "" && m.w >= 60:
		right = " Vaultcrab " + m.opt.Version + " "
	}
	style := stStatus
	if m.toast != "" && time.Now().Before(m.toastUntil) {
		mid = m.toast
		if m.toastErr {
			style = stStatusErr
		}
	}
	line := m.ascii(left + mid)
	// a config file that does not load: marked until it is fixed
	cfgErr := m.configError()
	if ansi.StringWidth(cfgErr)+ansi.StringWidth(right)+20 > m.w {
		cfgErr = ""
	}
	room := m.w - ansi.StringWidth(right) - ansi.StringWidth(cfgErr)
	line = padRight(ansi.Truncate(line, max(room, 0), m.g.ell), max(room, 0))
	if cfgErr == "" {
		return style.Render(padRight(line+right, m.w))
	}
	return style.Render(line) + stStatusErr.Render(cfgErr) + style.Render(right)
}

// ascii replaces the decorative punctuation used in UI texts when the icon
// set is ASCII.
func (m *Model) ascii(s string) string {
	if !m.opt.Icons.ASCII() {
		return s
	}
	return asciiPunct.Replace(s)
}

var asciiPunct = strings.NewReplacer("⇄", "<>", "●", "*", "◌", "o", "↻", "~", "○", "o", "·", "|", "…", "...", "—", "-", "↑", "^", "↓", "v", "←", "<", "→", ">", "⚠", "!", "✗", "x", "✕", "x", "▸", ">", "▾", "v", "✎", "*", "✓", "+")
