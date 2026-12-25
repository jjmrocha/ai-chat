package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jjmrocha/ai-chat/chat"
)

func TestEmitIsSuppressedWhilePrinting(t *testing.T) {
	// given
	core := &mockedChatCore{nextFunc: linesFrom([]chat.Line{{Kind: chat.Info, Text: "one"}})}
	m := sized(t, core, 80, 24)
	m.printing = true

	// when
	_, cmd := m.emit()

	// then
	assert.Nil(t, cmd)
}

func everyKind() []chat.Line {
	return []chat.Line{
		{Kind: chat.User, Text: strings.Repeat("typed ", 40)},
		{Kind: chat.Info, Text: strings.Repeat("noted ", 40)},
		{Kind: chat.Error, Text: "Error: " + strings.Repeat("why ", 40)},
		{
			Kind:   chat.Activity,
			Text:   `decision_yes_no(question="` + strings.Repeat("q", 180) + `")`,
			Detail: strings.Repeat("d", 150),
		},
		{Kind: chat.Reply, Text: strings.Repeat("word ", 200)},
		{Kind: chat.Telemetry, Text: "7 tool calls · 12.3s"},
	}
}

func widestLine(t *testing.T, block string) int {
	t.Helper()
	widest := 0
	for _, line := range strings.Split(block, "\n") {
		widest = max(widest, lipgloss.Width(line))
	}
	return widest
}

func TestPendingKeepsEveryBlockWithinTheTerminalWidth(t *testing.T) {
	for _, width := range []int{20, 40, 80, 120} {
		// given
		all := everyKind()
		core := &mockedChatCore{
			nextFunc: linesFrom(all),
		}
		m := sized(t, core, width, 24)

		// when
		blocks, _ := m.pending()

		// then
		require.Len(t, blocks, len(all))
		for i, block := range blocks {
			assert.LessOrEqual(t, widestLine(t, block), m.width,
				"width %d, block %d (%v) exceeds the terminal width", width, i, all[i].Kind)
		}
	}
}

func TestPendingNeverEmitsATab(t *testing.T) {
	// given
	code := "\t\tbuilder.WriteString(" + strings.Repeat("x", 30) + ")"
	all := []chat.Line{
		{Kind: chat.Reply, Text: "Fix:\n\n```go\nfunc f() {\n" + code + "\n}\n```"},
		{Kind: chat.Activity, Text: "shell_run()", Detail: "a\tb"},
		{Kind: chat.Info, Text: "a\tb"},
	}
	core := &mockedChatCore{
		nextFunc: linesFrom(all),
	}
	m := sized(t, core, 60, 24)

	// when
	blocks, _ := m.pending()

	// then
	require.Len(t, blocks, len(all))
	for i, block := range blocks {
		assert.NotContains(t, block, "\t",
			"block %d (%v) has a tab, which the terminal widens past the measured width", i, all[i].Kind)
	}
}

func TestPendingKeepsTheTurnSeparatorOnTheTelemetryBlock(t *testing.T) {
	// given
	all := []chat.Line{{Kind: chat.Telemetry, Text: "7 tool calls · 12.3s"}}
	core := &mockedChatCore{
		nextFunc: linesFrom(all),
	}
	m := sized(t, core, 80, 24)

	// when
	blocks, _ := m.pending()

	// then
	require.Len(t, blocks, 1)
	lines := strings.Split(blocks[0], "\n")
	require.Len(t, lines, 3, "the rule must fit one line, with no orphan wrapped onto the next")
	assert.Equal(t, m.width, lipgloss.Width(lines[1]))
	assert.Contains(t, lines[1], "─")
	assert.Contains(t, lines[2], "7 tool calls · 12.3s")
}

func TestLinesAreHeldUntilTheTerminalSizeIsKnown(t *testing.T) {
	// given
	core := &mockedChatCore{nextFunc: linesFrom([]chat.Line{{Kind: chat.Info, Text: "one"}})}
	var m tea.Model = newModel(core)

	// when
	m, before := m.Update(refreshMsg{})
	_, after := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	// then
	assert.Nil(t, before)
	assert.NotNil(t, after)
}

func TestEmitRemembersItsPlaceWhenThereIsNothingToPrint(t *testing.T) {
	// given
	_, afterFirstRead := new(chat.Chat).Next(chat.Cursor{})
	var asked []chat.Cursor
	core := &mockedChatCore{nextFunc: func(cur chat.Cursor) ([]chat.Line, chat.Cursor) {
		asked = append(asked, cur)
		return nil, afterFirstRead
	}}
	m := sized(t, core, 80, 24)

	// when
	m.Update(refreshMsg{})

	// then
	assert.Equal(t, []chat.Cursor{{}, afterFirstRead}, asked)
}
