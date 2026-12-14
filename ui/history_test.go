package ui

import (
	"testing"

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
