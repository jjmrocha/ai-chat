package ui

import (
	"strconv"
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

	return tea.NewView(content)
}

func (m model) liveRegion(p chat.Progress) string {
	top := "\n" + m.thinkingLine(p) + "\n"
	if m.completer.open() {
		top = m.completionView()
	}
	return lipgloss.JoinVertical(lipgloss.Left,
		top,
		m.titleBar(),
		m.input.View(),
		m.styles.headerName.Render(m.rule()),
		m.styles.footer.Render(m.core.StatusText()),
	)
}

func (m model) rule() string { return strings.Repeat("─", m.width) }

func (m model) titleBar() string {
	name := m.core.Name()
	if name == "" {
		return m.styles.headerName.Render(m.rule())
	}
	label := " " + name + " "
	left := 5
	right := max(0, m.width-left-lipgloss.Width(label))
	l := m.styles.headerName.Render(strings.Repeat("─", left))
	r := m.styles.headerName.Render(strings.Repeat("─", right))
	return l + m.styles.headerName.Render(label) + r
}

func (m model) thinkingLine(p chat.Progress) string {
	if p.Stage == chat.Idle {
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
		return fitBefore(toolLabel(p), " · "+elapsed, width)
	case chat.RunningCommand:
		return fitBefore("Waiting for "+oneLine(p.Detail), " · "+elapsed, width)
	default:
		return "Thinking for " + elapsed
	}
}

func toolLabel(p chat.Progress) string {
	if p.ToolCalls > 1 {
		return "Running " + strconv.Itoa(p.ToolCalls) + " tool requests in parallel"
	}
	return oneLine(p.Detail)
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

func placeholder(p chat.Progress) string {
	if p.Queued {
		return queuedPlaceholder
	}
	return idlePlaceholder
}
