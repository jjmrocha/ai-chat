package command

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUsageOfArgumentedCommandWithEmptySpecIsBare(t *testing.T) {
	// given
	cmd := argumentedStub{stubCommand{name: "mcp"}, ""}

	// when
	result := usageOf(cmd)

	// then
	assert.Equal(t, "/mcp", result)
}

func TestHelpText(t *testing.T) {
	t.Run("usage column is padded to the widest entry", func(t *testing.T) {
		// given
		cmds := []Command{
			stubCommand{name: "help", help: "show"},
			argumentedStub{stubCommand{name: "mcp", help: "toggle"}, "[on|off] [name]"},
		}

		// when
		result := helpText(cmds)

		// then
		lines := strings.Split(result, "\n")
		if assert.Len(t, lines, 3) {
			assert.Equal(t, "  /help                show", lines[1])
			assert.Equal(t, "  /mcp [on|off] [name] toggle", lines[2])
		}
	})

	t.Run("padding counts runes not bytes", func(t *testing.T) {
		// given
		cmds := []Command{
			stubCommand{name: "héllo", help: "a"},
			stubCommand{name: "x", help: "b"},
		}

		// when
		result := helpText(cmds)

		// then
		lines := strings.Split(result, "\n")
		if assert.Len(t, lines, 3) {
			assert.Equal(t, "  /héllo a", lines[1])
			assert.Equal(t, "  /x     b", lines[2])
		}
	})
}

func TestHelpCommand(t *testing.T) {
	t.Run("prints the registry contents as an info line", func(t *testing.T) {
		// given
		reg := &mockedRegistry{
			commandsFunc: func() []Command {
				return []Command{stubCommand{name: "clear", help: "Reset conversation"}}
			},
		}
		ctx := &mockedContext{}

		// when
		err := Help(reg).Run(ctx, "")

		// then
		require.NoError(t, err)
		assert.Equal(t, []string{"Commands:\n  /clear Reset conversation"}, ctx.printed)
	})
}
