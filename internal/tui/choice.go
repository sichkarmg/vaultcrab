// SPDX-License-Identifier: MIT

package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// choiceModal asks a question with several answers in a row of buttons;
// the last answer is the one of Esc.
type choiceModal struct {
	text   string
	labels []string
	pick   func(m *Model, i int) tea.Cmd
	focus  int
	spans  [][2]int
	row    int
}

func newChoice(text string, labels []string, pick func(m *Model, i int) tea.Cmd) *choiceModal {
	return &choiceModal{text: text, labels: labels, pick: pick}
}

func (c *choiceModal) choose(m *Model, i int) tea.Cmd {
	m.modal = nil
	return c.pick(m, i)
}

func (c *choiceModal) update(m *Model, msg tea.Msg) tea.Cmd {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return nil
	}
	n := len(c.labels)
	switch k.String() {
	case "left", "shift+tab", "h":
		c.focus = (c.focus + n - 1) % n
	case "right", "tab", "l":
		c.focus = (c.focus + 1) % n
	case "enter", " ":
		return c.choose(m, c.focus)
	case "esc", "q", "n":
		return c.choose(m, n-1)
	}
	return nil
}

func (c *choiceModal) mouse(m *Model, msg tea.MouseMsg, x, y int) tea.Cmd {
	if msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft || y != c.row {
		return nil
	}
	if i := spanAt(c.spans, x-boxPadX); i >= 0 {
		return c.choose(m, i)
	}
	return nil
}

func (c *choiceModal) view(m *Model, w, h int) []string {
	var btn string
	btn, c.spans = buttonRow(c.labels, c.focus)
	body := c.text + "\n\n" + btn + "\n\n" + stDim.Render("Enter: choose · Esc: cancel · ←/→: move · or click")
	c.row = boxPadY + strings.Count(c.text, "\n") + 2 // no title
	return m.box("", body, w)
}
