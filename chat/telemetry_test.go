package chat

import (
	"testing"
	"time"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/stretchr/testify/assert"
)

func TestDefaultTelemetryFormatter(t *testing.T) {
	t.Run("empty metadata", func(t *testing.T) {
		// given

		// when
		result := defaultTelemetryFormatter(agent.Metadata{})

		// then
		assert.Empty(t, result)
	})

	t.Run("tool calls only", func(t *testing.T) {
		// given
		meta := agent.Metadata{ToolCalls: 3}

		// when
		result := defaultTelemetryFormatter(meta)

		// then
		assert.Equal(t, " 3 tool calls", result)
	})

	t.Run("a single tool call reads as one call", func(t *testing.T) {
		// given
		meta := agent.Metadata{ToolCalls: 1}

		// when
		result := defaultTelemetryFormatter(meta)

		// then
		assert.Equal(t, " 1 tool call", result)
	})

	t.Run("all fields", func(t *testing.T) {
		// given
		meta := agent.Metadata{
			ToolCalls:    2,
			LLMDuration:  1300 * time.Millisecond,
			ToolDuration: 500 * time.Millisecond,
			Stats: llm.Stats{
				PromptTokens: 1200,
				OutputTokens: 412,
				TotalTokens:  1500,
			},
		}

		// when
		result := defaultTelemetryFormatter(meta)

		// then
		assert.Equal(t, " 2 tool calls · 1s llm · 500ms tools · ↑1.20K ↓412 tokens", result)
	})

	t.Run("input tokens only", func(t *testing.T) {
		// given
		meta := agent.Metadata{Stats: llm.Stats{PromptTokens: 1200}}

		// when
		result := defaultTelemetryFormatter(meta)

		// then
		assert.Equal(t, " ↑1.20K tokens", result)
	})

	t.Run("cached share shown after the prompt tokens", func(t *testing.T) {
		// given
		meta := agent.Metadata{Stats: llm.Stats{PromptTokens: 12300, CacheReadTokens: 9840, OutputTokens: 850}}

		// when
		result := defaultTelemetryFormatter(meta)

		// then
		assert.Equal(t, " ↑12.30K (80% cached) ↓850 tokens", result)
	})

	t.Run("cached share rounds down", func(t *testing.T) {
		// given
		meta := agent.Metadata{Stats: llm.Stats{PromptTokens: 1000, CacheReadTokens: 999}}

		// when
		result := defaultTelemetryFormatter(meta)

		// then
		assert.Equal(t, " ↑1K (99% cached) tokens", result)
	})

	t.Run("cached share below one percent hidden", func(t *testing.T) {
		// given
		meta := agent.Metadata{Stats: llm.Stats{PromptTokens: 1000, CacheReadTokens: 5}}

		// when
		result := defaultTelemetryFormatter(meta)

		// then
		assert.Equal(t, " ↑1K tokens", result)
	})

	t.Run("cached tokens without prompt tokens hidden", func(t *testing.T) {
		// given
		meta := agent.Metadata{Stats: llm.Stats{CacheReadTokens: 50, OutputTokens: 10}}

		// when
		result := defaultTelemetryFormatter(meta)

		// then
		assert.Equal(t, " ↓10 tokens", result)
	})

	t.Run("truncated reply flagged", func(t *testing.T) {
		tests := []struct {
			name       string
			stopReason string
		}{
			{name: "anthropic max_tokens", stopReason: "max_tokens"},
			{name: "openrouter length", stopReason: "length"},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				// given
				meta := agent.Metadata{Stats: llm.Stats{OutputTokens: 100}, StopReason: tc.stopReason}

				// when
				result := defaultTelemetryFormatter(meta)

				// then
				assert.Contains(t, result, "truncated")
			})
		}
	})

	t.Run("normal stop reason not flagged", func(t *testing.T) {
		// given
		meta := agent.Metadata{Stats: llm.Stats{OutputTokens: 100}, StopReason: "end_turn"}

		// when
		result := defaultTelemetryFormatter(meta)

		// then
		assert.Equal(t, " ↓100 tokens", result)
	})
}
