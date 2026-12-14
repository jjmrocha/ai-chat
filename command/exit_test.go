package command

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExitCommand(t *testing.T) {
	t.Run("run quits exactly once and prints nothing", func(t *testing.T) {
		// given
		q := &mockedQuitter{}
		ctx := &mockedContext{}

		// when
		err := Exit(q).Run(ctx, "")

		// then
		require.NoError(t, err)
		assert.Equal(t, 1, q.quits)
		assert.Empty(t, ctx.printed)
	})
}
