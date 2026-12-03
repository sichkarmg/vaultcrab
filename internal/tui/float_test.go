// SPDX-License-Identifier: MIT

package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/sichkarmg/vaultcrab/internal/core"
)

// zoomSplit opens a tab of the first host split in two (120x30 window, body
// 120x28) and returns it.
func zoomSplit(t *testing.T, m *Model) *tab {
	t.Helper()
	m.opt.Keys = map[string]string{core.ActSplitRight: "|", core.ActZoom: "z"}
	m.keymap = map[string]string{}
	for a, k := range m.opt.Keys {
		m.keymap[k] = a
	}
	keys(m, "/", "a", "l", "p", "h", "a", "enter", "enter")
	keys(m, "ctrl+b", "|")
	keys(m, "enter")
	tb := m.curTab()
	if tb.ws.Len() != 2 {
		t.Fatalf("panes %d", tb.ws.Len())
	}
	return tb
}

// With ui.zoom_margin the zoomed pane floats in a frame over the other
// panes, 5 columns and 3 rows from the edges; the same key or a click
// beside it puts it back in its place.
func TestFloatingZoom(t *testing.T) {
	m, _ := newTestModel(t, false)
	m.opt.Appearance.ZoomMargin = 5
	tb := zoomSplit(t, m)
	s := tb.focused()
	w0, h0 := s.Term.Size()

	keys(m, "ctrl+b", "z")
	f, ok := tb.ws.Floating()
	if !ok || f != (core.Rect{X: 5, Y: 3, W: 110, H: 22}) {
		t.Fatalf("floating %v %+v", ok, f)
	}
	if w, h := s.Term.Size(); w != 108 || h != 20 {
		t.Fatalf("term %dx%d", w, h)
	}
	view := m.View()
	checkFrame(t, view, 120, 30)
	lines := strings.Split(ansi.Strip(view), "\n")
	top := lines[1+3] // the tab bar, then body row 3
	if !strings.HasPrefix(ansi.Cut(top, 5, 120), "╭") || !strings.Contains(top, "alpha") {
		t.Fatalf("frame top %q", top)
	}
	if !strings.Contains(lines[1+3+21], "ctrl+b z: back") {
		t.Fatalf("frame bottom %q", lines[1+3+21])
	}
	if !strings.Contains(lines[1], "alpha") { // the other pane stays behind
		t.Fatalf("background %q", lines[1])
	}

	keys(m, "ctrl+b", "z")
	if _, ok := tb.ws.Floating(); ok || tb.ws.Zoomed() {
		t.Fatal("still zoomed")
	}
	if w, h := s.Term.Size(); w != w0 || h != h0 {
		t.Fatalf("term %dx%d, want %dx%d", w, h, w0, h0)
	}

	// a click beside the window puts it back
	keys(m, "ctrl+b", "z")
	m.Update(tea.MouseMsg{X: 1, Y: 10, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if tb.ws.Zoomed() {
		t.Fatal("zoomed after a click beside the window")
	}
	// a click inside keeps it
	keys(m, "ctrl+b", "z")
	m.Update(tea.MouseMsg{X: 60, Y: 12, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m.Update(tea.MouseMsg{X: 60, Y: 12, Action: tea.MouseActionRelease})
	if _, ok := tb.ws.Floating(); !ok {
		t.Fatal("unzoomed by a click inside")
	}
}

// Without a margin the zoomed pane fills the tab, as before.
func TestFullZoom(t *testing.T) {
	m, _ := newTestModel(t, false)
	m.opt.Appearance.ZoomMargin = 0
	tb := zoomSplit(t, m)
	keys(m, "ctrl+b", "z")
	if _, ok := tb.ws.Floating(); ok || !tb.ws.Zoomed() {
		t.Fatal("not zoomed to the full size")
	}
	if w, h := tb.focused().Term.Size(); w != 120 || h != 28 {
		t.Fatalf("term %dx%d", w, h)
	}
	checkFrame(t, m.View(), 120, 30)
}

// The ⊞ in a pane header zooms that pane; the ⊟ in the frame of the
// floating window puts it back.
func TestZoomButtons(t *testing.T) {
	m, _ := newTestModel(t, false)
	m.opt.Appearance.ZoomMargin = 5
	tb := zoomSplit(t, m)
	m.View()
	left := tb.ws.Panes()[0]
	pr := tb.ws.Geometry().Panes[left]
	r := m.bodyRect()
	bw, zw := ansi.StringWidth(m.paneCloseButton()), ansi.StringWidth(m.zoomButton())
	x := pr.X + pr.W - bw - zw + 1 // on ⊞
	if got := tb.paneButtonAt(m, left, x, pr.Y); got != "zoom" {
		t.Fatalf("button at %d: %q", x, got)
	}
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	if !strings.Contains(lines[r.y+pr.Y], "⊞") {
		t.Fatalf("header %q", lines[r.y+pr.Y])
	}
	m.Update(tea.MouseMsg{X: r.x + x, Y: r.y + pr.Y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	f, ok := tb.ws.Floating()
	if !ok || tb.ws.Focused() != left {
		t.Fatalf("not zoomed: floating %v focused %d", ok, tb.ws.Focused())
	}
	view := m.View()
	checkFrame(t, view, 120, 30)
	lines = strings.Split(ansi.Strip(view), "\n")
	top := ansi.Cut(lines[r.y+f.Y], r.x+f.X, r.x+f.X+f.W)
	if !strings.HasSuffix(top, "⊟ ─╮") || !strings.Contains(top, "alpha") {
		t.Fatalf("frame top %q", top)
	}
	// a click inside the window but off the button keeps it
	m.Update(tea.MouseMsg{X: r.x + f.X + 2, Y: r.y + f.Y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if !tb.ws.Zoomed() {
		t.Fatal("unzoomed by a click on the title")
	}
	bx := f.X + f.W - ansi.StringWidth(m.unzoomButton()) - 1 // on ⊟
	m.Update(tea.MouseMsg{X: r.x + bx, Y: r.y + f.Y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if tb.ws.Zoomed() {
		t.Fatal("still zoomed after a click on ⊟")
	}
}
