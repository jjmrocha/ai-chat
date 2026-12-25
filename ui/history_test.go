package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInputHistoryRecall(t *testing.T) {
	t.Run("recall walks backwards then forwards", func(t *testing.T) {
		// given
		m := sized(t, &mockedChatCore{}, 80, 24)
		m.history.add("first")
		m.history.add("second")

		// when / then
		require.True(t, m.recallOlder())
		assert.Equal(t, "second", m.input.Value())

		require.True(t, m.recallOlder())
		assert.Equal(t, "first", m.input.Value())

		require.True(t, m.recallNewer())
		assert.Equal(t, "second", m.input.Value())
	})

	t.Run("recall past the oldest entry is refused", func(t *testing.T) {
		// given
		m := sized(t, &mockedChatCore{}, 80, 24)
		m.history.add("only")
		require.True(t, m.recallOlder())

		// when
		result := m.recallOlder()

		// then
		assert.False(t, result)
	})

	t.Run("blank input is not remembered", func(t *testing.T) {
		// given
		m := sized(t, &mockedChatCore{}, 80, 24)

		m.history.add("   ")

		// when
		result := m.recallOlder()

		// then
		assert.False(t, result)
	})

	t.Run("consecutive duplicates are collapsed", func(t *testing.T) {
		// given
		m := sized(t, &mockedChatCore{}, 80, 24)

		m.history.add("same")
		m.history.add("same")
		require.True(t, m.recallOlder())

		// when
		result := m.recallOlder()

		// then
		assert.False(t, result, "the duplicate was remembered twice")
	})

	t.Run("returning to the newest restores the draft", func(t *testing.T) {
		// given
		m := sized(t, &mockedChatCore{}, 80, 24)
		m.history.add("sent")
		m.setInput("half typed")
		require.True(t, m.recallOlder())
		require.Equal(t, "sent", m.input.Value())

		// when
		result := m.recallNewer()

		// then
		assert.True(t, result)
		assert.Equal(t, "half typed", m.input.Value())
	})
}

func TestArrowsStayInAnInputThatTakesSeveralRows(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "typed lines", input: "first line\nsecond line"},
		{name: "one wrapped line", input: strings.TrimSpace(strings.Repeat("wrapped ", 8))},
	}

	for _, tc := range tests {
		t.Run(tc.name+", up from the last row", func(t *testing.T) {
			// given
			m := sized(t, &mockedChatCore{}, 40, 24)
			m.history.add("older prompt")
			m.setInput(tc.input)

			// when
			onFirstRow := press(m, tea.KeyUp)
			result := press(onFirstRow, tea.KeyUp)

			// then
			assert.Equal(t, tc.input, onFirstRow.input.Value())
			assert.Equal(t, "older prompt", result.input.Value())
		})

		t.Run(tc.name+", down from the first row", func(t *testing.T) {
			// given
			m := sized(t, &mockedChatCore{}, 40, 24)
			m.history.add(tc.input)
			m.setInput("draft")
			m = press(m, tea.KeyUp)
			m = press(m, tea.KeyUp)

			// when
			onLastRow := press(m, tea.KeyDown)
			result := press(onLastRow, tea.KeyDown)

			// then
			assert.Equal(t, tc.input, onLastRow.input.Value())
			assert.Equal(t, "draft", result.input.Value())
		})
	}
}
