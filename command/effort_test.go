package command

import (
	"testing"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/stretchr/testify/assert"
)

var reasoningModel = llm.ModelInfo{Capabilities: llm.Capabilities{Reasoning: true}}

func TestEffortCommand(t *testing.T) {
	t.Run("empty args lists effort levels", func(t *testing.T) {
		// given
		ctx := &mockedContext{}

		// when
		Effort(&mockedEffortSwitcher{info: reasoningModel}).Run(ctx, "")

		// then
		if assert.Len(t, ctx.printed, 1) {
			assert.Equal(t, infoStream, ctx.printed[0].kind)
			assert.Equal(t, "Effort levels:\n  off\n  low\n  medium\n  max", ctx.printed[0].text)
		}
	})

	t.Run("valid effort level switches and prints", func(t *testing.T) {
		// given
		var changed llm.Effort
		effort := &mockedEffortSwitcher{
			changeEffortFunc: func(e llm.Effort) error {
				changed = e
				return nil
			},
			info: reasoningModel,
		}
		ctx := &mockedContext{}

		// when
		Effort(effort).Run(ctx, "low")

		// then
		assert.Equal(t, llm.EffortLow, changed)
		if assert.Len(t, ctx.printed, 1) {
			assert.Equal(t, "Effort: low", ctx.printed[0].text)
		}
	})

	t.Run("unknown level is rejected without switching", func(t *testing.T) {
		// given
		switched := false
		effort := &mockedEffortSwitcher{
			changeEffortFunc: func(llm.Effort) error {
				switched = true
				return nil
			},
			info: reasoningModel,
		}
		ctx := &mockedContext{}

		// when
		Effort(effort).Run(ctx, "extreme")

		// then
		assert.False(t, switched)
		if assert.Len(t, ctx.printed, 1) {
			assert.Equal(t, errorStream, ctx.printed[0].kind)
			assert.Equal(t, "Effort must be: off, low, medium, max", ctx.printed[0].text)
		}
	})

	t.Run("failed switch prints error", func(t *testing.T) {
		// given
		effort := &mockedEffortSwitcher{
			changeEffortFunc: func(llm.Effort) error { return llm.ErrInvalidEffort },
			info:             reasoningModel,
		}
		ctx := &mockedContext{}

		// when
		Effort(effort).Run(ctx, "low")

		// then
		if assert.Len(t, ctx.printed, 1) {
			assert.Equal(t, errorStream, ctx.printed[0].kind)
		}
	})

	t.Run("lists only off when the model cannot reason", func(t *testing.T) {
		// given
		ctx := &mockedContext{}

		// when
		Effort(&mockedEffortSwitcher{}).Run(ctx, "")

		// then
		if assert.Len(t, ctx.printed, 1) {
			assert.Equal(t, "Effort levels:\n  off", ctx.printed[0].text)
		}
	})

	t.Run("leaves off out of the list when the model must reason", func(t *testing.T) {
		// given
		effort := &mockedEffortSwitcher{info: llm.ModelInfo{Capabilities: llm.Capabilities{Reasoning: true, ReasoningRequired: true}}}
		ctx := &mockedContext{}

		// when
		Effort(effort).Run(ctx, "")

		// then
		if assert.Len(t, ctx.printed, 1) {
			assert.Equal(t, infoStream, ctx.printed[0].kind)
			assert.Equal(t, "Effort levels:\n  low\n  medium\n  max", ctx.printed[0].text)
		}
	})

	t.Run("rejects off without switching when the model must reason", func(t *testing.T) {
		// given
		switched := false
		effort := &mockedEffortSwitcher{
			changeEffortFunc: func(llm.Effort) error {
				switched = true
				return nil
			},
			info: llm.ModelInfo{Capabilities: llm.Capabilities{Reasoning: true, ReasoningRequired: true}},
		}
		ctx := &mockedContext{}

		// when
		Effort(effort).Run(ctx, "off")

		// then
		assert.False(t, switched)
		if assert.Len(t, ctx.printed, 1) {
			assert.Equal(t, errorStream, ctx.printed[0].kind)
			assert.Equal(t, "Effort must be: low, medium, max", ctx.printed[0].text)
		}
	})

	t.Run("follows the current model after it changes", func(t *testing.T) {
		// given
		effort := &mockedEffortSwitcher{info: llm.ModelInfo{Capabilities: llm.Capabilities{Reasoning: true, ReasoningRequired: true}}}
		ctx := &mockedContext{}
		command := Effort(effort)
		effort.info.Capabilities.ReasoningRequired = false

		// when
		command.Run(ctx, "off")

		// then
		if assert.Len(t, ctx.printed, 1) {
			assert.Equal(t, "Effort: off", ctx.printed[0].text)
		}
	})
}
