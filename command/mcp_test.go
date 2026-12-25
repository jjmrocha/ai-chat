package command

import (
	"context"
	"errors"
	"testing"

	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMCPCommand(t *testing.T) {
	t.Run("no args with no servers", func(t *testing.T) {
		// given
		ctx := &mockedContext{}
		cmd := MCP(&mockedMCPController{
			statusFunc: func() []mcp.Status { return nil },
		})

		// when
		err := cmd.Run(ctx, "")

		// then
		require.NoError(t, err)
		assert.Equal(t, []string{"No MCP servers registered."}, ctx.printed)
	})

	t.Run("no args lists servers", func(t *testing.T) {
		// given
		ctx := &mockedContext{}
		cmd := MCP(&mockedMCPController{
			statusFunc: func() []mcp.Status {
				return []mcp.Status{
					{Name: "server-a", Active: true},
					{Name: "server-b", Active: false},
				}
			},
		})

		// when
		err := cmd.Run(ctx, "")

		// then
		require.NoError(t, err)
		assert.Equal(t, []string{"MCP servers:\n  server-a: on\n  server-b: off"}, ctx.printed)
	})

	t.Run("start server", func(t *testing.T) {
		// given
		var started string
		ctx := &mockedContext{}
		cmd := MCP(&mockedMCPController{
			startFunc: func(_ context.Context, name string) error {
				started = name
				return nil
			},
		})

		// when
		err := cmd.Run(ctx, "on my-server")

		// then
		assert.Equal(t, "my-server", started)
		require.NoError(t, err)
		assert.Equal(t, []string{"MCP my-server started."}, ctx.printed)
	})

	t.Run("stop server", func(t *testing.T) {
		// given
		var stopped string
		ctx := &mockedContext{}
		cmd := MCP(&mockedMCPController{
			stopFunc: func(name string) error {
				stopped = name
				return nil
			},
		})

		// when
		err := cmd.Run(ctx, "off my-server")

		// then
		assert.Equal(t, "my-server", stopped)
		require.NoError(t, err)
		assert.Equal(t, []string{"MCP my-server stopped."}, ctx.printed)
	})

	t.Run("action and name may be separated by any whitespace", func(t *testing.T) {
		// given
		var started string
		ctx := &mockedContext{}
		cmd := MCP(&mockedMCPController{
			startFunc: func(_ context.Context, name string) error {
				started = name
				return nil
			},
		})

		// when
		err := cmd.Run(ctx, "on\tmy-server")

		// then
		require.NoError(t, err)
		assert.Equal(t, "my-server", started)
	})

	t.Run("start with no name and single server resolves", func(t *testing.T) {
		// given
		var started string
		ctx := &mockedContext{}
		cmd := MCP(&mockedMCPController{
			statusFunc: func() []mcp.Status {
				return []mcp.Status{{Name: "sole-server", Active: false}}
			},
			startFunc: func(_ context.Context, name string) error {
				started = name
				return nil
			},
		})

		// when
		err := cmd.Run(ctx, "on")

		// then
		require.NoError(t, err)
		assert.Equal(t, "sole-server", started)
	})

	t.Run("start with no name and no servers returns an error", func(t *testing.T) {
		// given
		ctx := &mockedContext{}
		cmd := MCP(&mockedMCPController{
			statusFunc: func() []mcp.Status { return nil },
		})

		// when
		err := cmd.Run(ctx, "on")

		// then
		assert.EqualError(t, err, "specify an MCP name: /mcp on <name>")
		assert.Empty(t, ctx.printed)
	})

	t.Run("start error is returned", func(t *testing.T) {
		// given
		ctx := &mockedContext{}
		cmd := MCP(&mockedMCPController{
			startFunc: func(_ context.Context, name string) error {
				return errors.New("connection failed")
			},
		})

		// when
		err := cmd.Run(ctx, "on my-server")

		// then
		assert.EqualError(t, err, "connection failed")
		assert.Empty(t, ctx.printed)
	})

	t.Run("invalid action returns the usage as an error", func(t *testing.T) {
		// given
		ctx := &mockedContext{}
		cmd := MCP(&mockedMCPController{})

		// when
		err := cmd.Run(ctx, "restart my-server")

		// then
		assert.EqualError(t, err, "usage: /mcp [on|off] [name]")
		assert.Empty(t, ctx.printed)
	})
}

type ctxKey struct{}

func TestMCPStartRunsUnderTheCommandContextWithADeadline(t *testing.T) {
	// given
	var got context.Context
	mgr := &mockedMCPController{
		startFunc: func(ctx context.Context, _ string) error {
			got = ctx
			return nil
		},
	}
	ctx := &mockedContext{ctx: context.WithValue(t.Context(), ctxKey{}, "cmd")}

	// when
	err := MCP(mgr).Run(ctx, "on srv")

	// then
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "cmd", got.Value(ctxKey{}))
	_, hasDeadline := got.Deadline()
	assert.True(t, hasDeadline)
}
