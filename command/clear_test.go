package command

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClearCommand(t *testing.T) {
	t.Run("clear succeeds", func(t *testing.T) {
		// given
		var cleared bool
		ctx := &mockedContext{
			clearFunc: func() error {
				cleared = true
				return nil
			},
		}

		// when
		err := Clear().Run(ctx, "")

		// then
		assert.True(t, cleared)
		require.NoError(t, err)
		assert.Equal(t, []string{"Context cleared."}, ctx.printed)
	})

	t.Run("clear error prints error", func(t *testing.T) {
		// given
		ctx := &mockedContext{
			clearFunc: func() error {
				return errors.New("session error")
			},
		}

		// when
		err := Clear().Run(ctx, "")

		// then
		assert.EqualError(t, err, "session error")
		assert.Empty(t, ctx.printed)
	})
}
