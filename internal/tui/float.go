// SPDX-License-Identifier: MIT

package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/sichkarmg/vaultcrab/internal/core"
)

// zoomMargin returns the free columns and rows around a zoomed pane of a
// split tab (ui.zoom_margin; half as many rows: a cell is about twice as
// high as wide).
func (m *Model) zoomMargin() (int, int) {
	c := m.opt.Appearance.ZoomMargin
	return c, (c + 1) / 2
}

// floatLines renders the zoomed pane floating in frame f (centered by
// overlay): a border with the title of the session at the top and the key
// that puts it back at the bottom.
func (t *tab) floatLines(m *Model, f core.Rect) []string {
	id := t.ws.Focused()
	s := t.ws.Session(id)
	tr, _ := t.ws.TermRect(id)
	b := m.g.border
	edge := func(left, line, right, label string) string {
		inner := f.W - 2
		label = ansi.Truncate(label, max(inner-2, 0), m.g.ell)
		fill := max(inner-ansi.StringWidth(label)-1, 0)
		if label == "" {
			return stBorderFocus.Render(left + strings.Repeat(line, inner) + right)
		}
		return stBorderFocus.Render(left+line) + label + stBorderFocus.Render(strings.Repeat(line, fill)+right)
	}
	title := m.sessionIcon(s) + " " + stTabActive.Render(" "+sessionTitle(s, m.g)+" ") + " " + stDim.Render(s.Host.Target()) + " "
	back := ""
	if k := m.opt.Keys[core.ActZoom]; k != "" {
		back = stDim.Render(" " + m.opt.Prefix + " " + k + ": back ")
	}
	out := make([]string, 0, f.H)
	top := edge(b.TopLeft, b.Top, b.TopRight, title)
	if btn := m.unzoomButton(); f.W >= ansi.StringWidth(btn)+8 {
		// the button that puts the pane back, near the right corner
		bw := ansi.StringWidth(btn)
		top = edge(b.TopLeft, b.Top, "", ansi.Truncate(title, max(f.W-bw-6, 0), m.g.ell))
		top = ansi.Truncate(top, f.W-bw-2, "") + stKey.Render(btn) + stBorderFocus.Render(b.Top+b.TopRight)
	}
	out = append(out, top)
	side := stBorderFocus.Render(b.Left)
	for _, l := range s.Term.Render(tr.W, tr.H, core.RenderOpts{Cursor: !t.history[id]}) {
		out = append(out, side+padRight(l, tr.W)+stBorderFocus.Render(b.Right))
	}
	for len(out) < f.H-1 {
		out = append(out, side+strings.Repeat(" ", tr.W)+stBorderFocus.Render(b.Right))
	}
	return append(out, edge(b.BottomLeft, b.Bottom, b.BottomRight, back))
}

// unzoomButton is drawn in the top border of the floating zoomed pane: a
// click puts the pane back in its place.
func (m *Model) unzoomButton() string { return " " + m.g.zoomOut + " " }

// zoomButton is drawn in a pane header before its close button: a click
// zooms the pane.
func (m *Model) zoomButton() string { return " " + m.g.zoomIn + " " }

// onUnzoomButton reports whether (x, y) of the tab body is the button in
// the frame of the floating zoomed pane.
func (t *tab) onUnzoomButton(m *Model, x, y int) bool {
	f, ok := t.ws.Floating()
	bw := ansi.StringWidth(m.unzoomButton())
	if !ok || f.W < bw+8 || y != f.Y {
		return false
	}
	x0 := f.X + f.W - bw - 2
	return x >= x0 && x < x0+bw
}
