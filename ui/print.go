package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/jjmrocha/go-algo/fn"

	"github.com/jjmrocha/ai-chat/chat"
)

func (m model) emit() (tea.Model, tea.Cmd) {
	if m.printing {
		return m, nil
	}

	blocks, next := m.pending()
	m.cursor = next
	if len(blocks) > 0 {
		m.printing = true
		return m, printLines(blocks, printedMsg{})
	}

	if m.stopping {
		m.quitting = true
		return m, tea.Quit
	}
	return m, nil
}

func (m model) pending() ([]string, chat.Cursor) {
	if !m.ready {
		return nil, m.cursor
	}

	lines, next := m.core.Next(m.cursor)
	return fn.Map(lines, func(ln chat.Line) string {
		return "\n" + ansi.Wrap(m.renderBlock(ln), m.width, "")
	}), next
}

func printLines(lines []string, done tea.Msg) tea.Cmd {
	cmds := fn.Map(lines, func(line string) tea.Cmd { return tea.Println(line) })
	cmds = append(cmds, func() tea.Msg { return done })
	return tea.Sequence(cmds...)
}
