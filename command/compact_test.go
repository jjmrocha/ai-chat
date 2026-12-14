package command

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompactCommand(t *testing.T) {
	t.Run("compacts the session and prints nothing itself", func(t *testing.T) {
		// given
		var compacted bool
		ctx := &mockedContext{
			compactFunc: func() error {
				compacted = true
				return nil
			},
		}

		// when
		err := Compact().Run(ctx, "")

		// then
		require.NoError(t, err)
		assert.True(t, compacted)
		assert.Empty(t, ctx.printed)
	})

	t.Run("returns the cancellation", func(t *testing.T) {
		// given
		ctx := &mockedContext{compactFunc: func() error { return context.Canceled }}

		// when
		err := Compact().Run(ctx, "")

		// then
		assert.ErrorIs(t, err, context.Canceled)
	})
}
