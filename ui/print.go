package ui

import (
	"fmt"
	"io"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/jjmrocha/go-algo/fn"

	"github.com/jjmrocha/ai-chat/chat"
)

func (m model) emit() (tea.Model, tea.Cmd) {
	if m.printing {
		return m, nil
	}

	blocks, next := m.pending()
	if len(blocks) == 0 {
		return m, nil
	}
	m.cursor = next
	m.printing = true

	return m, printLines(m.chunksThatFit(blocks), printedMsg{})
}

// printBacklog writes the transcript the core already holds straight to w,
// before the program starts. Printing it through tea.Println instead would
// misplace it: until the first frame is flushed, the renderer still believes
// the live region spans the whole terminal.
func (m model) printBacklog(w io.Writer, width, height int) model {
	if width <= 0 || height <= 0 {
		return m
	}

	m.setSize(width, height)
	blocks, next := m.pending()
	for _, b := range blocks {
		_, _ = fmt.Fprintln(w, b)
	}
	m.cursor = next

	return m
}

func (m model) chunksThatFit(blocks []string) []string {
	limit := m.printLimit()
	var chunks []string
	for _, b := range blocks {
		chunks = append(chunks, chunkBlock(b, limit)...)
	}
	return chunks
}

func printLines(lines []string, done tea.Msg) tea.Cmd {
	cmds := fn.Map(lines, func(line string) tea.Cmd { return tea.Println(line) })
	cmds = append(cmds, func() tea.Msg { return done })
	return tea.Sequence(cmds...)
}

// printWidth is one column short of the terminal so that no printed line ever
// fills it exactly: bubbletea's insertAbove counts a full-width line as two
// rows, scrolls one line too far and then paints over live content.
func (m model) printWidth() int { return max(m.width-1, 0) }

func (m model) printLimit() int {
	if m.height == 0 {
		return 0
	}

	return max(m.height-lipgloss.Height(m.liveRegion(m.core.Progress())), 1)
}

func chunkBlock(block string, limit int) []string {
	lines := strings.Split(block, "\n")
	if limit <= 0 || len(lines) <= limit {
		return []string{block}
	}

	chunks := make([]string, 0, (len(lines)+limit-1)/limit)
	for len(lines) > limit {
		chunks = append(chunks, strings.Join(lines[:limit], "\n"))
		lines = lines[limit:]
	}

	return append(chunks, strings.Join(lines, "\n"))
}

func (m model) pending() ([]string, chat.Cursor) {
	lines, next := m.core.Next(m.cursor)
	return fn.Map(lines, func(ln chat.Line) string {
		return "\n" + ansi.Wrap(m.renderBlock(ln), m.printWidth(), "")
	}), next
}
