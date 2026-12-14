package command

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSkillsCommand(t *testing.T) {
	t.Run("lists available skills", func(t *testing.T) {
		// given
		ctrl := &mockedSkillCatalog{
			skillsFunc: func() []string {
				return []string{"brainstorm", "code-review"}
			},
		}
		ctx := &mockedContext{}

		// when
		err := Skills(ctrl).Run(ctx, "")

		// then
		require.NoError(t, err)
		assert.Equal(t, []string{"Skills:\n  brainstorm\n  code-review"}, ctx.printed)
	})

	t.Run("no skills registered", func(t *testing.T) {
		// given
		ctx := &mockedContext{}

		// when
		err := Skills(&mockedSkillCatalog{}).Run(ctx, "")

		// then
		require.NoError(t, err)
		assert.Equal(t, []string{"No skills registered."}, ctx.printed)
	})
}
