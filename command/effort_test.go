package command

import (
	"errors"
	"testing"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	reasoningModel     = llm.ModelInfo{Capabilities: llm.Capabilities{Efforts: []llm.Effort{llm.EffortOff, llm.EffortLow, llm.EffortMedium, llm.EffortMax}}}
	alwaysReasonsModel = llm.ModelInfo{Capabilities: llm.Capabilities{Efforts: []llm.Effort{llm.EffortLow, llm.EffortMedium, llm.EffortMax}}}
)

func TestEffortListsTheLevelsTheModelAccepts(t *testing.T) {
	tests := []struct {
		name     string
		model    llm.ModelInfo
		expected string
	}{
		{name: "model that can reason", model: reasoningModel, expected: "Effort levels:\n  off\n  low\n  medium\n  max"},
		{name: "model that cannot reason", model: llm.ModelInfo{Capabilities: llm.Capabilities{Efforts: []llm.Effort{llm.EffortOff}}}, expected: "Effort levels:\n  off"},
		{name: "model that must reason", model: alwaysReasonsModel, expected: "Effort levels:\n  low\n  medium\n  max"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			ctx := &mockedContext{}

			// when
			err := Effort(&mockedEffortSwitcher{info: tc.model}).Run(ctx, "")

			// then
			require.NoError(t, err)
			assert.Equal(t, []string{tc.expected}, ctx.printed)
		})
	}
}

func TestEffortRejectsALevelTheModelDoesNotAcceptWithoutSwitching(t *testing.T) {
	tests := []struct {
		name     string
		model    llm.ModelInfo
		level    string
		expected string
	}{
		{name: "unknown level", model: reasoningModel, level: "extreme", expected: "effort must be: off, low, medium, max"},
		{name: "off when the model must reason", model: alwaysReasonsModel, level: "off", expected: "effort must be: low, medium, max"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			switched := false
			effort := &mockedEffortSwitcher{
				changeEffortFunc: func(llm.Effort) error {
					switched = true
					return nil
				},
				info: tc.model,
			}
			ctx := &mockedContext{}

			// when
			err := Effort(effort).Run(ctx, tc.level)

			// then
			assert.EqualError(t, err, tc.expected)
			assert.False(t, switched)
			assert.Empty(t, ctx.printed)
		})
	}
}

func TestEffortSwitchesToAnAcceptedLevel(t *testing.T) {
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
	err := Effort(effort).Run(ctx, "low")

	// then
	require.NoError(t, err)
	assert.Equal(t, llm.EffortLow, changed)
	assert.Equal(t, []string{"Effort: low"}, ctx.printed)
}

func TestEffortReturnsTheErrorOfAFailedSwitch(t *testing.T) {
	// given
	failure := errors.New("switch failed")
	effort := &mockedEffortSwitcher{
		changeEffortFunc: func(llm.Effort) error { return failure },
		info:             reasoningModel,
	}
	ctx := &mockedContext{}

	// when
	err := Effort(effort).Run(ctx, "low")

	// then
	assert.ErrorIs(t, err, failure)
	assert.Empty(t, ctx.printed)
}

func TestEffortFollowsTheCurrentModelAfterItChanges(t *testing.T) {
	// given
	effort := &mockedEffortSwitcher{info: alwaysReasonsModel}
	ctx := &mockedContext{}
	cmd := Effort(effort)
	effort.info = reasoningModel

	// when
	err := cmd.Run(ctx, "off")

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"Effort: off"}, ctx.printed)
}
