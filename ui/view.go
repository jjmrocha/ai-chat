package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/ai-chat/internal/format"
)

const (
	idlePlaceholder   = "Send a message…  (/help for commands)"
	queuedPlaceholder = "(queued)"
)

func (m model) View() tea.View {
	if m.quitting {
		return tea.NewView("")
	}

	content := "Initializing…"
	if m.ready {
		p := m.core.Progress()
		m.input.Placeholder = placeholder(p)
		content = m.liveRegion(p)
	}

	v := tea.NewView(content)
	v.AltScreen = false
	v.MouseMode = tea.MouseModeNone
	return v
}

func (m model) liveRegion(p chat.Progress) string {
	top := "\n" + m.thinkingLine(p) + "\n" + m.subagentLine(p)
	if m.completer.open() {
		top = m.completionView()
	}
	return lipgloss.JoinVertical(lipgloss.Left,
		top,
		m.titleBar,
		m.input.View(),
		m.styles.headerName.Render(m.hrule),
		m.styles.footer.Render(m.core.StatusText()),
	)
}

func (m *model) rebuildRules() {
	m.hrule = strings.Repeat("─", m.width)
	m.printRule = strings.Repeat("─", m.printWidth())
	m.titleBar = m.renderTitleBar()
}

func (m model) renderTitleBar() string {
	name := m.core.Name()
	if name == "" {
		return m.styles.headerName.Render(m.hrule)
	}
	label := " " + name + " "
	left := 5
	right := max(0, m.width-left-lipgloss.Width(label))
	l := m.styles.headerName.Render(strings.Repeat("─", left))
	r := m.styles.headerName.Render(strings.Repeat("─", right))
	return l + m.styles.headerName.Render(label) + r
}

func (m model) thinkingLine(p chat.Progress) string {
	if !m.thinking {
		return ""
	}
	spin := m.spinner.View()
	room := m.width - lipgloss.Width(spin) - 1
	return spin + m.styles.footer.Render(" "+thinkingLabel(p, room))
}

func thinkingLabel(p chat.Progress, width int) string {
	elapsed := format.Duration(p.Elapsed)
	switch p.Stage {
	case chat.Cancelling:
		return "Cancelling…"
	case chat.RunningTool:
		return fitBefore(oneLine(p.Detail), " · "+elapsed, width)
	case chat.RunningCommand:
		return fitBefore("Waiting for "+oneLine(p.Detail), " · "+elapsed, width)
	default:
		return "Thinking for " + elapsed
	}
}

func oneLine(s string) string {
	head, _, more := strings.Cut(s, "\n")
	if more {
		return head + "…"
	}
	return head
}

func fitBefore(text, suffix string, width int) string {
	return ansi.Truncate(text, max(width-ansi.StringWidth(suffix), 0), "…") + suffix
}

func (m model) subagentLine(p chat.Progress) string {
	if p.Subagent == "" {
		return ""
	}
	indent := strings.Repeat(" ", lipgloss.Width(m.spinner.View())+1)
	return ansi.Truncate(m.styles.footer.Render(indent+p.Subagent), m.width, "…")
}

func placeholder(p chat.Progress) string {
	if p.Queued {
		return queuedPlaceholder
	}
	return idlePlaceholder
}
